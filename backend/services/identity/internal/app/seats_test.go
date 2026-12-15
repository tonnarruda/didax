package app

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	billingapi "github.com/tonnarruda/didax/backend/services/billing/api"
	"github.com/tonnarruda/didax/backend/services/identity/internal/domain"
	"github.com/tonnarruda/didax/backend/services/identity/internal/store"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

// fakeSeatPolicy aplica a regra do contrato do BillingClient.CheckSeatEntry
// (FR-52, FR-54) e guarda o que o identity pediu. A regra real é testada no
// billing; aqui importa o que o identity manda e o que faz com a resposta.
type fakeSeatPolicy struct {
	mu      sync.Mutex
	total   int
	status  string
	err     error
	entries []billingapi.SeatEntry
}

func (f *fakeSeatPolicy) CheckSeatEntry(_ context.Context, _ string, e billingapi.SeatEntry) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.entries = append(f.entries, e)
	if f.err != nil {
		return f.err
	}
	blocked := f.status == billingapi.StatusSuspended || f.status == billingapi.StatusCanceled
	if blocked && (e.Kind == billingapi.SeatEntryInvite || e.Kind == billingapi.SeatEntryReactivate) {
		return errs.NewPaymentRequired("bloqueada")
	}
	if e.AsTeacher && !e.OccupiesNow && e.UsedSeats >= f.total {
		return errs.NewPaymentRequired("Limite de professores contratados atingido.")
	}
	return nil
}

func (f *fakeSeatPolicy) last() billingapi.SeatEntry {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.entries[len(f.entries)-1]
}

type fakeSchools struct {
	exists map[string]bool
	err    error
}

func (f fakeSchools) SchoolExists(_ context.Context, id string) (bool, error) {
	return f.exists[id], f.err
}

func (e env) withPorts(total int, status string) *fakeSeatPolicy {
	p := &fakeSeatPolicy{total: total, status: status}
	e.svc.SetPorts(p, fakeSchools{exists: map[string]bool{e.school: true}})
	return p
}

func (e env) tryInvite(a domain.Actor, email string, role reqctx.Role) (InviteResult, error) {
	return e.svc.Invite(context.Background(), InviteInput{Actor: a, SchoolID: e.school, Email: email, Name: "Pessoa Teste", Role: role})
}

