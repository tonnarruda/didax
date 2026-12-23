package notifications

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/notification"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// fakeBilling responde como o backoffice: mensalidade vencida mais antiga
// com 5 dias ou mais, ou nada.
type fakeBilling struct {
	chargeID, dueOn string
	ok              bool
	asked           []string
}

func (f *fakeBilling) OverdueNotice(_ context.Context, schoolID string) (string, string, bool, error) {
	f.asked = append(f.asked, schoolID)
	return f.chargeID, f.dueOn, f.ok, nil
}

func billingItems(items []Item) []Item {
	out := []Item{}
	for _, it := range items {
		if it.Kind == notification.KindBillingOverdue {
			out = append(out, it)
		}
	}
	return out
}

// SPEC-026 T-17..T-20: só direção e administração; link do WhatsApp; ler
// apaga até outra mensalidade virar a mais antiga; pagar faz o aviso sumir;
// nada é gravado.
func TestBillingOverdueNotice(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 2, 20, 12, 0, 0, 0, time.UTC)}
	bill := &fakeBilling{chargeID: "ctr_1:2026-02", dueOn: "2026-02-15", ok: true}
	svc := New(nil, repo, nil, clock).WithStore(repo).WithBilling(bill, "5511999990000")

	roles := map[lessonplan.Role]int{
		lessonplan.RoleDirector: 1, lessonplan.RoleAdmin: 1,
		lessonplan.RoleCoordinator: 0, lessonplan.RoleProfessor: 0, lessonplan.RoleStudent: 0,
	}
	for role, want := range roles {
		actor := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_" + string(role), Role: role}
		items, err := svc.List(ctx, actor)
		if err != nil {
			t.Fatal(err)
		}
		if got := len(billingItems(items)); got != want {
			t.Errorf("%s: %d avisos, quer %d", role, got, want)
		}
	}

	dir := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_dir", Role: lessonplan.RoleDirector}
	items, _ := svc.List(ctx, dir)
	it := billingItems(items)[0]
	if it.Title != "Mensalidade do Didax em atraso" || !strings.Contains(it.Body, "desde 15/02") ||
		it.Link != "https://wa.me/5511999990000" || strings.Contains(it.Body, "R$") || it.Read {
		t.Fatalf("aviso: %+v", it)
	}
	if bill.asked[len(bill.asked)-1] != "sch_a" {
		t.Fatal("pergunta pela escola da pessoa")
	}
	// Não fica gravado.
	if saved, _ := repo.ListNotifications(ctx, "sch_a", "usr_dir", 50); len(saved) != 0 {
		t.Fatalf("aviso de atraso não é gravado: %+v", saved)
	}
	// Lido: continua na lista como lido.
	if err := svc.MarkRead(ctx, dir, it.ID); err != nil {
		t.Fatal(err)
	}
	items, _ = svc.List(ctx, dir)
	if !billingItems(items)[0].Read {
		t.Fatal("lido")
	}
	// Outra mensalidade vira a mais antiga: aviso novo, não lido.
	bill.chargeID, bill.dueOn = "ctr_1:2026-03", "2026-03-10"
	items, _ = svc.List(ctx, dir)
	if b := billingItems(items); len(b) != 1 || b[0].Read || !strings.Contains(b[0].Body, "10/03") {
		t.Fatalf("episódio novo: %+v", b)
	}
	// Pago: o aviso some.
	bill.ok = false
	items, _ = svc.List(ctx, dir)
	if len(billingItems(items)) != 0 {
		t.Fatal("em dia: sem aviso")
	}
	// Do núcleo: escola sem módulo pago também recebe (T-18).
	if len(notification.KindBillingOverdue.Modules()) != 0 {
		t.Fatal("aviso de atraso é do núcleo")
	}
	// Sem número configurado: sem link.
	bill.ok = true
	svc.WithBilling(bill, "")
	items, _ = svc.List(ctx, dir)
	if b := billingItems(items)[0]; b.Link != "" || !strings.HasSuffix(b.Body, "Dúvidas: fale com o Didax.") {
		t.Fatalf("sem número: %+v", b)
	}
}
