package domain

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/services/billing/api"
	"github.com/tonnarruda/didax/backend/shared/errs"
)

var t0 = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

func ptr[T any](v T) *T { return &v }

func details(t *testing.T, err error) []string {
	t.Helper()
	e, ok := errs.As(err)
	if !ok || e.Kind != errs.Invalid {
		t.Fatalf("erro = %v, quero Invalid", err)
	}
	var out []string
	for _, d := range e.Details {
		out = append(out, d.Field+":"+d.Reason)
	}
	return out
}

// FR-48: assinatura criada pelo SchoolCreated.
func TestNewSubscription(t *testing.T) {
	s, err := NewSubscription("b1", SchoolCreatedData{SchoolID: "s1", CreatedByUserID: "u1", TeacherSeats: 10}, t0)
	if err != nil {
		t.Fatal(err)
	}
	want := Subscription{ID: "b1", SchoolID: "s1", PlanCode: api.DefaultPlanCode, Status: api.StatusActive, TeacherSeats: 10,
		CurrentPeriodStart: t0, UpdatedBy: "u1", UpdatedAt: t0}
	if s != want {
		t.Fatalf("= %+v", s)
	}
	if s, _ := NewSubscription("b1", SchoolCreatedData{SchoolID: "s1", PlanCode: " PRO ", TeacherSeats: api.MaxTeacherSeats}, t0); s.PlanCode != "PRO" {
		t.Fatalf("plano = %q", s.PlanCode)
	}
	_, err = NewSubscription("b1", SchoolCreatedData{PlanCode: strings.Repeat("P", 41), TeacherSeats: -1}, t0)
	if got := details(t, err); !reflect.DeepEqual(got, []string{"planCode:too_long", "teacherSeats:out_of_range", "schoolId:required"}) {
		t.Fatalf("= %v", got)
	}
	if _, err := NewSubscription("b1", SchoolCreatedData{SchoolID: "s", TeacherSeats: api.MaxTeacherSeats + 1}, t0); err == nil {
		t.Fatal("5001 vagas aceitas")
	}
}

func base() Subscription {
	return Subscription{ID: "b1", SchoolID: "s1", PlanCode: "PADRAO", Status: api.StatusActive, TeacherSeats: 10,
		CurrentPeriodStart: t0, UpdatedBy: "u1", UpdatedAt: t0}
}

// FR-49, FR-53.
func TestSubscriptionApply(t *testing.T) {
	later := t0.Add(time.Hour)
	s := base()
	if _, err := s.Apply(SubscriptionChange{}, "ops", later); !reflect.DeepEqual(details(t, err), []string{"body:required"}) {
		t.Fatal(err)
	}
	_, err := s.Apply(SubscriptionChange{PlanCode: ptr(" "), Status: ptr("TRIALING"), TeacherSeats: ptr(-1),
		CurrentPeriodEnd: ptr(t0.Add(-time.Hour))}, "ops", later)
	want := []string{"planCode:required", "status:not_allowed", "teacherSeats:out_of_range", "currentPeriodEnd:out_of_range"}
	if got := details(t, err); !reflect.DeepEqual(got, want) {
		t.Fatalf("= %v", got)
	}
	if _, err := s.Apply(SubscriptionChange{CurrentPeriodEnd: ptr(later), ClearPeriodEnd: true}, "ops", later); !reflect.DeepEqual(details(t, err), []string{"currentPeriodEnd:invalid"}) {
		t.Fatal(err)
	}
	if s != base() {
		t.Fatalf("erro alterou a assinatura: %+v", s)
	}

	// FR-53: reduzir vagas é permitido, inclusive a zero.
	end := time.Date(2027, 12, 31, 0, 0, 0, 0, time.FixedZone("-03", -3*3600))
	changed, err := s.Apply(SubscriptionChange{Status: ptr(api.StatusSuspended), TeacherSeats: ptr(0), PlanCode: ptr(" PRO "), CurrentPeriodEnd: &end}, "ops", later)
	if err != nil || !changed {
		t.Fatalf("%v, %v", changed, err)
	}
	if s.Status != api.StatusSuspended || s.TeacherSeats != 0 || s.PlanCode != "PRO" || !s.CurrentPeriodEnd.Equal(end) ||
		s.CurrentPeriodEnd.Location() != time.UTC || s.UpdatedBy != "ops" || !s.UpdatedAt.Equal(later) {
		t.Fatalf("= %+v", s)
	}

	// Mesmos valores: nada muda, nada a publicar.
	again := later.Add(time.Hour)
	changed, err = s.Apply(SubscriptionChange{Status: ptr(api.StatusSuspended), TeacherSeats: ptr(0)}, "outro", again)
	if err != nil || changed || s.UpdatedBy != "ops" || !s.UpdatedAt.Equal(later) {
		t.Fatalf("sem mudança: %v, %v, %+v", changed, err, s)
	}

	// Apagar o fim do período; CANCELED volta a ACTIVE (correção manual).
	changed, err = s.Apply(SubscriptionChange{ClearPeriodEnd: true}, "ops", again)
	if err != nil || !changed || !s.CurrentPeriodEnd.IsZero() {
		t.Fatalf("apagar fim: %v, %v, %+v", changed, err, s)
	}
	for _, st := range []string{api.StatusCanceled, api.StatusActive, api.StatusPastDue} {
		if changed, err := s.Apply(SubscriptionChange{Status: ptr(st)}, "ops", again); err != nil || !changed || s.Status != st {
			t.Fatalf("%s: %v, %v", st, changed, err)
		}
	}
}

