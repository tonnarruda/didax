package literacy

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// fakePacks consome e devolve correções por chave; Broke simula escola sem
// pacote de correções válido.
type fakePacks struct {
	Broke    bool
	Charged  map[string]bool
	Refunded map[string]bool
	// Parts guarda a parte cobrada de cada chave (DIDAX-COM-004 R-04).
	Parts map[string]school.Module
}

func (f *fakePacks) Charge(_ context.Context, _, _, key string, part school.Module) error {
	if f.Broke {
		return lessonplan.LiteracyNoCorrections()
	}
	if f.Charged == nil {
		f.Charged, f.Parts = map[string]bool{}, map[string]school.Module{}
	}
	f.Charged[key] = true
	f.Parts[key] = part
	return nil
}

func (f *fakePacks) Refund(_ context.Context, _, key string) error {
	if f.Refunded == nil {
		f.Refunded = map[string]bool{}
	}
	f.Refunded[key] = true
	return nil
}

func (f *fakePacks) Available(context.Context, string, school.Module) (bool, error) {
	return !f.Broke, nil
}

type flow struct {
	s       *Service
	repo    *memrepo.Repo
	clock   *sys.FixedClock
	ai      *ai.Fake
	packs   *fakePacks
	act     *lit.Activity
	lastSub string
}

func newFlow(t *testing.T) *flow {
	t.Helper()
	ctx := context.Background()
	s, repo, clock := fullSvc(t)
	f := &flow{s: s, repo: repo, clock: clock, ai: s.ai.(*ai.Fake), packs: s.packs.(*fakePacks)}
	p := approved(t, s, prof)
	res, err := s.CreateActivity(ctx, prof, lit.ActivityInput{PromptID: p.ID, ClassIDs: []string{"cls_5a"}, MaxRewrites: 1})
	if err != nil {
		t.Fatal(err)
	}
	if f.act, err = s.PublishActivity(ctx, prof, res.Activity.ID); err != nil {
		t.Fatal(err)
	}
	return f
}

const texto = "Era uma vez um menino que morava perto do rio. Ele gostava de pescar com o avô todo domingo de manhã, quando o sol ainda estava baixo e a água fria."

func (f *flow) submit(t *testing.T, student string) *lit.Submission {
	t.Helper()
	ctx := context.Background()
	sub, err := f.s.OpenSubmission(ctx, student_(student), f.act.ID)
	if err != nil {
		t.Fatal(err)
	}
	if sub, err = f.s.SaveDraft(ctx, student_(student), sub.ID, texto, sub.DraftVersion); err != nil {
		t.Fatal(err)
	}
	if sub, err = f.s.Submit(ctx, student_(student), sub.ID); err != nil {
		t.Fatal(err)
	}
	return sub
}

func student_(id string) lessonplan.Actor { return student(id) }

// drain faz o papel do professor (D-18): pede a correção por IA de tudo o que
// foi entregue e processa a fila.
func (f *flow) drain(t *testing.T) {
	t.Helper()
	teacherCorrects(t, f.s, f.repo)
	for i := 0; i < 20; i++ {
		worked, err := f.s.ProcessNext(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if !worked {
			return
		}
	}
}

// E + G + H: envio → fila → correção pendente de revisão → aviso ao professor.
func TestSubmitEvaluateFlow(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	sub := f.submit(t, "al1")
	if sub.Status != lit.SubmissionSubmitted || sub.VersionCount != 1 {
		t.Fatalf("envio = %+v", sub)
	}
	if _, err := f.s.Submit(ctx, student("al1"), sub.ID); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("enviar duas vezes = %v", err)
	}
	if _, err := f.s.SaveDraft(ctx, student("al2"), sub.ID, "x", 0); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outro aluno mexe = %v", err)
	}
	f.drain(t)
	view, err := f.s.GetSubmission(ctx, prof, sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	if view.Submission.Status != lit.SubmissionCompleted || len(view.Results) != 1 || view.Results[0].ReviewStatus != lit.ReviewPending {
		t.Fatalf("depois da fila = %+v resultados %d", view.Submission, len(view.Results))
	}
	res := view.Results[0]
	if res.RubricVersion != f.act.RubricVersion || res.Model.Model != "fake" || res.Score <= 0 {
		t.Fatalf("resultado = %+v", res)
	}
	if !f.packs.Charged["lit:evaluate:"+res.VersionID] {
		t.Fatalf("correção não consumida do pacote: %v", f.packs.Charged)
	}
	student, _ := f.s.GetSubmission(ctx, student("al1"), sub.ID)
	if len(student.Results) != 0 {
		t.Fatal("aluno viu correção não publicada")
	}
	n, _ := f.repo.ListNotifications(ctx, "sch_a", "usr_prof", 10)
	if len(n) != 1 || n[0].Count != 1 {
		t.Fatalf("aviso ao professor = %+v", n)
	}
}

