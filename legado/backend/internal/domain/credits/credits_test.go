package credits_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// CR-01: toda funcionalidade de IA tem peso; "desconhecida" não tem.
func TestEveryFeatureHasWeight(t *testing.T) {
	for _, f := range usage.Features() {
		if w, ok := credits.Weight(f); !ok || w < 1 {
			t.Errorf("funcionalidade %q sem peso (w=%d)", f, w)
		}
	}
	if _, ok := credits.Weight(usage.FeatureUnknown); ok {
		t.Fatal("desconhecida não pode ter peso")
	}
}

// Revisão de dez/2026 (prd/revisao-precos-ia.md) e calibração da v9
// (prd/calibracao-creditos-ia.md): correção por foto 3 por folha, discursivas
// 2 por entrega. v10: correção por questão (P3), 1 por bloco de 10 respostas
// novas (prd/correcao-discursiva-por-questao.md, RN-P3-27).
func TestWeightsMatchProposal(t *testing.T) {
	want := map[usage.Feature]int{
		usage.FeaturePlanClarify: 1, usage.FeaturePlanGenerate: 6, usage.FeaturePlanTransform: 1,
		usage.FeaturePlanAnnual: 7, usage.FeaturePlanSequence: 5,
		usage.FeatureQuestions: 4, usage.FeatureAssessment: 4, usage.FeatureRecovery: 4,
		usage.FeatureMaterial: 1, usage.FeatureQuiz: 2, usage.FeatureQuizEdit: 2,
		usage.FeatureScanGrade: 3, usage.FeatureOpenGrade: 2, usage.FeatureFeedback: 1, usage.FeatureChat: 1,
		usage.FeatureOpenGradeBatch: 1, usage.FeatureTranscription: 1,
	}
	if len(want) != len(usage.Features()) {
		t.Fatalf("a tabela da revisão cobre %d funcionalidades, o produto tem %d", len(want), len(usage.Features()))
	}
	for f, w := range want {
		if got, _ := credits.Weight(f); got != w {
			t.Errorf("Weight(%s) = %d, quer %d", f, got, w)
		}
	}
}

// Questões, prova e recuperação: o peso vale por lote de até 10 questões.
func TestQuestionBatches(t *testing.T) {
	for count, want := range map[int]int{0: 1, 1: 1, 10: 1, 11: 2, 15: 2, 20: 2, 21: 3, 50: 5} {
		if got := credits.QuestionBatches(count); got != want {
			t.Errorf("QuestionBatches(%d) = %d, quer %d", count, got, want)
		}
	}
}

// v9: correções sem bloco (por folha e por entrega). A leitura da página de
// respostas discursivas é por bloco de 10 páginas (RN-U10).
func TestBlocks(t *testing.T) {
	if credits.BlockSize(usage.FeatureScanGrade) != 1 || credits.BlockSize(usage.FeatureOpenGrade) != 1 ||
		credits.BlockSize(usage.FeatureTranscription) != 10 || len(credits.BlockSizes()) != 1 {
		t.Fatalf("tamanhos de bloco = %v", credits.BlockSizes())
	}
	cases := []struct{ before, after, size, want int }{
		{0, 1, 4, 1},  // a primeira folha abre o bloco
		{1, 4, 4, 0},  // até a quarta, mesmo bloco
		{4, 5, 4, 1},  // a quinta abre outro
		{0, 10, 4, 3}, // 10 folhas de uma vez: 3 blocos
		{5, 4, 4, -1}, // devolver a quinta fecha o segundo bloco
		{3, 2, 4, 0},  // devolver dentro do bloco não fecha nada
		{-2, 1, 5, 1}, // contador negativo conta como zero
	}
	for _, c := range cases {
		if got := credits.BlocksOpened(c.before, c.after, c.size); got != c.want {
			t.Errorf("BlocksOpened(%d, %d, %d) = %d, quer %d", c.before, c.after, c.size, got, c.want)
		}
	}
}

// CR-02: o mês vira às 00:00 de Brasília (03:00 UTC do dia 1).
func TestPeriodTurnsAtBrasiliaMidnight(t *testing.T) {
	cases := map[time.Time]string{
		time.Date(2026, 12, 1, 2, 59, 59, 0, time.UTC): "2026-11",
		time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC):   "2026-12",
		time.Date(2027, 1, 1, 2, 0, 0, 0, time.UTC):    "2026-12",
	}
	for at, want := range cases {
		if got := credits.Period(at); got != want {
			t.Errorf("Period(%s) = %s, quer %s", at, got, want)
		}
	}
}