// AC-52: 2 vagas — dois convites; o 3º 402; revogar libera; reativar com vagas cheias 402; subir para 3 reativa.
func TestIntegrationAC52Seats(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	p := e.withPorts(2, billingapi.StatusActive)
	admin := e.user(t, "Dir Escola", "dir@x.test", "dir.escola", true)
	e.member(t, admin.ID, e.school, reqctx.RoleSchoolAdmin, domain.StatusActive)
	a := actor(admin.ID, reqctx.RoleSchoolAdmin)

	first := e.invite(t, a, e.school, "p1@x.test", "Prof Um", reqctx.RoleTeacher)
	if got := p.last(); got != (billingapi.SeatEntry{Kind: billingapi.SeatEntryInvite, AsTeacher: true, UsedSeats: 0}) {
		t.Fatalf("1º pedido = %+v", got)
	}
	e.invite(t, a, e.school, "p2@x.test", "Prof Dois", reqctx.RoleTeacher)
	if p.last().UsedSeats != 1 {
		t.Fatalf("2º pedido = %+v", p.last())
	}
	_, err := e.tryInvite(a, "p3@x.test", reqctx.RoleTeacher)
	if !errs.Is(err, errs.PaymentRequired) || message(err) != "Limite de professores contratados atingido." {
		t.Fatalf("3º: %v", err)
	}
	if p.last().UsedSeats != 2 {
		t.Fatalf("3º pedido = %+v", p.last())
	}
	// O 402 vem antes de criar vínculo: a pessoa não aparece como convidada.
	if u, err := e.repo.UserByEmail(ctx, "p3@x.test"); err == nil {
		if _, err := e.repo.Membership(ctx, u.ID, e.school); !errs.Is(err, errs.NotFound) {
			t.Fatalf("vínculo criado apesar do 402: %v", err)
		}
	}

	// Reconvidar um professor ainda convidado não pede vaga nova.
	e.invite(t, a, e.school, "p1@x.test", "Prof Um", reqctx.RoleTeacher)
	if got := p.last(); !got.OccupiesNow || got.UsedSeats != 0 {
		t.Fatalf("reconvite = %+v", got)
	}

	// Revogar o convite de p1 libera a vaga.
	invs, _ := e.svc.ListInvites(ctx, a, e.school)
	var p1Invite string
	for _, iv := range invs {
		if iv.UserID == first.User.ID {
			p1Invite = iv.ID
		}
	}
	if err := e.svc.RevokeInvite(ctx, a, e.school, p1Invite); err != nil {
		t.Fatal(err)
	}
	third := e.invite(t, a, e.school, "p3@x.test", "Prof Tres", reqctx.RoleTeacher)
	if p.last().UsedSeats != 1 {
		t.Fatalf("depois de revogar = %+v", p.last())
	}

	// p3 aceita; suspende p3; p1 é convidado de novo (ocupa a vaga livre); reativar p3 → 402.
	if _, err := e.svc.AcceptInvite(ctx, AcceptInput{Token: tokenOf(third.Link), Password: pw, Name: "Prof Tres"}); err != nil {
		t.Fatal(err)
	}
	suspend, active := domain.StatusSuspended, domain.StatusActive
	if _, err := e.svc.ChangeMember(ctx, a, e.school, third.User.ID, domain.MemberChange{Status: &suspend}); err != nil {
		t.Fatal(err)
	}
	e.invite(t, a, e.school, "p1@x.test", "Prof Um", reqctx.RoleTeacher)
	_, err = e.svc.ChangeMember(ctx, a, e.school, third.User.ID, domain.MemberChange{Status: &active})
	if !errs.Is(err, errs.PaymentRequired) {
		t.Fatalf("reativar com vagas cheias: %v", err)
	}
	if got := p.last(); got != (billingapi.SeatEntry{Kind: billingapi.SeatEntryReactivate, AsTeacher: true, UsedSeats: 2}) {
		t.Fatalf("pedido de reativação = %+v", got)
	}
	if m, _ := e.repo.Membership(ctx, third.User.ID, e.school); m.Status != domain.StatusSuspended {
		t.Fatalf("402 mudou o vínculo: %+v", m)
	}
	// Sobe para 3 vagas: reativa.
	p.total = 3
	if m, err := e.svc.ChangeMember(ctx, a, e.school, third.User.ID, domain.MemberChange{Status: &active}); err != nil || m.Status != domain.StatusActive {
		t.Fatalf("reativar com 3 vagas: %+v %v", m, err)
	}
	// Suspender nunca consulta o billing.
	n := len(p.entries)
	if _, err := e.svc.ChangeMember(ctx, a, e.school, third.User.ID, domain.MemberChange{Status: &suspend}); err != nil || len(p.entries) != n {
		t.Fatalf("suspender consultou o billing: %v", err)
	}
}

// FR-51: convite vencido também libera a vaga; contagem por escola em lote.
func TestIntegrationSeatCountPendingOnly(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	p := e.withPorts(1, billingapi.StatusActive)
	e.invite(t, ops, e.school, "p1@x.test", "Prof Um", reqctx.RoleTeacher)
	if _, err := e.tryInvite(ops, "p2@x.test", reqctx.RoleTeacher); !errs.Is(err, errs.PaymentRequired) {
		t.Fatalf("com a vaga ocupada: %v", err)
	}
	e.clock.Advance(337 * time.Hour) // o convite de 14 dias venceu
	e.invite(t, ops, e.school, "p2@x.test", "Prof Dois", reqctx.RoleTeacher)
	if p.last().UsedSeats != 0 {
		t.Fatalf("convite vencido contou: %+v", p.last())
	}

	other := bson.NewObjectID().Hex()
	ana := e.user(t, "Ana Lima", "ana@x.test", "ana.lima", true)
	bia := e.user(t, "Bia Lima", "bia@x.test", "bia.lima", true)
	cid := e.user(t, "Cid Lima", "cid@x.test", "cid.lima", true)
	e.member(t, ana.ID, other, reqctx.RoleTeacher, domain.StatusActive)
	e.member(t, bia.ID, other, reqctx.RoleTeacher, domain.StatusSuspended)
	e.member(t, cid.ID, other, reqctx.RoleCoordinator, domain.StatusActive)
	e.member(t, bia.ID, e.school, reqctx.RoleTeacher, domain.StatusInvited) // INVITED sem convite: não ocupa

	client := NewClient(e.svc)
	empty := bson.NewObjectID().Hex()
	got, err := client.UsedTeacherSeats(ctx, []string{e.school, other, empty})
	if err != nil || !reflect.DeepEqual(got, map[string]int{e.school: 1, other: 1, empty: 0}) {
		t.Fatalf("= %v %v", got, err)
	}
	if _, err := client.UsedTeacherSeats(ctx, []string{"x"}); !errs.Is(err, errs.Invalid) {
		t.Fatal(err)
	}
	if _, err := client.UsedTeacherSeats(ctx, make([]string, 501)); !errs.Is(err, errs.Invalid) {
		t.Fatal(err)
	}
	if got, err := client.UsedTeacherSeats(ctx, nil); err != nil || len(got) != 0 {
		t.Fatal(got, err)
	}
}

