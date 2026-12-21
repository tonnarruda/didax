package corrections_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/app/classes/classestest"
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/opengrade"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// batchAIFake corrige por palavra: resposta com "inclina" vale a máxima,
// com "eixo" vale a metade, o resto vale 0. Registra cada chamada.
type batchAIFake struct {
	mu      sync.Mutex
	calls   []ports.OpenBatchInput
	model   string
	version string
	// drop e over: números que a primeira chamada de cada parte omite ou
	// devolve acima da máxima (RN-P3-05). sticky repete o erro na nova tentativa.
	drop, over map[int]bool
	sticky     bool
	failItem   map[int]bool // questão cuja chamada falha
	// delay segura cada chamada; events registra início, início do stream e
	// fim (ordem das partes). noStream: o provedor não avisa o início do stream.
	noStream bool
	delay    time.Duration
	evMu     sync.Mutex
	events   []string
	// fila de lote
	submitted []ports.OpenBatchRequest
	ended     bool
	failParts map[string]bool
}

func newBatchAI() *batchAIFake {
	return &batchAIFake{model: "claude-sonnet-5-5", version: "correcao-aberta-lote@v1"}
}

func (f *batchAIFake) grade(in ports.OpenBatchInput, first bool) ports.OpenBatchResult {
	res := ports.OpenBatchResult{Grades: map[int]ports.OpenBatchGrade{}, Model: f.model, PromptVersion: f.version}
	for _, a := range in.Answers {
		if (first || f.sticky) && f.drop[a.Number] {
			continue
		}
		p, comment := 0.0, "Não respondeu ao que foi pedido."
		switch t := strings.ToLower(a.Text); {
		case strings.Contains(t, "inclina"):
			p, comment = in.Question.Points, ""
		case strings.Contains(t, "eixo"):
			p, comment = in.Question.Points/2, "Faltou dizer que o eixo é inclinado."
		}
		if (first || f.sticky) && f.over[a.Number] {
			p = in.Question.Points + 3
		}
		res.Grades[a.Number] = ports.OpenBatchGrade{Points: p, Comment: comment}
	}
	return res
}

func (f *batchAIFake) GradeOpenBatch(ctx context.Context, in ports.OpenBatchInput) (ports.OpenBatchResult, error) {
	tag := strings.SplitN(in.Question.Prompt, ":", 2)[0]
	f.event("início " + tag)
	if f.delay > 0 {
		time.Sleep(f.delay / 3)
	}
	if !f.noStream {
		f.event("stream " + tag)
		lessonplan.ReportStreamStart(ctx)
	}
	if f.delay > 0 {
		time.Sleep(f.delay)
	}
	defer f.event("fim " + tag)
	f.mu.Lock()
	defer f.mu.Unlock()
	first := true
	for _, c := range f.calls {
		if c.Question == in.Question {
			first = false
		}
	}
	f.calls = append(f.calls, in)
	for idx := range f.failItem {
		if strings.Contains(in.Question.Prompt, fmt.Sprintf("Q%d", idx)) {
			return ports.OpenBatchResult{}, lessonplan.AIUnavailable(errors.New("fora do ar"))
		}
	}
	return f.grade(in, first), nil
}

func (f *batchAIFake) event(e string) {
	f.evMu.Lock()
	defer f.evMu.Unlock()
	f.events = append(f.events, e)
}

func (f *batchAIFake) OpenBatchVersion() (string, string) { return f.model, f.version }

func (f *batchAIFake) SubmitOpenBatches(_ context.Context, reqs []ports.OpenBatchRequest) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.submitted = append(f.submitted, reqs...)
	return "msgbatch_1", nil
}

func (f *batchAIFake) OpenBatchEnded(context.Context, string) (bool, error) { return f.ended, nil }

func (f *batchAIFake) OpenBatchResults(_ context.Context, _ string, inputs map[string]ports.OpenBatchInput) (map[string]ports.OpenBatchOutcome, error) {
	out := map[string]ports.OpenBatchOutcome{}
	for id, in := range inputs {
		if f.failParts[id] {
			out[id] = ports.OpenBatchOutcome{Err: errors.New("expired")}
			continue
		}
		out[id] = ports.OpenBatchOutcome{Result: f.grade(in, false)}
	}
	return out, nil
}

func (f *batchAIFake) answersSent() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, c := range f.calls {
		n += len(c.Answers)
	}
	return n
}

type refundSpy struct {
	mu     sync.Mutex
	amount int
}

func (r *refundSpy) RefundByKey(_ context.Context, _, _ string, amount int, _ string) error {
	r.mu.Lock()
	r.amount += amount
	r.mu.Unlock()
	return nil
}