// CR-05, CR-10: pacote vale 12 meses, com quantidade e motivo validados.
func TestNewGrant(t *testing.T) {
	now := time.Date(2026, 6, 22, 15, 0, 0, 0, time.UTC)
	g, err := credits.NewGrant("grt_1", "sch_a", 1500, credits.ReasonSold, "pacote M", "opr_1", now)
	if err != nil {
		t.Fatal(err)
	}
	if g.Remaining != 1500 || !g.ExpiresAt.Equal(time.Date(2027, 6, 22, 15, 0, 0, 0, time.UTC)) {
		t.Fatalf("pacote = %+v", g)
	}
	if !g.Usable(now) || g.Usable(g.ExpiresAt) {
		t.Fatal("vale até antes do vencimento, não no instante do vencimento")
	}
	for _, bad := range []struct {
		n int
		r credits.Reason
	}{{0, credits.ReasonSold}, {credits.MaxGrant + 1, credits.ReasonSold}, {10, "brinde"}} {
		if _, err := credits.NewGrant("grt_x", "sch_a", bad.n, bad.r, "", "", now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Errorf("NewGrant(%d, %s) = %v", bad.n, bad.r, err)
		}
	}
}

func TestGrantSource(t *testing.T) {
	if id := credits.GrantID(credits.GrantSource("grt_9")); id != "grt_9" {
		t.Fatalf("GrantID = %q", id)
	}
	if credits.GrantID(credits.SourceAllowance) != "" || credits.GrantID("grant:") != "" {
		t.Fatal("origem fora de pacote deveria dar vazio")
	}
}

func TestPeriodRemainingNeverNegative(t *testing.T) {
	p := credits.PeriodState{Allowance: 100, Used: 105}
	if p.Remaining() != 0 {
		t.Fatalf("Remaining = %d", p.Remaining())
	}
}

func TestPreviousPeriod(t *testing.T) {
	for in, want := range map[string]string{"2026-11": "2026-10", "2027-01": "2026-12", "x": ""} {
		if got := credits.PreviousPeriod(in); got != want {
			t.Errorf("PreviousPeriod(%s) = %q, quer %q", in, got, want)
		}
	}
}

// Cobranças antigas guardaram só a versão: o peso daquela época vem da tabela
// do código da versão, não da de hoje.
func TestCodeWeightByVersion(t *testing.T) {
	if w, ok := credits.CodeWeight("2026-12-v1", usage.FeatureAssessment); !ok || w != 3 {
		t.Fatalf("prova em 2026-12-v1 = %d %v", w, ok)
	}
	if w, ok := credits.CodeWeight("2026-11-v2", usage.FeatureScanGrade); !ok || w != 5 {
		t.Fatalf("foto em 2026-11-v2 = %d %v", w, ok)
	}
	if w, ok := credits.CodeWeight(credits.WeightsVersion, usage.FeatureAssessment); !ok || w != 4 {
		t.Fatalf("prova hoje = %d %v", w, ok)
	}
	if _, ok := credits.CodeWeight("2026-11-v2", usage.FeatureQuiz); ok {
		t.Fatal("quiz não existia em 2026-11-v2")
	}
	if _, ok := credits.CodeWeight("2027-01-v1", usage.FeatureChat); ok {
		t.Fatal("versão desconhecida")
	}
}

// Tabela gravada sem a funcionalidade herdava o peso do código daquela data.
func TestCodeWeightAt(t *testing.T) {
	cases := []struct {
		at   time.Time
		f    usage.Feature
		want int
	}{
		{time.Date(2026, 12, 7, 20, 12, 0, 0, time.UTC), usage.FeatureQuiz, 5},       // 2026-12-v1
		{time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC), usage.FeatureScanGrade, 5},  // 2026-11-v2
		{time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC), usage.FeatureScanGrade, 2},   // 2026-12-v1
		{time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC), usage.FeatureAssessment, 4}, // hoje
		{time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC), usage.FeatureAssessment, 3},  // antes de tudo: a primeira
	}
	for _, c := range cases {
		if got, _ := credits.CodeWeightAt(c.at, c.f); got != c.want {
			t.Errorf("CodeWeightAt(%s, %s) = %d, quer %d", c.at.Format(time.RFC3339), c.f, got, c.want)
		}
	}
}

// Letramento: produção textual (Sonnet) e ENEM (Haiku) com pesos separados.
func TestLiteracyWeights(t *testing.T) {
	for f, w := range map[usage.Feature]int{usage.FeatureLiteracyEvaluate: 8, usage.FeatureLiteracyEnem: 4, usage.FeatureLiteracyTranscribe: 1, usage.FeatureLiteracyPrompt: 3} {
		if got, _ := credits.Weight(f); got != w {
			t.Errorf("Weight(%s) = %d, quer %d", f, got, w)
		}
	}
	// A v8 continua contando as cobranças antigas com o peso da época.
	if w, ok := credits.CodeWeight("2026-12-v8", usage.FeatureScanGrade); !ok || w != 1 {
		t.Fatalf("v8 correcao_scan = %d %v, quer 1", w, ok)
	}
}