// AC-53: assinatura suspensa → convite de qualquer papel 402; troca de papel só pelas vagas.
func TestIntegrationAC53Suspended(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	p := e.withPorts(10, billingapi.StatusSuspended)
	_, err := e.tryInvite(ops, "c@x.test", reqctx.RoleCoordinator)
	if !errs.Is(err, errs.PaymentRequired) {
		t.Fatalf("coordenador: %v", err)
	}
	if got := p.last(); got != (billingapi.SeatEntry{Kind: billingapi.SeatEntryInvite}) {
		t.Fatalf("pedido = %+v", got)
	}
	// Troca de papel de coordenador ativo para professor: só vagas (FR-54 não cita).
	cid := e.user(t, "Cid Lima", "cid@x.test", "cid.lima", true)
	e.member(t, cid.ID, e.school, reqctx.RoleCoordinator, domain.StatusActive)
	teacher := reqctx.RoleTeacher
	if _, err := e.svc.ChangeMember(ctx, ops, e.school, cid.ID, domain.MemberChange{Role: &teacher}); err != nil {
		t.Fatal(err)
	}
	if got := p.last(); got != (billingapi.SeatEntry{Kind: billingapi.SeatEntryRoleChange, AsTeacher: true, UsedSeats: 0}) {
		t.Fatalf("pedido = %+v", got)
	}
	// E de volta para coordenador: não ocupa vaga, mas o billing é consultado.
	coord := reqctx.RoleCoordinator
	if _, err := e.svc.ChangeMember(ctx, ops, e.school, cid.ID, domain.MemberChange{Role: &coord}); err != nil {
		t.Fatal(err)
	}
	if got := p.last(); got != (billingapi.SeatEntry{Kind: billingapi.SeatEntryRoleChange, OccupiesNow: true}) {
		t.Fatalf("pedido = %+v", got)
	}
	// Erro do billing (fora do ar) não deixa passar.
	p.err = errors.New("billing fora do ar")
	if _, err := e.tryInvite(ops, "d@x.test", reqctx.RoleCoordinator); err == nil {
		t.Fatal("convite passou com o billing fora do ar")
	}
}

// AC-55: backoffice em escola inexistente → 404; nas rotas da escola não consulta.
func TestIntegrationAC55SchoolMustExist(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.withPorts(10, billingapi.StatusActive)
	ghost := bson.NewObjectID().Hex()
	call := func(name string, err error) {
		t.Helper()
		if !errs.Is(err, errs.NotFound) || message(err) != MsgSchoolNotFound {
			t.Errorf("%s: %v", name, err)
		}
	}
	_, err := e.svc.Invite(ctx, InviteInput{Actor: ops, SchoolID: ghost, Email: "a@x.test", Name: "Ana Lima", Role: reqctx.RoleSchoolAdmin})
	call("Invite", err)
	_, err = e.svc.ListMembers(ctx, ops, ghost, storeFilter())
	call("ListMembers", err)
	_, err = e.svc.ListInvites(ctx, ops, ghost)
	call("ListInvites", err)
	call("RevokeInvite", e.svc.RevokeInvite(ctx, ops, ghost, bson.NewObjectID().Hex()))
	ana := e.user(t, "Ana Lima", "ana@x.test", "ana.lima", true)
	e.member(t, ana.ID, ghost, reqctx.RoleTeacher, domain.StatusActive)
	susp := domain.StatusSuspended
	_, err = e.svc.ChangeMember(ctx, ops, ghost, ana.ID, domain.MemberChange{Status: &susp})
	call("ChangeMember", err)
	if _, err := e.svc.ListMembers(ctx, ops, e.school, storeFilter()); err != nil {
		t.Fatalf("escola existente: %v", err)
	}
	// Sem a porta (modo isolado), não confere.
	e.svc.SetPorts(nil, nil)
	if _, err := e.svc.ListMembers(ctx, ops, ghost, storeFilter()); err != nil {
		t.Fatalf("sem porta: %v", err)
	}
	// Erro do diretório é propagado.
	e.svc.SetPorts(nil, fakeSchools{err: errors.New("school fora")})
	if _, err := e.svc.ListMembers(ctx, ops, e.school, storeFilter()); err == nil || errs.Is(err, errs.NotFound) {
		t.Fatalf("erro do diretório: %v", err)
	}
}

func storeFilter() store.MemberFilter { return store.MemberFilter{} }