// classFixture é uma prova com uma objetiva e duas discursivas (Q1 e Q2,
// 2 pontos cada) aplicada em duas turmas.
type classFixture struct {
	svc      *corrections.Service
	repo     *memrepo.Repo
	ai       *batchAIFake
	prof     lessonplan.Actor
	asm      *assessment.Assessment
	classA   string
	classB   string
	subsA    map[string]*correction.Submission // por nome do aluno
	subsB    map[string]*correction.Submission
	refunder *refundSpy
	asmSvc   *assessments.Service
	clsSvc   *classes.Service
	clock    *sys.FixedClock
}

func openItems() []assessment.AssessmentItem {
	return []assessment.AssessmentItem{
		{Prompt: "2+2?", Type: question.TypeMCQ, Choices: []string{"3", "4"}, Answer: "4", Points: 1},
		{Prompt: "Q1: Por que existem as estações do ano?", Type: question.TypeOpen, Answer: "A inclinação do eixo da Terra.", Points: 2},
		{Prompt: "Q2: O que causa o dia e a noite?", Type: question.TypeOpen, Answer: "A rotação da Terra.", Points: 2},
	}
}

// answersA: 6 alunos. Q1: três escritas da mesma resposta, uma em branco e
// duas únicas. Q2: todos iguais menos um em branco.
var answersA = map[string][2]string{
	"Ana":   {"A inclinação do eixo da Terra.", "a rotação"},
	"Bruno": {"a inclinação do eixo da terra", "a rotação"},
	"Caio":  {"  A   inclinação do eixo da terra!  ", "a rotação"},
	"Duda":  {"", "a rotação"},
	"Eli":   {"o eixo", "a rotação"},
	"Fabi":  {"a distância do sol", ""},
}

// answersB: 3 alunos; dois repetem respostas da 9º A, um é novo.
var answersB = map[string][2]string{
	"Gil":  {"a inclinação do eixo da terra", "a rotação"},
	"Hugo": {"o eixo", "a rotação"},
	"Ivo":  {"porque faz frio", "a rotação"},
}

