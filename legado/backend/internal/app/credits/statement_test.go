package credits_test

import (
	"context"
	"testing"
	"time"

	appcredits "github.com/tonnarruda/didax/backend/internal/app/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// CR-13: extrato do mês da escola, separado por mês, com origem do crédito,
// devoluções, liberações e nomes do cadastro (inclusive de quem saiu).
func TestSchoolStatement(t *testing.T) {
	h := newHarness(t, 2, 6, school.CreditsActive)
	h.svc = appcredits.New(h.repo, h.repo, h.repo, h.clock, &sys.SeqIDGen{}, nil).WithUsers(h.repo)
	ctx := context.Background()
	reserve := func(user string, f usage.Feature, key string) appcredits.Reservation {
		t.Helper()
		r, err := h.svc.Reserve(ctx, appcredits.ReserveInput{TenantID: tenant, UserID: user, Feature: f, Key: key})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	// Novembro: p1 gasta a franquia (6) com um plano; o resto sai do pacote.
	h.grant(t, 50)
	a := reserve("usr_p1", usage.FeaturePlanGenerate, "a")
	reserve("usr_p2", usage.FeaturePlanGenerate, "b")
	if err := h.svc.Refund(ctx, a, 2, ""); err != nil {
		t.Fatal(err)
	}
	// p2 sai da escola: o nome continua no extrato.
	u, _ := h.repo.FindUserByID(ctx, "usr_p2")
	u.Status = identity.StatusDisabled
	_ = h.repo.UpdateUser(ctx, u)

	// Dezembro: outro uso, que não pode aparecer no extrato de novembro.
	h.clock.T = time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	reserve("usr_p1", usage.FeaturePlanGenerate, "c")

	nov, err := h.svc.Statement(ctx, tenant, "2026-11")
	if err != nil {
		t.Fatal(err)
	}
	plan := a.Credits
	if nov.Current || nov.Allowance != 6 || nov.Uses != 2 || nov.Used != 2*plan-2 || nov.Refunded != 2 || nov.Granted != 50 {
		t.Fatalf("novembro = %+v", nov)
	}
	if nov.FromAllowance+nov.FromPackages+nov.Overage != nov.Used {
		t.Fatalf("origens não somam o usado: %+v", nov)
	}
	if len(nov.ByUser) != 2 || nov.ByUser[0].UserID != "usr_p2" || nov.ByUser[0].Name != "usr_p2" || nov.ByUser[1].Credits != plan-2 {
		t.Fatalf("por pessoa = %+v", nov.ByUser)
	}
	if len(nov.ByFeature) != 1 || nov.ByFeature[0].Uses != 2 {
		t.Fatalf("por funcionalidade = %+v", nov.ByFeature)
	}
	for _, e := range nov.Entries {
		if e.Period != "2026-11" {
			t.Fatalf("linha de outro mês no extrato de novembro: %+v", e)
		}
	}

	dec, err := h.svc.Statement(ctx, tenant, "")
	if err != nil || dec.Period != "2026-12" || !dec.Current || dec.Uses != 1 {
		t.Fatalf("mês atual = %+v %v", dec, err)
	}
	if len(dec.Periods) != 2 || dec.Periods[0] != "2026-12" || dec.Periods[1] != "2026-11" {
		t.Fatalf("meses para escolher = %v", dec.Periods)
	}
	for _, bad := range []string{"2027-01", "2026-13", "novembro", "2026-1"} {
		if _, err := h.svc.Statement(ctx, tenant, bad); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Errorf("mês %q = %v", bad, err)
		}
	}
}