// FR-54, FR-50.
func TestBlockedAndAi(t *testing.T) {
	cases := map[string][2]bool{ // blocked, ai
		api.StatusActive:    {false, true},
		api.StatusPastDue:   {false, false},
		api.StatusSuspended: {true, false},
		api.StatusCanceled:  {true, false},
		"":                  {false, false},
	}
	for st, want := range cases {
		if Blocked(st) != want[0] || CanConsumeAi(st) != want[1] {
			t.Errorf("%q: blocked=%v ai=%v", st, Blocked(st), CanConsumeAi(st))
		}
		if st != "" && !ValidStatus(st) {
			t.Errorf("%q inválido", st)
		}
	}
	if ValidStatus("TRIALING") {
		t.Error("TRIALING não existe (D-18)")
	}
}

// FR-55, FR-53.
func TestUsage(t *testing.T) {
	if u := Usage(10, 3); u != (SeatUsage{10, 3, 7}) {
		t.Fatal(u)
	}
	if u := Usage(2, 5); u != (SeatUsage{2, 5, 0}) {
		t.Fatalf("vagas reduzidas abaixo do ocupado: %+v", u)
	}
}

// FR-51..FR-54, AC-52, AC-53.
func TestCheckSeatEntry(t *testing.T) {
	ok, pay := "", "402"
	cases := []struct {
		name   string
		status string
		seats  int
		req    SeatRequest
		want   string
		msg    string
	}{
		{"AC-52 1º professor", api.StatusActive, 2, SeatRequest{Entry: EntryInvite, AsTeacher: true, UsedSeats: 0}, ok, ""},
		{"AC-52 2º professor", api.StatusActive, 2, SeatRequest{Entry: EntryInvite, AsTeacher: true, UsedSeats: 1}, ok, ""},
		{"AC-52 3º professor", api.StatusActive, 2, SeatRequest{Entry: EntryInvite, AsTeacher: true, UsedSeats: 2}, pay, MsgSeatLimit},
		{"reconvite de professor já convidado", api.StatusActive, 2, SeatRequest{Entry: EntryInvite, AsTeacher: true, UsedSeats: 2, OccupiesNow: true}, ok, ""},
		{"AC-52 reativar com vagas cheias", api.StatusActive, 2, SeatRequest{Entry: EntryReactivate, AsTeacher: true, UsedSeats: 2}, pay, MsgSeatLimit},
		{"AC-52 reativar com 3 vagas", api.StatusActive, 3, SeatRequest{Entry: EntryReactivate, AsTeacher: true, UsedSeats: 2}, ok, ""},
		{"FR-53 vagas reduzidas abaixo do ocupado", api.StatusActive, 1, SeatRequest{Entry: EntryInvite, AsTeacher: true, UsedSeats: 3}, pay, MsgSeatLimit},
		{"zero vagas", api.StatusActive, 0, SeatRequest{Entry: EntryInvite, AsTeacher: true}, pay, MsgSeatLimit},
		{"D-19 coordenador não ocupa vaga", api.StatusActive, 0, SeatRequest{Entry: EntryInvite, UsedSeats: 5}, ok, ""},
		{"FR-52 trocar para professor com vagas cheias", api.StatusActive, 2, SeatRequest{Entry: EntryRoleChange, AsTeacher: true, UsedSeats: 2}, pay, MsgSeatLimit},
		{"trocar professor para coordenador", api.StatusActive, 2, SeatRequest{Entry: EntryRoleChange, UsedSeats: 2}, ok, ""},
		{"PAST_DUE ainda convida", api.StatusPastDue, 2, SeatRequest{Entry: EntryInvite, AsTeacher: true}, ok, ""},
		{"AC-53 suspensa: convidar coordenador", api.StatusSuspended, 10, SeatRequest{Entry: EntryInvite}, pay, MsgBlocked},
		{"cancelada: convidar professor com vaga", api.StatusCanceled, 10, SeatRequest{Entry: EntryInvite, AsTeacher: true}, pay, MsgBlocked},
		{"suspensa: reativar coordenador", api.StatusSuspended, 10, SeatRequest{Entry: EntryReactivate}, pay, MsgBlocked},
		{"suspensa: trocar papel com vaga livre", api.StatusSuspended, 10, SeatRequest{Entry: EntryRoleChange, AsTeacher: true}, ok, ""},
	}
	for _, c := range cases {
		err := CheckSeatEntry(c.status, c.seats, c.req)
		switch {
		case c.want == ok && err != nil:
			t.Errorf("%s: %v", c.name, err)
		case c.want == pay:
			e, isErr := errs.As(err)
			if !isErr || e.Kind != errs.PaymentRequired || e.Message != c.msg {
				t.Errorf("%s: %v, quero 402 %q", c.name, err, c.msg)
			}
		}
	}
}