func newClassFixture(t *testing.T) *classFixture {
	t.Helper()
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	asmSvc := assessments.New(repo, &ai.Fake{}, clock, ids, repo)
	clsSvc := classes.New(repo, clock, ids, nil)
	fake := newBatchAI()
	refunder := &refundSpy{}
	svc := corrections.New(repo, &ai.Fake{}, clock, ids, repo, repo, nil).
		WithOpenGrading(fake, repo, repo, repo).WithOpenGradeRefunder(refunder)
	prof := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
	f := &classFixture{svc: svc, repo: repo, ai: fake, prof: prof, subsA: map[string]*correction.Submission{}, subsB: map[string]*correction.Submission{},
		refunder: refunder, asmSvc: asmSvc, clsSvc: clsSvc, clock: clock}
	mkClass := func(name string, answers map[string][2]string) (string, map[string]lessonplan.Actor) {
		class, err := clsSvc.Create(ctx, classestest.Admin(prof), classes.CreateInput{TeacherID: prof.UserID, Name: name})
		if err != nil {
			t.Fatal(err)
		}
		students := map[string]lessonplan.Actor{}
		for _, n := range sortedNames(answers) {
			class, err = clsSvc.AddStudent(ctx, classestest.Admin(prof), class.ID, classes.AddStudentInput{Name: n})
			if err != nil {
				t.Fatal(err)
			}
			st := class.Students[len(class.Students)-1]
			students[n] = lessonplan.Actor{UserID: st.ID, Name: n, TenantID: "sch_a", Role: lessonplan.RoleStudent}
		}
		return class.ID, students
	}
	var stA, stB map[string]lessonplan.Actor
	f.classA, stA = mkClass("9º A", answersA)
	f.classB, stB = mkClass("9º B", answersB)
	asm, err := asmSvc.Create(ctx, prof, assessments.CreateInput{
		Title: "Sistema Solar", Subject: "Ciências", Grade: "9º ano", ClassIDs: []string{f.classA, f.classB}, Items: openItems(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := asmSvc.Publish(ctx, prof, asm.ID); err != nil {
		t.Fatal(err)
	}
	f.asm = asm
	submit := func(classID string, students map[string]lessonplan.Actor, answers map[string][2]string, into map[string]*correction.Submission) {
		for name, a := range answers {
			sub, err := svc.Create(ctx, students[name], correction.Input{AssessmentID: asm.ID, ClassID: classID, Answers: []correction.Answer{
				{ItemIndex: 0, Text: "4"}, {ItemIndex: 1, Text: a[0]}, {ItemIndex: 2, Text: a[1]},
			}})
			if err != nil {
				t.Fatal(err)
			}
			into[name] = sub
		}
	}
	submit(f.classA, stA, answersA, f.subsA)
	submit(f.classB, stB, answersB, f.subsB)
	return f
}

func sortedNames(m map[string][2]string) []string {
	out := make([]string, 0, len(m))
	for n := range m {
		out = append(out, n)
	}
	for i := range out {
		for j := i + 1; j < len(out); j++ {
			if out[j] < out[i] {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

func (f *classFixture) sub(t *testing.T, id string) *correction.Submission {
	t.Helper()
	sub, err := f.repo.FindSubmissionByID(context.Background(), "sch_a", id)
	if err != nil {
		t.Fatal(err)
	}
	return sub
}

func itemOf(sub *correction.Submission, idx int) correction.ItemScore {
	for _, it := range sub.ItemScores {
		if it.ItemIndex == idx {
			return it
		}
	}
	return correction.ItemScore{ItemIndex: -1}
}

func questionView(v *corrections.OpenAnswersView, idx int) corrections.OpenQuestion {
	for _, q := range v.Questions {
		if q.ItemIndex == idx {
			return q
		}
	}
	return corrections.OpenQuestion{ItemIndex: -1}
}

func (f *classFixture) runAI(t *testing.T, classID string) (*corrections.OpenAIPlan, *corrections.OpenAIRun) {
	t.Helper()
	ctx := context.Background()
	plan, err := f.svc.PlanOpenAI(ctx, f.prof, f.asm.ID, classID, nil)
	if err != nil {
		t.Fatal(err)
	}
	run, err := f.svc.RunOpenAI(ctx, plan)
	if err != nil {
		t.Fatal(err)
	}
	return plan, run
}

// Critério 1 do PRD: as três escritas da mesma resposta viram um grupo de 3,
// a em branco fica fora, e a IA recebe uma entrada para as três.
func TestOpenAnswersGroupsEquivalentAnswers(t *testing.T) {
	f := newClassFixture(t)
	v, err := f.svc.OpenAnswers(context.Background(), f.prof, f.asm.ID, f.classA)
	if err != nil {
		t.Fatal(err)
	}
	if !v.CanManage || v.Submissions != 6 || len(v.Questions) != 2 {
		t.Fatalf("view = %+v", v)
	}
	q1 := questionView(v, 1)
	if len(q1.Groups) != 3 || len(q1.Groups[0].Students) != 3 || len(q1.Blank) != 1 || q1.Blank[0].StudentName != "Duda" {
		t.Fatalf("Q1 grupos = %+v, em branco = %+v", q1.Groups, q1.Blank)
	}
	if q1.Estimate.Answers != 5 || q1.Estimate.Groups != 3 || q1.Estimate.New != 3 || q1.Estimate.Blocks != 1 {
		t.Fatalf("Q1 estimativa = %+v", q1.Estimate)
	}
	if q1.Groups[0].Points != nil {
		t.Fatal("antes da IA o grupo não tem nota")
	}
	plan, run := f.runAI(t, f.classA)
	if plan.Blocks != 2 || plan.New != 4 { // Q1: 3 grupos; Q2: 1 grupo
		t.Fatalf("plano: blocos %d, novas %d", plan.Blocks, plan.New)
	}
	if len(f.ai.calls) != 2 || f.ai.answersSent() != 4 {
		t.Fatalf("chamadas = %d, respostas enviadas = %d (quer 2 e 4)", len(f.ai.calls), f.ai.answersSent())
	}
	if run.FromAI != 4 || run.FromCache != 0 || len(run.Failures) != 0 {
		t.Fatalf("run = %+v", run)
	}
	// Sugestão gravada, submissão pendente; os três do grupo com a mesma nota.
	for _, n := range []string{"Ana", "Bruno", "Caio"} {
		sub := f.sub(t, f.subsA[n].ID)
		it := itemOf(sub, 1)
		if sub.Status != correction.StatusPending || it.Points != 2 || it.Source != correction.SourceAI || it.Reviewed {
			t.Fatalf("%s: status %s, Q1 %+v", n, sub.Status, it)
		}
	}
	if it := itemOf(f.sub(t, f.subsA["Duda"].ID), 1); it.Points != 0 || it.Source == correction.SourcePending {
		t.Fatalf("em branco vale 0 sem IA: %+v", it)
	}
	if it := itemOf(f.sub(t, f.subsA["Eli"].ID), 1); it.Points != 1 || it.Comment == "" {
		t.Fatalf("Eli: %+v", it)
	}
	// Rodar de novo não chama a IA: tudo já tem sugestão.
	plan2, _ := f.runAI(t, f.classA)
	if plan2.Blocks != 0 || len(f.ai.calls) != 2 {
		t.Fatalf("segunda rodada: blocos %d, chamadas %d", plan2.Blocks, len(f.ai.calls))
	}
	if f.repo.OpenGradeCacheSize() != 4 {
		t.Fatalf("cache = %d notas, quer 4", f.repo.OpenGradeCacheSize())
	}
}

// Critérios 3 e 4: a outra turma com as mesmas respostas não chama a IA para
// elas; a nota ajustada pelo professor vale na outra turma com "por você".
func TestOtherClassUsesCacheAndTeacherWins(t *testing.T) {
	f := newClassFixture(t)
	ctx := context.Background()
	f.runAI(t, f.classA)
	// O professor ajusta "o eixo" (Eli) de 1 para 1,5 e conclui a Q1.
	v, _ := f.svc.OpenAnswers(ctx, f.prof, f.asm.ID, f.classA)
	var grades []corrections.GroupGrade
	for _, g := range questionView(v, 1).Groups {
		ids := make([]string, 0, len(g.Students))
		for _, st := range g.Students {
			ids = append(ids, st.SubmissionID)
		}
		gg := corrections.GroupGrade{SubmissionIDs: ids, Points: *g.Points, Accepted: true}
		if g.Text == "o eixo" {
			gg = corrections.GroupGrade{SubmissionIDs: ids, Points: 1.5, Comment: "Quase: falta a inclinação."}
		}
		grades = append(grades, gg)
	}
	if _, err := f.svc.ConcludeQuestion(ctx, f.prof, f.asm.ID, corrections.ConcludeInput{ClassID: f.classA, ItemIndex: 1, Grades: grades}); err != nil {
		t.Fatal(err)
	}
	if it := itemOf(f.sub(t, f.subsA["Ana"].ID), 1); it.Source != correction.SourceAI || !it.Reviewed {
		t.Fatalf("aceita sem mudança fica IA revisada: %+v", it)
	}
	if it := itemOf(f.sub(t, f.subsA["Eli"].ID), 1); it.Source != correction.SourceTeacher || it.Points != 1.5 {
		t.Fatalf("ajustada fica do professor: %+v", it)
	}

	calls := len(f.ai.calls)
	vb, err := f.svc.OpenAnswers(ctx, f.prof, f.asm.ID, f.classB)
	if err != nil {
		t.Fatal(err)
	}
	q1 := questionView(vb, 1)
	byText := map[string]corrections.OpenGroup{}
	for _, g := range q1.Groups {
		byText[g.Text] = g
	}
	if g := byText["o eixo"]; g.Points == nil || *g.Points != 1.5 || g.Cache != "self" || g.Comment != "Quase: falta a inclinação." {
		t.Fatalf("9º B 'o eixo' = %+v, quer 1,5 do cache 'por você'", g)
	}
	if g := byText["a inclinação do eixo da terra"]; g.Points == nil || *g.Points != 2 || g.Cache != "self" {
		t.Fatalf("9º B grupo aceito = %+v (aceitar também grava a nota do professor)", g)
	}
	if q1.Estimate.Cached != 2 || q1.Estimate.New != 1 {
		t.Fatalf("9º B estimativa Q1 = %+v, quer 2 em cache e 1 nova", q1.Estimate)
	}
	plan, run := f.runAI(t, f.classB)
	if plan.Blocks != 1 || plan.Cached != 3 || run.FromCache != 3 {
		t.Fatalf("9º B plano: blocos %d, cache %d, run %+v", plan.Blocks, plan.Cached, run)
	}
	if len(f.ai.calls) != calls+1 || f.ai.calls[len(f.ai.calls)-1].Answers[0].Text != "porque faz frio" {
		t.Fatalf("a 9º B só podia mandar a resposta nova: %+v", f.ai.calls[calls:])
	}
	hugo := itemOf(f.sub(t, f.subsB["Hugo"].ID), 1)
	if hugo.Points != 1.5 || hugo.Source != correction.SourceTeacher || hugo.CacheSource != correction.SourceTeacher || hugo.CacheTeacher != "usr_ana" {
		t.Fatalf("Hugo = %+v", hugo)
	}
}

// Critério de falsificação: resposta diferente por uma palavra nunca herda a
// nota de outra pelo cache.
func TestCacheNeverMatchesDifferentAnswer(t *testing.T) {
	f := newClassFixture(t)
	f.runAI(t, f.classA)
	ctx := context.Background()
	vb, _ := f.svc.OpenAnswers(ctx, f.prof, f.asm.ID, f.classB)
	for _, g := range questionView(vb, 1).Groups {
		if g.Text == "porque faz frio" && g.Points != nil {
			t.Fatalf("resposta nova veio com nota do cache: %+v", g)
		}
	}
}

// Critério 5: em outra prova da escola com o gabarito mudado, a correção
// chama a IA de novo.
func TestChangedAnswerKeyMissesCache(t *testing.T) {
	f := newClassFixture(t)
	f.runAI(t, f.classA)
	ctx := context.Background()
	items := openItems()
	items[1].Answer = "A inclinação do eixo terrestre em relação à órbita."
	asm2, err := f.asmSvc.Create(ctx, f.prof, assessments.CreateInput{Title: "Sistema Solar v2", Subject: "Ciências", Grade: "9º ano", ClassIDs: []string{f.classB}, Items: items})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.asmSvc.Publish(ctx, f.prof, asm2.ID); err != nil {
		t.Fatal(err)
	}
	gil := lessonplan.Actor{UserID: f.subsB["Gil"].StudentID, Name: "Gil", TenantID: "sch_a", Role: lessonplan.RoleStudent}
	if _, err := f.svc.Create(ctx, gil, correction.Input{AssessmentID: asm2.ID, ClassID: f.classB, Answers: []correction.Answer{
		{ItemIndex: 0, Text: "4"}, {ItemIndex: 1, Text: "a inclinação do eixo da terra"}, {ItemIndex: 2, Text: "a rotação"},
	}}); err != nil {
		t.Fatal(err)
	}
	plan, err := f.svc.PlanOpenAI(ctx, f.prof, asm2.ID, f.classB, []int{1, 2})
	if err != nil {
		t.Fatal(err)
	}
	// Q1 mudou o gabarito: nova. Q2 é igual: sai do cache.
	if plan.New != 1 || plan.Cached != 1 {
		t.Fatalf("plano da prova editada: novas %d, cache %d", plan.New, plan.Cached)
	}
}

// RN-P3-05: o número que a IA omitiu ou deu acima da máxima é refeito uma
// vez, só ele. Persistindo, o grupo fica para nota manual.
func TestInvalidAIOutputRetriesOnlyBadNumbers(t *testing.T) {
	f := newClassFixture(t)
	f.ai.drop = map[int]bool{2: true}
	f.ai.over = map[int]bool{3: true}
	plan, err := f.svc.PlanOpenAI(context.Background(), f.prof, f.asm.ID, f.classA, []int{1})
	if err != nil {
		t.Fatal(err)
	}
	run, err := f.svc.RunOpenAI(context.Background(), plan)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.ai.calls) != 2 || len(f.ai.calls[1].Answers) != 2 {
		t.Fatalf("chamadas = %+v, quer a 2ª só com os números 2 e 3", f.ai.calls)
	}
	if run.FromAI != 3 || run.Manual != 0 {
		t.Fatalf("run = %+v", run)
	}

	g := newClassFixture(t)
	g.ai.drop, g.ai.sticky = map[int]bool{2: true}, true
	plan, _ = g.svc.PlanOpenAI(context.Background(), g.prof, g.asm.ID, g.classA, []int{1})
	run, _ = g.svc.RunOpenAI(context.Background(), plan)
	if run.Manual != 1 || run.FromAI != 2 {
		t.Fatalf("persistindo, o grupo fica manual: %+v", run)
	}
}

// RN-P3-28: a parte que falha volta como falha, com os blocos dela, e as
// outras valem.
func TestFailedPartIsReportedForRefund(t *testing.T) {
	f := newClassFixture(t)
	f.ai.failItem = map[int]bool{2: true}
	plan, run := f.runAI(t, f.classA)
	if plan.Blocks != 2 || len(run.Failures) != 1 || run.Failures[0].ItemIndex != 2 || run.Failures[0].Units != 1 {
		t.Fatalf("plano %d blocos, falhas %+v", plan.Blocks, run.Failures)
	}
	if it := itemOf(f.sub(t, f.subsA["Ana"].ID), 2); it.Source != correction.SourcePending {
		t.Fatalf("Q2 sem resposta da IA fica pendente: %+v", it)
	}
	if it := itemOf(f.sub(t, f.subsA["Ana"].ID), 1); it.Source != correction.SourceAI {
		t.Fatalf("Q1 vale: %+v", it)
	}
}

func indexOf(ev []string, e string) int {
	for i, x := range ev {
		if x == e {
			return i
		}
	}
	return -1
}

func (f *batchAIFake) eventsCopy() []string {
	f.evMu.Lock()
	defer f.evMu.Unlock()
	return append([]string(nil), f.events...)
}

// A primeira parte sai antes das outras, que só começam depois do primeiro
// evento do stream dela: é então que o prefixo do prompt fica legível no
// cache do provedor (medição de 21/12/2026: 2ª questão 26% mais barata). Elas
// não esperam a primeira terminar.
func TestOtherPartsStartAfterFirstStreamStarts(t *testing.T) {
	f := newClassFixture(t)
	f.ai.delay = 60 * time.Millisecond
	plan, run := f.runAI(t, f.classA)
	if plan.Blocks != 2 || len(run.Failures) != 0 {
		t.Fatalf("blocos %d (quer 2, um por questão), falhas %+v", plan.Blocks, run.Failures)
	}
	ev := f.ai.eventsCopy()
	if len(ev) != 6 || !strings.HasPrefix(ev[0], "início ") {
		t.Fatalf("eventos = %v", ev)
	}
	first := strings.TrimPrefix(ev[0], "início ")
	second := "Q1"
	if first == "Q1" {
		second = "Q2"
	}
	stream, start2, end1 := indexOf(ev, "stream "+first), indexOf(ev, "início "+second), indexOf(ev, "fim "+first)
	if !(stream < start2 && start2 < end1) {
		t.Fatalf("a 2ª parte precisa começar depois do stream da 1ª e antes do fim dela: %v", ev)
	}
}

// Sem aviso de início do stream (outro provedor, ou falha antes do primeiro
// evento), as outras partes saem quando a primeira termina.
func TestOtherPartsWaitFirstWhenNoStreamSignal(t *testing.T) {
	f := newClassFixture(t)
	f.ai.delay = 30 * time.Millisecond
	f.ai.noStream = true
	_, run := f.runAI(t, f.classA)
	if len(run.Failures) != 0 {
		t.Fatalf("falhas %+v", run.Failures)
	}
	ev := f.ai.eventsCopy()
	if len(ev) != 4 || ev[1] != "fim "+strings.TrimPrefix(ev[0], "início ") {
		t.Fatalf("sem aviso, a 1ª parte termina antes da 2ª começar: %v", ev)
	}
}

// RN-P3-22 (decisão de 16/12/2026): concluir as duas questões conclui a
// submissão; concluir só uma a deixa pendente.
func TestConcludingAllOpenQuestionsFinalizesSubmission(t *testing.T) {
	f := newClassFixture(t)
	ctx := context.Background()
	f.runAI(t, f.classA)
	conclude := func(idx int) *corrections.ConcludeResult {
		v, _ := f.svc.OpenAnswers(ctx, f.prof, f.asm.ID, f.classA)
		var grades []corrections.GroupGrade
		for _, g := range questionView(v, idx).Groups {
			var ids []string
			for _, st := range g.Students {
				ids = append(ids, st.SubmissionID)
			}
			grades = append(grades, corrections.GroupGrade{SubmissionIDs: ids, Points: *g.Points, Accepted: true})
		}
		res, err := f.svc.ConcludeQuestion(ctx, f.prof, f.asm.ID, corrections.ConcludeInput{ClassID: f.classA, ItemIndex: idx, Grades: grades})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	res := conclude(1)
	// Fabi deixou a Q2 em branco: com a Q1 concluída, já fecha.
	if res.Finalized != 1 {
		t.Fatalf("depois da Q1: %+v (só a Fabi fecha)", res)
	}
	if sub := f.sub(t, f.subsA["Ana"].ID); sub.Status != correction.StatusPending {
		t.Fatal("Ana tem a Q2 aberta: segue pendente")
	}
	conclude(2)
	ana := f.sub(t, f.subsA["Ana"].ID)
	// Objetiva 1/1, Q1 2/2, Q2 0/2 (o dublê dá 0 para "a rotação"): 3/5 = 6.
	if ana.Status != correction.StatusGraded || ana.Score == nil || *ana.Score != 6 {
		t.Fatalf("Ana depois das duas: %s %v", ana.Status, *ana.Score)
	}
	if !strings.Contains(ana.Feedback, "Nota 6/10") || strings.Contains(ana.Feedback, "a confirmar") {
		t.Fatalf("resumo final = %q", ana.Feedback)
	}
	duda := f.sub(t, f.subsA["Duda"].ID)
	if duda.Status != correction.StatusGraded {
		t.Fatal("Duda (Q1 em branco) fecha com a Q2")
	}
}

// RN-P3-25: aluno com a correção concluída pede confirmação.
func TestConcludeAsksConfirmationForGradedStudents(t *testing.T) {
	f := newClassFixture(t)
	ctx := context.Background()
	if _, err := f.svc.GradeItems(ctx, f.prof, f.subsA["Ana"].ID, map[int]float64{1: 1, 2: 2}, ""); err != nil {
		t.Fatal(err)
	}
	in := corrections.ConcludeInput{ClassID: f.classA, ItemIndex: 1, Grades: []corrections.GroupGrade{{SubmissionIDs: []string{f.subsA["Ana"].ID}, Points: 2}}}
	if _, err := f.svc.ConcludeQuestion(ctx, f.prof, f.asm.ID, in); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("sem confirmação: %v, quer conflito", err)
	}
	in.ConfirmGraded = true
	if _, err := f.svc.ConcludeQuestion(ctx, f.prof, f.asm.ID, in); err != nil {
		t.Fatal(err)
	}
	ana := f.sub(t, f.subsA["Ana"].ID)
	if ana.Status != correction.StatusGraded || itemOf(ana, 1).Points != 2 {
		t.Fatalf("Ana = %s, Q1 %+v", ana.Status, itemOf(ana, 1))
	}
}

func TestConcludeValidatesPoints(t *testing.T) {
	f := newClassFixture(t)
	in := corrections.ConcludeInput{ClassID: f.classA, ItemIndex: 1, Grades: []corrections.GroupGrade{{SubmissionIDs: []string{f.subsA["Ana"].ID}, Points: 2.5}}}
	if _, err := f.svc.ConcludeQuestion(context.Background(), f.prof, f.asm.ID, in); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("acima da máxima: %v", err)
	}
	in.ItemIndex = 0
	in.Grades[0].Points = 1
	if _, err := f.svc.ConcludeQuestion(context.Background(), f.prof, f.asm.ID, in); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("objetiva não se conclui por questão: %v", err)
	}
	in.ItemIndex = 1
	in.Grades[0].SubmissionIDs = []string{f.subsA["Duda"].ID} // em branco
	if _, err := f.svc.ConcludeQuestion(context.Background(), f.prof, f.asm.ID, in); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("aluno em branco não entra em grupo: %v", err)
	}
}

// Critério 11: quem não é dono recebe "não encontrado"; a coordenação lê sem
// poder corrigir (pendência 18.4).
func TestOpenGradingAccess(t *testing.T) {
	f := newClassFixture(t)
	ctx := context.Background()
	other := lessonplan.Actor{UserID: "usr_beto", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	if _, err := f.svc.OpenAnswers(ctx, other, f.asm.ID, f.classA); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("GET de outro professor: %v", err)
	}
	if _, err := f.svc.PlanOpenAI(ctx, other, f.asm.ID, f.classA, nil); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("IA de outro professor: %v", err)
	}
	in := corrections.ConcludeInput{ClassID: f.classA, ItemIndex: 1, Grades: []corrections.GroupGrade{{SubmissionIDs: []string{f.subsA["Ana"].ID}, Points: 1}}}
	if _, err := f.svc.ConcludeQuestion(ctx, other, f.asm.ID, in); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("concluir de outro professor: %v", err)
	}
	coord := lessonplan.Actor{UserID: "usr_coord", TenantID: "sch_a", Role: lessonplan.RoleCoordinator}
	v, err := f.svc.OpenAnswers(ctx, coord, f.asm.ID, f.classA)
	if err != nil || v.CanManage || len(v.Questions) != 2 {
		t.Fatalf("coordenação: %v, %+v", err, v)
	}
	if _, err := f.svc.ConcludeQuestion(ctx, coord, f.asm.ID, in); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("coordenação não conclui: %v", err)
	}
	school2 := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_b", Role: lessonplan.RoleProfessor}
	if _, err := f.svc.OpenAnswers(ctx, school2, f.asm.ID, f.classA); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outra escola: %v", err)
	}
}

