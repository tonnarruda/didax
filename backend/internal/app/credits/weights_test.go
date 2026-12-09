package credits_test

import (
	"context"
	"testing"
	"time"

	appcredits "github.com/tonnarruda/didax/backend/internal/app/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// CR-21: tabela de pesos gravada pelo backoffice, versionada, com trava de
// versão e cache curto entre instâncias.
func TestWeightTableSaveAndCharge(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t, 1, 1000, school.CreditsActive)
	h.svc.WithWeights(h.repo)

	cur, err := h.svc.CurrentWeights(ctx)
	if err != nil || !cur.Default || cur.Version != credits.WeightsVersion || cur.Weights[usage.FeatureChat] != 1 {
		t.Fatalf("sem versão gravada vale a do código: %+v %v", cur, err)
	}
	// Reserva antes da mudança: chat a 1, versão do código.
	before, err := h.reserve(t, usage.FeatureChat, "antes")
	if err != nil || before.Credits != 1 || before.UnitWeight != 1 || before.WeightsVersion != credits.WeightsVersion {
		t.Fatalf("reserva antes = %+v %v", before, err)
	}

	next := credits.Weights()
	next[usage.FeatureChat] = 7
	save := func(base, note string, w map[usage.Feature]int) (credits.WeightTable, error) {
		return h.svc.SaveWeights(ctx, appcredits.SaveWeightsInput{BaseVersion: base, Weights: w, Note: note, OperatorID: "opr_1"})
	}
	for name, tc := range map[string]struct {
		base, note string
		w          map[usage.Feature]int
		code       lessonplan.Code
	}{
		"sem motivo":         {credits.WeightsVersion, "  ", next, lessonplan.CodeValidation},
		"versão velha":       {"2026-10-v1", "x", next, lessonplan.CodeConflict},
		"nada mudou":         {credits.WeightsVersion, "x", credits.Weights(), lessonplan.CodeValidation},
		"peso fora da faixa": {credits.WeightsVersion, "x", map[usage.Feature]int{usage.FeatureChat: 0}, lessonplan.CodeValidation},
	} {
		if _, err := save(tc.base, tc.note, tc.w); lessonplan.CodeOf(err) != tc.code {
			t.Errorf("%s: erro = %v", name, err)
		}
	}
	if cur, _ := h.svc.CurrentWeights(ctx); !cur.Default {
		t.Fatalf("recusas gravaram algo: %+v", cur)
	}

	saved, err := save(credits.WeightsVersion, " chat custa mais que o previsto ", next)
	if err != nil {
		t.Fatal(err)
	}
	// Relógio em novembro: primeira versão do mês.
	if saved.Version != "2026-11-v1" || saved.Note != "chat custa mais que o previsto" || saved.OperatorID != "opr_1" || saved.Default {
		t.Fatalf("versão gravada = %+v", saved)
	}
	// Vale na hora nesta instância; a cobrança grava a versão nova.
	after, err := h.reserve(t, usage.FeatureChat, "depois")
	if err != nil || after.Credits != 7 || after.UnitWeight != 7 || after.WeightsVersion != "2026-11-v1" {
		t.Fatalf("reserva depois = %+v %v", after, err)
	}
	// A devolução da reserva antiga continua na versão e no peso dela.
	if err := h.svc.Refund(ctx, before, before.Credits, ""); err != nil {
		t.Fatal(err)
	}
	entries, _ := h.svc.Entries(ctx, tenant, 10)
	versions := map[string]string{}
	for _, e := range entries {
		versions[e.ID] = e.WeightsVersion
	}
	if versions["antes"] != credits.WeightsVersion || versions["antes:refund"] != credits.WeightsVersion || versions["depois"] != "2026-11-v1" {
		t.Fatalf("versões no extrato = %v", versions)
	}
	// Repetir a chave antiga devolve a reserva original, com o peso dela.
	if again, err := h.reserve(t, usage.FeatureChat, "antes"); err != nil || again.Credits != 1 || again.UnitWeight != 1 {
		t.Fatalf("repetição = %+v %v", again, err)
	}

	// Salvar em cima da versão do código de novo: outra pessoa já mudou.
	if _, err := save(credits.WeightsVersion, "x", next); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("base desatualizada = %v", err)
	}
	third := credits.Weights()
	third[usage.FeatureChat] = 6
	if v, err := save("2026-11-v1", "volta um pouco", third); err != nil || v.Version != "2026-11-v2" {
		t.Fatalf("segunda versão = %+v %v", v, err)
	}
	hist, err := h.svc.WeightHistory(ctx)
	if err != nil || len(hist) != 3 || hist[0].Version != "2026-11-v2" || hist[1].Version != "2026-11-v1" || !hist[2].Default {
		t.Fatalf("histórico = %+v %v", hist, err)
	}
}

