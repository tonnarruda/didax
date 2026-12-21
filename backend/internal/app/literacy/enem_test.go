package literacy

import (
	"strings"

	"context"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// enemActivity publica um simulado do 3º EM a partir de um tema DIDAX.
func enemActivity(t *testing.T, f *flow, limit int) *lit.Activity {
	t.Helper()
	ctx := context.Background()
	p, err := f.s.UseTopic(ctx, prof, "top_didax_leitura", "EM3")
	if err != nil {
		t.Fatal(err)
	}
	if p.RubricID != EnemRubricID || p.Genre != lit.GenreDissertativoArg || p.CopiedFrom != "top_didax_leitura" {
		t.Fatalf("proposta do tema = %+v", p)
	}
	if p, err = f.s.ApprovePrompt(ctx, prof, p.ID); err != nil {
		t.Fatal(err)
	}
	res, err := f.s.CreateActivity(ctx, prof, lit.ActivityInput{PromptID: p.ID, ClassIDs: []string{"cls_3em"}, TimeLimitMinutes: limit, MaxRewrites: 1})
	if err != nil {
		t.Fatal(err)
	}
	a, err := f.s.PublishActivity(ctx, prof, res.Activity.ID)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// T-EN3: o relógio começa ao abrir; rascunho depois do prazo é recusado; o
// envio do que já foi salvo continua aceito.
func TestSimuladoTimeLimit(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	a := enemActivity(t, f, 60)
	sub, err := f.s.OpenSubmission(ctx, student("al4"), a.ID)
	if err != nil || sub.StartedAt == nil {
		t.Fatalf("abrir simulado = %+v %v", sub, err)
	}
	if sub, err = f.s.SaveDraft(ctx, student("al4"), sub.ID, texto, sub.DraftVersion); err != nil {
		t.Fatal(err)
	}
	f.clock.T = f.clock.T.Add(61 * time.Minute)
	if _, err := f.s.SaveDraft(ctx, student("al4"), sub.ID, texto+" mais", sub.DraftVersion); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("salvar depois do tempo = %v", err)
	}
	if _, err := f.s.Submit(ctx, student("al4"), sub.ID); err != nil {
		t.Fatalf("enviar o que foi salvo = %v", err)
	}
	f.drain(t)
	view, _ := f.s.GetSubmission(ctx, prof, sub.ID)
	if len(view.Results) != 1 || view.Results[0].EnemTotal == nil || *view.Results[0].EnemTotal != 5*40 {
		t.Fatalf("correção ENEM = %+v", view.Results)
	}
}

// T-EN4: tema da escola só para ela; DIDAX para todas.
func TestTopicVisibility(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	if _, err := f.s.CreateTopic(ctx, prof, lit.TopicInput{Theme: "Tema da escola A"}); err != nil {
		t.Fatal(err)
	}
	mine, _ := f.s.ListTopics(ctx, prof, ports.TopicFilter{})
	other, _ := f.s.ListTopics(ctx, lessonplan.Actor{UserID: "u", Role: lessonplan.RoleProfessor, TenantID: "sch_b"}, ports.TopicFilter{})
	if len(mine) != len(other)+1 || len(other) != len(lit.DefaultTopics(t0)) {
		t.Fatalf("escola A vê %d, escola B vê %d", len(mine), len(other))
	}
	if _, err := f.s.UseTopic(ctx, prof, "top_didax_leitura", "EF8"); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("tema ENEM para o 8º ano = %v", err)
	}
	if _, err := f.s.CreateTopic(ctx, coord, lit.TopicInput{Theme: "x"}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("coordenação cria tema = %v", err)
	}
}

// Tema ENEM gerado por IA: rascunho sem salvar, séries e dificuldade pedidas
// prevalecem, texto motivador sai com a fonte da IA; coordenação não gera.
func TestGenerateTopicDraft(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	before, _ := f.s.ListTopics(ctx, prof, ports.TopicFilter{})
	d, err := f.s.GenerateTopic(ctx, prof, GenerateTopicInput{Grades: []lit.Grade{"EM2", "EM3"}, Idea: "lixo eletrônico", Area: "Meio ambiente", Difficulty: "dificil"})
	if err != nil {
		t.Fatal(err)
	}
	if d.Theme != "Desafios ligados a lixo eletrônico no Brasil" || len(d.Grades) != 2 || d.Grades[0] != "EM2" || d.Area != "Meio ambiente" || d.Difficulty != "dificil" {
		t.Fatalf("rascunho = %+v", d)
	}
	if len(d.MotivatingTexts) != 1 || d.MotivatingTexts[0].Source != TopicDraftSource || d.Source != TopicDraftSource {
		t.Fatalf("textos = %+v, fonte = %q", d.MotivatingTexts, d.Source)
	}
	after, _ := f.s.ListTopics(ctx, prof, ports.TopicFilter{})
	if len(after) != len(before) || f.ai.Literacy.TopicCalls != 1 {
		t.Fatalf("gerar não pode salvar: antes %d, depois %d, chamadas %d", len(before), len(after), f.ai.Literacy.TopicCalls)
	}
	// O rascunho salvo pelo formulário passa na validação do tema.
	if _, err := f.s.CreateTopic(ctx, prof, d); err != nil {
		t.Fatalf("salvar o rascunho = %v", err)
	}
	if _, err := f.s.GenerateTopic(ctx, prof, GenerateTopicInput{Grades: []lit.Grade{"EF8"}}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("tema ENEM para o 8º ano = %v", err)
	}
	if _, err := f.s.GenerateTopic(ctx, prof, GenerateTopicInput{Difficulty: "extrema"}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("dificuldade inválida = %v", err)
	}
	if _, err := f.s.GenerateTopic(ctx, coord, GenerateTopicInput{}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("coordenação gera tema = %v", err)
	}
	if f.ai.Literacy.TopicCalls != 1 {
		t.Fatalf("pedido recusado chamou a IA: %d chamadas", f.ai.Literacy.TopicCalls)
	}
}