// Critério 10: Corrigir pelo gabarito, por aluno, com as discursivas em
// cache, não chama a IA (RN-P3-26).
func TestAutoGradeUsesCache(t *testing.T) {
	f := newClassFixture(t)
	ctx := context.Background()
	f.runAI(t, f.classA)
	spy := &openGradeSpy{Fake: &ai.Fake{}}
	svc := corrections.New(f.repo, spy, f.clock, &sys.SeqIDGen{}, f.repo, f.repo, nil).WithOpenGrading(f.ai, f.repo, f.repo, f.repo)
	gil := f.subsB["Gil"].ID
	needs, err := svc.AutoGradeNeedsAI(ctx, f.prof, gil)
	if err != nil || needs {
		t.Fatalf("Gil tem as duas discursivas em cache: needs=%v err=%v", needs, err)
	}
	sub, err := svc.AutoGrade(ctx, f.prof, gil)
	if err != nil {
		t.Fatal(err)
	}
	if spy.calls != 0 {
		t.Fatalf("chamou a IA %d vez(es)", spy.calls)
	}
	if it := itemOf(sub, 1); it.Points != 2 || it.CacheSource != correction.SourceAI {
		t.Fatalf("Q1 = %+v", it)
	}
	// Ivo tem uma resposta nova na Q1: só ela vai para a IA.
	spy.points = map[int]float64{1: 0}
	needs, _ = svc.AutoGradeNeedsAI(ctx, f.prof, f.subsB["Ivo"].ID)
	if !needs {
		t.Fatal("Ivo tem resposta nova")
	}
	if _, err := svc.AutoGrade(ctx, f.prof, f.subsB["Ivo"].ID); err != nil {
		t.Fatal(err)
	}
	if spy.calls != 1 || len(spy.last.Items) != 1 || spy.last.Items[0].ItemIndex != 1 {
		t.Fatalf("IA recebeu %+v, quer só a Q1", spy.last.Items)
	}
}