// Outra instância da API (outro Service no mesmo banco) vê a versão nova em
// até 30 s, não na hora.
func TestWeightTableCacheAcrossInstances(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t, 1, 1000, school.CreditsActive)
	h.svc.WithWeights(h.repo)
	otherClock := &sys.FixedClock{T: t0}
	other := appcredits.New(h.repo, h.repo, h.repo, otherClock, &sys.SeqIDGen{}, nil).WithWeights(h.repo)
	if cur, _ := other.CurrentWeights(ctx); cur.Weights[usage.FeatureChat] != 1 {
		t.Fatalf("outra instância antes = %v", cur.Weights)
	}
	next := credits.Weights()
	next[usage.FeatureChat] = 9
	if _, err := h.svc.SaveWeights(ctx, appcredits.SaveWeightsInput{BaseVersion: credits.WeightsVersion, Weights: next, Note: "x"}); err != nil {
		t.Fatal(err)
	}
	otherClock.Advance(29 * time.Second)
	if cur, _ := other.CurrentWeights(ctx); cur.Weights[usage.FeatureChat] != 1 {
		t.Fatalf("dentro do cache = %v", cur.Weights[usage.FeatureChat])
	}
	otherClock.Advance(2 * time.Second)
	if cur, _ := other.CurrentWeights(ctx); cur.Weights[usage.FeatureChat] != 9 {
		t.Fatalf("depois do cache = %v", cur.Weights[usage.FeatureChat])
	}
}

// Tabela gravada antes de uma funcionalidade existir (ex.: produção gravou
// pesos antes da recuperação da F2-07): a funcionalidade nova herda o peso
// do código, e os pesos gravados continuam valendo.
func TestStoredTableInheritsNewFeatures(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t, 1, 1000, school.CreditsActive)
	h.svc.WithWeights(h.repo)
	old := credits.Weights()
	delete(old, usage.FeatureRecovery)
	old[usage.FeatureChat] = 9
	if err := h.repo.InsertCreditWeights(ctx, credits.WeightTable{Version: "2026-11-v9", Weights: old, At: time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC), Note: "antiga"}); err != nil {
		t.Fatal(err)
	}
	cur, err := h.svc.CurrentWeights(ctx)
	if err != nil || cur.Weights[usage.FeatureRecovery] != 4 || cur.Weights[usage.FeatureChat] != 9 || cur.Version != "2026-11-v9" {
		t.Fatalf("tabela em vigor = %+v %v", cur, err)
	}
	res, err := h.reserve(t, usage.FeatureRecovery, "recuperacao")
	if err != nil || res.Credits != 4 {
		t.Fatalf("reserva da recuperação = %+v %v", res, err)
	}
}

// Revisão de dez/2026: a API grava a tabela do código como versão nova, uma
// vez só, quando a tabela gravada em produção é diferente; sem tabela gravada
// (vale a do código) ou já igual, não grava nada.
func TestApplyCodeWeightsOnce(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t, 1, 1000, school.CreditsActive)
	h.svc.WithWeights(h.repo)
	if v, err := h.svc.ApplyCodeWeights(ctx, "revisão"); err != nil || v != "" {
		t.Fatalf("sem tabela gravada = %q %v", v, err)
	}
	old := credits.Weights()
	old[usage.FeatureAssessment] = 8
	old[usage.FeatureChat] = 2
	if err := h.repo.InsertCreditWeights(ctx, credits.WeightTable{Version: "2026-11-v7", Weights: old, At: t0.Add(-time.Hour), Note: "ajustes"}); err != nil {
		t.Fatal(err)
	}
	v, err := h.svc.ApplyCodeWeights(ctx, "revisão")
	if err != nil || v != "2026-11-v8" {
		t.Fatalf("primeira aplicação = %q %v", v, err)
	}
	cur, _ := h.svc.CurrentWeights(ctx)
	if cur.Version != v || cur.OperatorID != appcredits.CodeWeightsOperator || !credits.SameWeights(cur.Weights, credits.Weights()) {
		t.Fatalf("tabela em vigor = %+v", cur)
	}
	// Um operador muda de novo pelo backoffice: a revisão não volta por cima.
	mine := credits.Weights()
	mine[usage.FeatureChat] = 3
	if _, err := h.svc.SaveWeights(ctx, appcredits.SaveWeightsInput{BaseVersion: v, Weights: mine, Note: "ajuste do operador"}); err != nil {
		t.Fatal(err)
	}
	if v, err := h.svc.ApplyCodeWeights(ctx, "revisão"); err != nil || v != "" {
		t.Fatalf("segunda aplicação = %q %v", v, err)
	}
	if cur, _ := h.svc.CurrentWeights(ctx); cur.Weights[usage.FeatureChat] != 3 {
		t.Fatalf("a revisão sobrescreveu o operador: %+v", cur)
	}
}
