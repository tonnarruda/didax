package plans_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// scriptedAI devolve, na ordem, as respostas roteirizadas; acabado o roteiro,
// responde como a IA de mentira de sempre.
type scriptedAI struct {
	*ai.Fake
	script []func(lessonplan.TransformInput) lessonplan.Transformed
	calls  int
}

func (s *scriptedAI) Transform(ctx context.Context, in lessonplan.TransformInput) (lessonplan.Transformed, error) {
	s.calls++
	if len(s.script) > 0 {
		next := s.script[0]
		s.script = s.script[1:]
		return next(in), nil
	}
	return s.Fake.Transform(ctx, in)
}

// withScript troca a IA do serviço por uma roteirizada. Chamar antes de criar
// os planos do teste.
func (h *harness) withScript(steps ...func(lessonplan.TransformInput) lessonplan.Transformed) *scriptedAI {
	h.t.Helper()
	s := &scriptedAI{Fake: h.ai, script: steps}
	h.svc = plans.New(h.repo, s, h.events, h.clock, &sys.SeqIDGen{}, plans.Options{
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), Handoffs: h.repo,
	})
	h.svc.SetSchedule(h.repo, h.repo)
	return s
}

// Respostas ruins que a IA real deu em 2026-12-14.
func dropStages(in lessonplan.TransformInput) lessonplan.Transformed {
	c := in.Content.Clone()
	c.Stages = nil
	return lessonplan.Transformed{Content: c, Summary: "Inseri uma dinâmica de grupo."}
}

func wipePlan(lessonplan.TransformInput) lessonplan.Transformed {
	return lessonplan.Transformed{
		Content: lessonplan.Content{Syllabus: "[]", Methodology: "[]", Homework: "[]", Notes: "[]"},
		Summary: "[]",
	}
}

func sameStagesSaysShorter(in lessonplan.TransformInput) lessonplan.Transformed {
	return lessonplan.Transformed{Content: in.Content.Clone(), Summary: "Reduzi de 100 para 70 minutos."}
}

// Proteção 1a: a seção que a IA esqueceu volta com o conteúdo original, sem
// nova chamada; o que ela mudou no resto vale.
func TestApplyAIRestauraASecaoEsquecida(t *testing.T) {
	h := newHarness(t)
	s := h.withScript(func(in lessonplan.TransformInput) lessonplan.Transformed {
		c := in.Content.Clone()
		c.Objectives = nil
		c.Methodology = "Metodologia reescrita"
		return lessonplan.Transformed{Content: c, Summary: "Simplifiquei a metodologia."}
	})
	p := h.createPlan()

	// Simplificar: "Reescrever" exige mudar a maior parte do texto (A-15).
	res, err := h.svc.ApplyAI(h.ctx(), h.ana, p.ID, plans.AIInput{Action: lessonplan.ActionSimplify, ExpectedVersion: p.Version})
	if err != nil {
		t.Fatalf("ApplyAI: %v", err)
	}
	if s.calls != 1 {
		t.Fatalf("chamadas à IA = %d, quero 1", s.calls)
	}
	c := res.Plan.Content
	if len(c.Objectives) != 1 || c.Objectives[0] != "Identificar as causas" || c.Methodology != "Metodologia reescrita" {
		t.Fatalf("objetivos %+v, metodologia %q", c.Objectives, c.Methodology)
	}
}

// Proteção 1b: resposta lixo (enchimento) é recusada e pedida de novo; a
// segunda, boa, é a que vale.
func TestApplyAIRecusaLixoEPedeDeNovo(t *testing.T) {
	h := newHarness(t)
	s := h.withScript(wipePlan)
	p := h.createPlan()

	res, err := h.svc.ApplyAI(h.ctx(), h.ana, p.ID, plans.AIInput{Action: lessonplan.ActionInsertDynamic, ExpectedVersion: p.Version})
	if err != nil {
		t.Fatalf("ApplyAI: %v", err)
	}
	if s.calls != 2 {
		t.Fatalf("chamadas à IA = %d, quero 2 (recusada + nova)", s.calls)
	}
	if n := len(res.Plan.Content.Stages); n != 3 || res.Plan.Content.Stages[2].Name != "Dinâmica em grupo" {
		t.Fatalf("etapas gravadas: %+v", res.Plan.Content.Stages)
	}
}