// RN-P3-13 por aluno: a nota salva no Corrigir aluno a aluno também vai para
// o cache como do professor.
func TestGradeItemsFeedsCache(t *testing.T) {
	f := newClassFixture(t)
	ctx := context.Background()
	if _, err := f.svc.GradeItems(ctx, f.prof, f.subsA["Eli"].ID, map[int]float64{1: 0.5, 2: 2}, ""); err != nil {
		t.Fatal(err)
	}
	vb, _ := f.svc.OpenAnswers(ctx, f.prof, f.asm.ID, f.classB)
	for _, g := range questionView(vb, 1).Groups {
		if g.Text == "o eixo" && (g.Points == nil || *g.Points != 0.5 || g.Cache != "self") {
			t.Fatalf("'o eixo' na 9º B = %+v", g)
		}
	}
}

// Fase 2 (RN-P3-29 e 30): a fila recebe as partes; ao terminar, as notas
// entram, a parte que expirou devolve o crédito e o professor é avisado.
func TestBackgroundJobAppliesResultsRefundsAndNotifies(t *testing.T) {
	f := newClassFixture(t)
	ctx := context.Background()
	plan, err := f.svc.PlanOpenAI(ctx, f.prof, f.asm.ID, f.classA, nil)
	if err != nil {
		t.Fatal(err)
	}
	run, job, err := f.svc.StartOpenAIJob(ctx, plan, corrections.OpenCharge{Key: "chg_1", Credits: plan.Blocks, UnitWeight: 1})
	if err != nil {
		t.Fatal(err)
	}
	if job == nil || len(f.ai.submitted) != 2 || len(f.ai.calls) != 0 || run.FromAI != 0 {
		t.Fatalf("job %+v, enviados %d, chamadas na hora %d", job, len(f.ai.submitted), len(f.ai.calls))
	}
	if _, _, err := f.svc.StartOpenAIJob(ctx, plan, corrections.OpenCharge{}); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("segundo envio com um na fila: %v", err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	f.svc.ProcessOpenGradeJobs(ctx, log) // fila ainda processando
	if got, _ := f.repo.FindOpenGradeJob(ctx, "sch_a", job.ID); got.Status != opengrade.JobRunning {
		t.Fatalf("job = %s, quer running", got.Status)
	}
	f.ai.ended = true
	f.ai.failParts = map[string]bool{job.Parts[1].CustomID: true}
	f.svc.ProcessOpenGradeJobs(ctx, log)
	got, _ := f.repo.FindOpenGradeJob(ctx, "sch_a", job.ID)
	if got.Status != opengrade.JobDone || got.FailedUnits() != 1 || got.RefundedUnits != 1 {
		t.Fatalf("job = %+v", got)
	}
	if f.refunder.amount != 1 {
		t.Fatalf("devolvido = %d, quer 1", f.refunder.amount)
	}
	failedItem := job.Parts[1].ItemIndex
	okItem := job.Parts[0].ItemIndex
	ana := f.sub(t, f.subsA["Ana"].ID)
	if itemOf(ana, okItem).Source != correction.SourceAI || itemOf(ana, failedItem).Source != correction.SourcePending {
		t.Fatalf("Ana: ok %+v, falha %+v", itemOf(ana, okItem), itemOf(ana, failedItem))
	}
	notes, _ := f.repo.ListNotifications(ctx, "sch_a", "usr_ana", 10)
	if len(notes) != 1 || !strings.Contains(notes[0].Link, f.asm.ID) || !strings.Contains(notes[0].Body, "crédito delas voltou") {
		t.Fatalf("avisos = %+v", notes)
	}
	// Rodar o worker de novo não aplica nem devolve outra vez.
	f.svc.ProcessOpenGradeJobs(ctx, log)
	if f.refunder.amount != 1 {
		t.Fatal("devolveu duas vezes")
	}
}

// Fila que não termina em 24 h devolve tudo.
func TestBackgroundJobTimesOut(t *testing.T) {
	f := newClassFixture(t)
	ctx := context.Background()
	plan, _ := f.svc.PlanOpenAI(ctx, f.prof, f.asm.ID, f.classA, nil)
	_, job, err := f.svc.StartOpenAIJob(ctx, plan, corrections.OpenCharge{Key: "chg_1", Credits: 2, UnitWeight: 1})
	if err != nil {
		t.Fatal(err)
	}
	f.clock.T = f.clock.T.Add(26 * time.Hour)
	f.svc.ProcessOpenGradeJobs(ctx, slog.New(slog.NewTextHandler(io.Discard, nil)))
	got, _ := f.repo.FindOpenGradeJob(ctx, "sch_a", job.ID)
	if got.Status != opengrade.JobFailed || f.refunder.amount != 2 {
		t.Fatalf("job %s, devolvido %d", got.Status, f.refunder.amount)
	}
}
