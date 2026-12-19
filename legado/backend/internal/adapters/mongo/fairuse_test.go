package mongo_test

import (
	"context"
	"testing"
)

// SPEC-022 UJ-02: o limite do alerta sobrevive ao Mongo; sem configuração, 0
// (o serviço usa o padrão de US$ 15).
func TestFairUseThresholdMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	if v, err := repo.FairUseThreshold(ctx); err != nil || v != 0 {
		t.Fatalf("sem configuração = %d %v", v, err)
	}
	if err := repo.SetFairUseThreshold(ctx, 20_000_000, t0); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetFairUseThreshold(ctx, 25_000_000, t0); err != nil {
		t.Fatal(err)
	}
	if v, err := repo.FairUseThreshold(ctx); err != nil || v != 25_000_000 {
		t.Fatalf("relido = %d %v", v, err)
	}
}