// Com "só esta aba", a seção alvo voltar vazia é recusa: restaurar seria
// fingir que a ação foi feita.
func TestApplyAISoAbaComAlvoVazioERecusado(t *testing.T) {
	h := newHarness(t)
	h.withScript(dropStages, dropStages, dropStages)
	p := h.createPlan()
	_, err := h.svc.ApplyAI(h.ctx(), h.ana, p.ID, plans.AIInput{Action: lessonplan.ActionSimplify, Section: lessonplan.SectionStages, ExpectedVersion: p.Version})
	if lessonplan.CodeOf(err) != lessonplan.CodeAIInvalidOutput {
		t.Fatalf("erro = %v", err)
	}
}

// Três respostas ruins seguidas: erro, e o plano fica exatamente como estava.
func TestApplyAITresRecusasMantemOPlano(t *testing.T) {
	h := newHarness(t)
	s := h.withScript(wipePlan, wipePlan, wipePlan)
	p := h.createPlan()

	_, err := h.svc.ApplyAI(h.ctx(), h.ana, p.ID, plans.AIInput{Action: lessonplan.ActionRewrite, Instruction: "transforme a introdução em um quiz", ExpectedVersion: p.Version})
	if lessonplan.CodeOf(err) != lessonplan.CodeAIInvalidOutput {
		t.Fatalf("erro = %v, quero ai_invalid_output", err)
	}
	if s.calls != 3 {
		t.Fatalf("chamadas à IA = %d, quero 3", s.calls)
	}
	got, err := h.svc.Get(h.ctx(), h.ana, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != p.Version || len(got.Content.Stages) != 2 || got.Content.Methodology != p.Content.Methodology || len(got.Content.Objectives) != 1 {
		t.Fatalf("plano mudou depois da recusa: v%d %+v", got.Version, got.Content)
	}
}

// Proteção 2: com uma seção como alvo, o resto do plano não muda, mesmo que a
// IA mexa em tudo.
func TestApplyAISoAbaGravaSoASecao(t *testing.T) {
	h := newHarness(t)
	h.withScript(func(in lessonplan.TransformInput) lessonplan.Transformed {
		c := in.Content.Clone()
		c.Objectives = []string{"Objetivo simplificado"}
		c.Methodology = "Metodologia que a IA não devia tocar"
		c.Stages = c.Stages[:1]
		return lessonplan.Transformed{Content: c, Summary: "Simplifiquei os objetivos."}
	})
	p := h.createPlan()

	res, err := h.svc.ApplyAI(h.ctx(), h.ana, p.ID, plans.AIInput{Action: lessonplan.ActionSimplify, Section: lessonplan.SectionObjectives, ExpectedVersion: p.Version})
	if err != nil {
		t.Fatal(err)
	}
	c := res.Plan.Content
	if len(c.Objectives) != 1 || c.Objectives[0] != "Objetivo simplificado" {
		t.Fatalf("objetivos não mudaram: %+v", c.Objectives)
	}
	if c.Methodology != p.Content.Methodology || len(c.Stages) != 2 {
		t.Fatalf("a IA mexeu fora da aba: metodologia %q, %d etapas", c.Methodology, len(c.Stages))
	}
}

// Proteção 3: encurtar e ampliar mudam a carga horária de verdade.
func TestApplyAIEncurtarEAmpliarMudamACargaHoraria(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan() // 100 min: 20 + 60 (FitStageDurations ajusta a 100)

	short, err := h.svc.ApplyAI(h.ctx(), h.ana, p.ID, plans.AIInput{Action: lessonplan.ActionShorten, ExpectedVersion: p.Version})
	if err != nil {
		t.Fatal(err)
	}
	d := short.Plan.Info.DurationMinutes
	if d >= 100 || d <= 0 || lessonplan.StagesTotal(short.Plan.Content.Stages) != d {
		t.Fatalf("encurtar: carga %d, etapas somam %d", d, lessonplan.StagesTotal(short.Plan.Content.Stages))
	}

	long, err := h.svc.ApplyAI(h.ctx(), h.ana, p.ID, plans.AIInput{Action: lessonplan.ActionLengthen, ExpectedVersion: short.Plan.Version})
	if err != nil {
		t.Fatal(err)
	}
	if l := long.Plan.Info.DurationMinutes; l <= d || lessonplan.StagesTotal(long.Plan.Content.Stages) != l {
		t.Fatalf("ampliar: carga %d (antes %d), etapas somam %d", l, d, lessonplan.StagesTotal(long.Plan.Content.Stages))
	}
	got, _ := h.svc.Get(h.ctx(), h.ana, p.ID)
	if got.Info.DurationMinutes != long.Plan.Info.DurationMinutes {
		t.Fatalf("carga horária não foi gravada: %d", got.Info.DurationMinutes)
	}
	// O resumo vem da carga gravada, não da conta do modelo.
	if want := fmt.Sprintf("Ampliei a aula de %d para %d minutos:", d, long.Plan.Info.DurationMinutes); !strings.HasPrefix(long.Summary, want) {
		t.Fatalf("resumo %q, quero começo %q", long.Summary, want)
	}
}

// Falsificação da proteção 3: a IA diz que encurtou, mas devolve o mesmo
// tempo. Recusa, e a carga horária fica como estava.
func TestApplyAIEncurtarQueNaoEncurtaERecusado(t *testing.T) {
	h := newHarness(t)
	h.withScript(sameStagesSaysShorter, sameStagesSaysShorter, sameStagesSaysShorter)
	p := h.createPlan()

	_, err := h.svc.ApplyAI(h.ctx(), h.ana, p.ID, plans.AIInput{Action: lessonplan.ActionShorten, ExpectedVersion: p.Version})
	if lessonplan.CodeOf(err) != lessonplan.CodeAIInvalidOutput {
		t.Fatalf("erro = %v", err)
	}
	got, _ := h.svc.Get(h.ctx(), h.ana, p.ID)
	if got.Info.DurationMinutes != 100 || got.Version != p.Version {
		t.Fatalf("plano mudou: %d min, v%d", got.Info.DurationMinutes, got.Version)
	}
}

// Outras ações não mexem na carga horária, mesmo que a IA mude o tempo das
// etapas: as etapas voltam a caber na carga do plano.
func TestApplyAIOutraAcaoMantemACargaHoraria(t *testing.T) {
	h := newHarness(t)
	h.withScript(func(in lessonplan.TransformInput) lessonplan.Transformed {
		c := in.Content.Clone()
		c.Stages[0].DurationMinutes = 5
		c.Stages[1].DurationMinutes = 10
		return lessonplan.Transformed{Content: c, Summary: "Reescrevi."}
	})
	p := h.createPlan()
	res, err := h.svc.ApplyAI(h.ctx(), h.ana, p.ID, plans.AIInput{Action: lessonplan.ActionRewrite, ExpectedVersion: p.Version})
	if err != nil {
		t.Fatal(err)
	}
	if res.Plan.Info.DurationMinutes != 100 || lessonplan.StagesTotal(res.Plan.Content.Stages) != 100 {
		t.Fatalf("carga %d, etapas %d", res.Plan.Info.DurationMinutes, lessonplan.StagesTotal(res.Plan.Content.Stages))
	}
}

// A adaptação passa pelas mesmas proteções: resposta que zera o plano não
// vira versão adaptada.
func TestCreateAdaptationRecusaRespostaQueApaga(t *testing.T) {
	h := newHarness(t)
	s := h.withScript(wipePlan, wipePlan, wipePlan)
	p := h.createPlan()

	_, _, err := h.svc.CreateAdaptation(h.ctx(), h.ana, p.ID, lessonplan.ActionAdaptASD)
	if lessonplan.CodeOf(err) != lessonplan.CodeAIInvalidOutput {
		t.Fatalf("erro = %v", err)
	}
	list, err := h.svc.Adaptations(h.ctx(), h.ana, p.ID)
	if err != nil || len(list) != 0 {
		t.Fatalf("adaptação criada mesmo recusada: %d, %v", len(list), err)
	}

	// Com uma resposta lixo e uma boa, a adaptação sai inteira.
	s.script = append(s.script, wipePlan)
	q := h.createPlan()
	tea, created, err := h.svc.CreateAdaptation(h.ctx(), h.ana, q.ID, lessonplan.ActionAdaptASD)
	if err != nil || !created || len(tea.Content.Stages) != 2 {
		t.Fatalf("adaptação: created=%v err=%v etapas=%d", created, err, len(tea.Content.Stages))
	}
}

// A seção esquecida que é o alvo da ação não é restaurada: "Criar dinâmica"
// sem etapas não fez a dinâmica. Pede de novo (rodada real de 2026-12-14: o
// resumo dizia "inseri uma dinâmica" e o plano voltava igual).
func TestApplyAIAlvoDaAcaoEsquecidoPedeDeNovo(t *testing.T) {
	h := newHarness(t)
	s := h.withScript(dropStages)
	p := h.createPlan()

	res, err := h.svc.ApplyAI(h.ctx(), h.ana, p.ID, plans.AIInput{Action: lessonplan.ActionInsertDynamic, ExpectedVersion: p.Version})
	if err != nil {
		t.Fatalf("ApplyAI: %v", err)
	}
	if s.calls != 2 {
		t.Fatalf("chamadas à IA = %d, quero 2 (alvo esquecido + nova)", s.calls)
	}
	if n := len(res.Plan.Content.Stages); n != 3 || res.Plan.Content.Stages[2].Name != "Dinâmica em grupo" {
		t.Fatalf("a dinâmica não entrou: %+v", res.Plan.Content.Stages)
	}
}

// QA IA-PROFESSOR A-15: "Reescrever" que devolve quase o mesmo texto é pedido
// de novo; três vezes igual, o professor recebe erro, não um plano "reescrito"
// idêntico.
func TestApplyAIRewriteThatChangesNothingIsRetried(t *testing.T) {
	h := newHarness(t)
	same := func(in lessonplan.TransformInput) lessonplan.Transformed {
		return lessonplan.Transformed{Content: in.Content.Clone(), Summary: "Reescrevi o conteúdo do plano inteiro com nova redação."}
	}
	s := h.withScript(same, same, same)
	p, err := h.svc.Generate(h.ctx(), h.ana, wizard())
	if err != nil {
		t.Fatal(err)
	}
	_, err = h.svc.ApplyAI(h.ctx(), h.ana, p.ID, plans.AIInput{Action: lessonplan.ActionRewrite, ExpectedVersion: p.Version})
	if lessonplan.CodeOf(err) != lessonplan.CodeAIInvalidOutput {
		t.Fatalf("quer ai_invalid_output, veio %v", err)
	}
	if s.calls != 3 {
		t.Fatalf("chamadas à IA = %d, quero 3", s.calls)
	}
}

// QA IA-PROFESSOR A-16: com "Todo o plano", "Gerar rubrica" só altera a
// avaliação; a IA recebe a avaliação como alvo e o resto fica intacto.
func TestApplyAIRubricWithWholePlanTouchesOnlyAssessment(t *testing.T) {
	h := newHarness(t)
	var gotSection lessonplan.Section
	h.withScript(func(in lessonplan.TransformInput) lessonplan.Transformed {
		gotSection = in.Section
		c := in.Content.Clone()
		c.Assessment = []string{"Critério: Insuficiente — a; Básico — b; Adequado — c; Avançado — d"}
		c.Methodology = "a IA mexeu onde não devia"
		return lessonplan.Transformed{Content: c, Summary: "Gerei a rubrica."}
	})
	p, err := h.svc.Generate(h.ctx(), h.ana, wizard())
	if err != nil {
		t.Fatal(err)
	}
	res, err := h.svc.ApplyAI(h.ctx(), h.ana, p.ID, plans.AIInput{Action: lessonplan.ActionGenerateRubric, Section: lessonplan.SectionAll, ExpectedVersion: p.Version})
	if err != nil {
		t.Fatalf("ApplyAI: %v", err)
	}
	if gotSection != lessonplan.SectionAssessment {
		t.Errorf("seção enviada à IA = %q, quer assessment", gotSection)
	}
	c := res.Plan.Content
	if len(c.Assessment) != 1 || c.Methodology != p.Content.Methodology {
		t.Errorf("avaliação %v; metodologia %q (quer a original %q)", c.Assessment, c.Methodology, p.Content.Methodology)
	}
}
