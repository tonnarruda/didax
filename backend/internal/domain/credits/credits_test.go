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

// CR-01, D3: perguntas + plano somam os 9 do fluxo completo da proposta.
func TestWeightsMatchProposal(t *testing.T) {
	want := map[usage.Feature]int{
		usage.FeaturePlanClarify: 1, usage.FeaturePlanGenerate: 8, usage.FeaturePlanTransform: 4,
		usage.FeaturePlanAnnual: 5, usage.FeaturePlanSequence: 5, usage.FeatureAssessment: 3,
		usage.FeatureMaterial: 5, usage.FeatureQuestions: 5, usage.FeatureFeedback: 5,
		usage.FeatureScanGrade: 5, usage.FeatureChat: 5,
	}
	for f, w := range want {
		if got, _ := credits.Weight(f); got != w {
			t.Errorf("Weight(%s) = %d, quer %d", f, got, w)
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