// JB-05 + JB-04: citação inventada conta tentativa; na segunda, morre,
// produção vai a failed e a correção volta ao pacote. O professor tenta de novo.
func TestInvalidEvaluationDiesAndRefunds(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	f.ai.Literacy.InventQuote = true
	sub := f.submit(t, "al1")
	f.drain(t)                           // 1ª tentativa
	f.clock.T = f.clock.T.Add(time.Hour) // passa a espera
	f.drain(t)                           // 2ª tentativa: morre
	view, _ := f.s.GetSubmission(ctx, prof, sub.ID)
	if view.Submission.Status != lit.SubmissionFailed || view.Job.Status != lit.JobDead || len(view.Results) != 0 {
		t.Fatalf("depois de duas respostas inválidas = %s %s", view.Submission.Status, view.Job.Status)
	}
	if !f.packs.Refunded["lit:evaluate:"+view.Submission.CurrentVersionID] {
		t.Fatal("correção não devolvida ao pacote")
	}
	if f.ai.Literacy.EvaluateCalls != 2 {
		t.Fatalf("chamadas à IA = %d, quer 2", f.ai.Literacy.EvaluateCalls)
	}
	f.ai.Literacy.InventQuote = false
	if _, err := f.s.RetrySubmission(ctx, prof, sub.ID); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	if view, _ = f.s.GetSubmission(ctx, prof, sub.ID); view.Submission.Status != lit.SubmissionCompleted {
		t.Fatalf("depois de tentar de novo = %s", view.Submission.Status)
	}
}

// Sem pacote de correções a correção espera; com pacote novo, ela anda.
func TestWaitingPack(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	f.packs.Broke = true
	sub := f.submit(t, "al1")
	f.drain(t)
	view, _ := f.s.GetSubmission(ctx, prof, sub.ID)
	if view.Job.Status != lit.JobWaitingPack || f.ai.Literacy.EvaluateCalls != 0 || view.Submission.Status != lit.SubmissionSubmitted {
		t.Fatalf("sem pacote = %s %d %s", view.Job.Status, f.ai.Literacy.EvaluateCalls, view.Submission.Status)
	}
	f.packs.Broke = false
	f.clock.T = f.clock.T.Add(lit.PackRetry + time.Second)
	f.drain(t)
	if view, _ = f.s.GetSubmission(ctx, prof, sub.ID); view.Submission.Status != lit.SubmissionCompleted {
		t.Fatalf("com pacote novo = %s", view.Submission.Status)
	}
}

// ED-06: menos de 20 palavras não envia; prazo vencido sem allow_late não envia.
func TestSubmitRules(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	sub, _ := f.s.OpenSubmission(ctx, student("al1"), f.act.ID)
	sub, _ = f.s.SaveDraft(ctx, student("al1"), sub.ID, strings.Repeat("oi ", 5), 0)
	if _, err := f.s.Submit(ctx, student("al1"), sub.ID); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("texto curto = %v", err)
	}
	if _, err := f.s.OpenSubmission(ctx, student("al3"), f.act.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("aluno de outra turma abre = %v", err)
	}
	if _, err := f.s.OpenSubmission(ctx, prof, f.act.ID); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("professor abre produção = %v", err)
	}
}

// teacherCorrects pede "Corrigir com IA" (como prof) para as produções entregues.
func teacherCorrects(t *testing.T, s *Service, repo *memrepo.Repo) {
	t.Helper()
	subs, err := repo.ListWritingSubmissions(context.Background(), "sch_a", ports.SubmissionFilter{Statuses: []lit.SubmissionStatus{lit.SubmissionSubmitted}})
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{}
	for _, x := range subs {
		if x.AwaitingTeacherAI() {
			ids = append(ids, x.ID)
		}
	}
	if len(ids) == 0 {
		return
	}
	if _, err := s.CorrectWithAI(context.Background(), prof, ids); err != nil {
		t.Fatal(err)
	}
}