// T-EN5: evolução com duas correções publicadas e recomendações.
func TestEnemProgress(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	a := enemActivity(t, f, 0)
	f.ai.Literacy.Level = "n2"
	sub, _ := f.s.OpenSubmission(ctx, student("al4"), a.ID)
	sub, _ = f.s.SaveDraft(ctx, student("al4"), sub.ID, texto, sub.DraftVersion)
	_, _ = f.s.Submit(ctx, student("al4"), sub.ID)
	f.drain(t)
	pending, _ := f.s.PendingReviews(ctx, prof)
	if _, err := f.s.PublishResult(ctx, prof, pending[0].Result.ID); err != nil {
		t.Fatal(err)
	}
	f.clock.T = f.clock.T.Add(24 * time.Hour)
	sub, err := f.s.StartRewrite(ctx, student("al4"), sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	sub, _ = f.s.SaveDraft(ctx, student("al4"), sub.ID, texto+" Por fim, o governo deve investir em bibliotecas.", sub.DraftVersion)
	f.ai.Literacy.Level = "n3"
	_, _ = f.s.Submit(ctx, student("al4"), sub.ID)
	f.drain(t)
	pending, _ = f.s.PendingReviews(ctx, prof)
	_, _ = f.s.PublishResult(ctx, prof, pending[0].Result.ID)

	pr, err := f.s.StudentEnemProgress(ctx, student("al4"), "al4")
	if err != nil {
		t.Fatal(err)
	}
	if len(pr.Points) != 2 || pr.Points[0].Total != 400 || pr.Points[1].Total != 600 || pr.Grade != "EM3" {
		t.Fatalf("evolução = %+v", pr.Points)
	}
	if len(pr.Recommendations) != 2 {
		t.Fatalf("recomendações = %+v", pr.Recommendations)
	}
	if _, err := f.s.StudentEnemProgress(ctx, student("al1"), "al4"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outro aluno vê a evolução = %v", err)
	}
	if _, err := f.s.StudentEnemProgress(ctx, prof2, "al4"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("professor que não dá aula para o aluno vê = %v", err)
	}
}

// Calibração de dez/2026: a correção ENEM (Haiku) é medida como
// letramento_enem e a de produção textual (Sonnet) como letramento_correcao,
// para o custo por correção no backoffice. As duas consomem uma correção.
func TestEvaluateMeasuresEnemSeparately(t *testing.T) {
	ctx := context.Background()
	evaluated := func(f *flow) []usage.Feature {
		var out []usage.Feature
		for key := range f.packs.Charged {
			if strings.HasPrefix(key, "lit:"+string(lit.JobEvaluate)+":") {
				j, err := f.repo.LatestLiteracyJob(ctx, "sch_a", f.lastSub)
				if err != nil {
					t.Fatal(err)
				}
				out = append(out, usage.Feature(j.Feature))
			}
		}
		return out
	}

	f := newFlow(t)
	a := enemActivity(t, f, 0)
	sub, _ := f.s.OpenSubmission(ctx, student("al4"), a.ID)
	if _, err := f.s.SaveDraft(ctx, student("al4"), sub.ID, texto, sub.DraftVersion); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.Submit(ctx, student("al4"), sub.ID); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	f.lastSub = sub.ID
	if got := evaluated(f); len(got) != 1 || got[0] != usage.FeatureLiteracyEnem {
		t.Fatalf("ENEM mediu %v, quer letramento_enem", got)
	}

	g := newFlow(t)
	sub2, _ := g.s.OpenSubmission(ctx, student("al1"), g.act.ID)
	if _, err := g.s.SaveDraft(ctx, student("al1"), sub2.ID, texto, sub2.DraftVersion); err != nil {
		t.Fatal(err)
	}
	if _, err := g.s.Submit(ctx, student("al1"), sub2.ID); err != nil {
		t.Fatal(err)
	}
	g.drain(t)
	g.lastSub = sub2.ID
	if got := evaluated(g); len(got) != 1 || got[0] != usage.FeatureLiteracyEvaluate {
		t.Fatalf("produção textual mediu %v, quer letramento_correcao", got)
	}
}
