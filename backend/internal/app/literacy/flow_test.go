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
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// fakeCredits cobra e devolve por chave; Broke simula escola sem saldo.
type fakeCredits struct {
	Broke    bool
	Charged  map[string]bool
	Refunded map[string]bool
	// Features guarda a funcionalidade cobrada por chave.
	Features map[string]usage.Feature
}

func (f *fakeCredits) Charge(_ context.Context, _, _ string, feature usage.Feature, key string) error {
	if f.Broke {
		return &lessonplan.Error{Code: lessonplan.CodeAIQuotaExhausted, Message: "sem saldo"}
	}
	if f.Charged == nil {
		f.Charged = map[string]bool{}
		f.Features = map[string]usage.Feature{}
	}
	f.Charged[key] = true
	f.Features[key] = feature
	return nil
}

func (f *fakeCredits) Refund(_ context.Context, _, _ string, _ usage.Feature, key string) error {
	if f.Refunded == nil {
		f.Refunded = map[string]bool{}
	}
	f.Refunded[key] = true
	return nil
}

type flow struct {
	s       *Service
	repo    *memrepo.Repo
	clock   *sys.FixedClock
	ai      *ai.Fake
	credits *fakeCredits
	act     *lit.Activity
}

func newFlow(t *testing.T) *flow {
	t.Helper()
	ctx := context.Background()
	s, repo, clock := fullSvc(t)
	f := &flow{s: s, repo: repo, clock: clock, ai: s.ai.(*ai.Fake), credits: s.credits.(*fakeCredits)}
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
	if !f.credits.Charged["lit:evaluate:"+res.VersionID] {
		t.Fatalf("crédito não cobrado: %v", f.credits.Charged)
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
// produção vai a failed e o crédito volta. O professor tenta de novo.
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
	if !f.credits.Refunded["lit:evaluate:"+view.Submission.CurrentVersionID] {
		t.Fatal("crédito não devolvido")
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

// AV-09: sem saldo a correção espera; voltando o saldo, ela anda.
func TestWaitingCredits(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	f.credits.Broke = true
	sub := f.submit(t, "al1")
	f.drain(t)
	view, _ := f.s.GetSubmission(ctx, prof, sub.ID)
	if view.Job.Status != lit.JobWaitingCredits || f.ai.Literacy.EvaluateCalls != 0 || view.Submission.Status != lit.SubmissionSubmitted {
		t.Fatalf("sem saldo = %s %d %s", view.Job.Status, f.ai.Literacy.EvaluateCalls, view.Submission.Status)
	}
	f.credits.Broke = false
	f.clock.T = f.clock.T.Add(lit.CreditsRetry + time.Second)
	f.drain(t)
	if view, _ = f.s.GetSubmission(ctx, prof, sub.ID); view.Submission.Status != lit.SubmissionCompleted {
		t.Fatalf("com saldo de volta = %s", view.Submission.Status)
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