// SPEC-004 FR-62: a assinatura nasce e muda com a cota mensal de IA negociada.
func TestSubscriptionAICredits(t *testing.T) {
	s, err := NewSubscription("b1", SchoolCreatedData{SchoolID: "s1", TeacherSeats: 10, AIMonthlyCredits: 600}, t0)
	if err != nil || s.AIMonthlyCredits != 600 {
		t.Fatalf("= %+v %v", s, err)
	}
	_, err = NewSubscription("b1", SchoolCreatedData{SchoolID: "s1", AIMonthlyCredits: -1}, t0)
	if got := details(t, err); !reflect.DeepEqual(got, []string{"aiMonthlyCredits:out_of_range"}) {
		t.Fatalf("= %v", got)
	}
	later := t0.Add(time.Hour)
	changed, err := s.Apply(SubscriptionChange{AIMonthlyCredits: ptr(720)}, "ops", later)
	if err != nil || !changed || s.AIMonthlyCredits != 720 || !s.UpdatedAt.Equal(later) {
		t.Fatalf("mudar: %v %v %+v", changed, err, s)
	}
	if changed, _ := s.Apply(SubscriptionChange{AIMonthlyCredits: ptr(720)}, "ops", later); changed {
		t.Fatal("mesmo valor contou como mudança")
	}
	if _, err := s.Apply(SubscriptionChange{AIMonthlyCredits: ptr(api.MaxAIMonthlyCredits + 1)}, "ops", later); !reflect.DeepEqual(details(t, err), []string{"aiMonthlyCredits:out_of_range"}) {
		t.Fatal(err)
	}
}
