package correctionpacks_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/correctionpacks"
	"github.com/tonnarruda/didax/backend/internal/domain/correctionpack"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// DIDAX-COM-004 R-04: pacote vendido para uma parte tem saldo só dela;
// pacote para as duas (ou antigo, sem escopo) tem saldo único.
func TestChargeFollowsPackScope(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	svc := correctionpacks.New(memrepo.New(), &sys.FixedClock{T: now}, &sys.SeqIDGen{})
	offer := func(id string, n int, scope ...school.Module) correctionpack.Offer {
		return correctionpack.Offer{ID: id, Name: id, Corrections: n, ValidityMonths: 12, Active: true, Scope: scope}
	}
	if _, err := svc.Grant(ctx, "sch_a", offer("enem", 2, school.ModuleRedacaoEnem), "", "ops"); err != nil {
		t.Fatal(err)
	}
	// Só ENEM: a produção textual não tem saldo.
	if err := svc.Charge(ctx, "sch_a", "usr", "k1", school.ModuleProducaoTextual); lessonplan.CodeOf(err) != lessonplan.CodeLiteracyNoCorrections {
		t.Fatalf("produção textual com pacote só ENEM = %v", err)
	}
	if ok, _ := svc.Available(ctx, "sch_a", school.ModuleProducaoTextual); ok {
		t.Fatal("produção textual disponível com pacote só ENEM")
	}
	if err := svc.Charge(ctx, "sch_a", "usr", "k2", school.ModuleRedacaoEnem); err != nil {
		t.Fatalf("ENEM = %v", err)
	}
	// Pacote das duas partes: saldo único, consumido por qualquer uma.
	if _, err := svc.Grant(ctx, "sch_a", offer("ambos", 1, school.ModuleProducaoTextual, school.ModuleRedacaoEnem), "", "ops"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Charge(ctx, "sch_a", "usr", "k3", school.ModuleProducaoTextual); err != nil {
		t.Fatalf("produção textual com pacote das duas = %v", err)
	}
	enem, _ := svc.BalanceFor(ctx, "sch_a", school.ModuleRedacaoEnem)
	text, _ := svc.BalanceFor(ctx, "sch_a", school.ModuleProducaoTextual)
	if enem.Remaining != 1 || text.Remaining != 0 {
		t.Fatalf("saldo ENEM %d, produção textual %d; quer 1 e 0", enem.Remaining, text.Remaining)
	}
	// Pacote antigo, sem escopo, cobre as duas.
	if _, err := svc.Grant(ctx, "sch_a", offer("antigo", 1), "", "ops"); err != nil {
		t.Fatal(err)
	}
	if ok, _ := svc.Available(ctx, "sch_a", school.ModuleProducaoTextual); !ok {
		t.Fatal("pacote sem escopo não cobriu a produção textual")
	}
}

// O escopo só aceita as partes que consomem correção.
func TestOfferScopeValidation(t *testing.T) {
	o := correctionpack.Offer{Name: "x", Corrections: 10, ValidityMonths: 12}
	for _, bad := range [][]school.Module{{school.ModuleFluenciaLeitora}, {school.ModulePlanejamento}, {"quiz"}} {
		o.Scope = bad
		if err := o.Validate(); err == nil {
			t.Fatalf("escopo %v aceito", bad)
		}
	}
	o.Scope = []school.Module{school.ModuleRedacaoEnem, school.ModuleProducaoTextual}
	if err := o.Validate(); err != nil {
		t.Fatalf("escopo das duas = %v", err)
	}
	if n := o.Normalize().Scope; n[0] != school.ModuleProducaoTextual {
		t.Fatalf("escopo fora da ordem do catálogo: %v", n)
	}
}
