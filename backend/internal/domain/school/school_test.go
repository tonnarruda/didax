package school_test

import (
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

var now = time.Date(2026, 11, 10, 12, 0, 0, 0, time.UTC)

// SPEC-015 SC-01.
func TestNewValidatesIDAndName(t *testing.T) {
	s, err := school.New(" sch_colegio-x ", " Colégio X ", now)
	if err != nil {
		t.Fatal(err)
	}
	if s.ID != "sch_colegio-x" || s.Name != "Colégio X" || s.Status != school.StatusActive {
		t.Fatalf("escola = %+v", s)
	}
	if !s.Active() || !s.CreatedAt.Equal(now) {
		t.Fatalf("estado inicial = %+v", s)
	}

	bad := []struct{ id, name string }{
		{"colegio", "X"},
		{"sch_", "X"},
		{"sch_Colegio", "X"},
		{"sch_a b", "X"},
		{"sch_" + strings.Repeat("a", 45), "X"},
		{"sch_ok", ""},
		{"sch_ok", strings.Repeat("n", 121)},
	}
	for _, b := range bad {
		if _, err := school.New(b.id, b.name, now); err == nil {
			t.Errorf("New(%q, %q) deveria falhar", b.id, b.name)
		}
	}
}

// SPEC-015 SC-02.
func TestSetStatus(t *testing.T) {
	s, _ := school.New("sch_a", "A", now)
	later := now.Add(time.Hour)
	if err := s.SetStatus(school.StatusSuspended, later); err != nil {
		t.Fatal(err)
	}
	if s.Active() || !s.UpdatedAt.Equal(later) {
		t.Fatalf("depois de suspender = %+v", s)
	}
	if err := s.SetStatus("fechada", later); err == nil {
		t.Fatal("status desconhecido deveria falhar")
	}
	if err := s.SetStatus(school.StatusActive, later); err != nil || !s.Active() {
		t.Fatalf("reativar: %v %+v", err, s)
	}
}

// SPEC-018 CR-03, D4: escola nova nasce em sombra com 100 por professor.
func TestCreditsConfig(t *testing.T) {
	s, err := school.New("sch_cred", "Escola", now)
	if err != nil {
		t.Fatal(err)
	}
	if per, mode := s.Credits(); per != 100 || mode != school.CreditsShadow {
		t.Fatalf("padrão = %d %s", per, mode)
	}
	for _, bad := range []school.School{
		{ID: "sch_cred", Name: "E", Status: school.StatusActive, CreditsMode: school.CreditsActive, CreditsPerTeacher: -1},
		{ID: "sch_cred", Name: "E", Status: school.StatusActive, CreditsMode: school.CreditsActive, CreditsPerTeacher: school.MaxCreditsPerTeacher + 1},
		{ID: "sch_cred", Name: "E", Status: school.StatusActive, CreditsMode: "livre", CreditsPerTeacher: 100},
	} {
		if err := bad.Validate(); err == nil {
			t.Errorf("Validate(%+v) deveria falhar", bad)
		}
	}
	legacy := school.School{ID: "sch_cred", Name: "E", Status: school.StatusActive}
	if per, mode := legacy.Credits(); per != 100 || mode != school.CreditsShadow {
		t.Fatalf("registro antigo = %d %s", per, mode)
	}
	zero := school.School{CreditsMode: school.CreditsActive, CreditsPerTeacher: 0}
	if per, _ := zero.Credits(); per != 0 {
		t.Fatalf("0 por professor explícito virou %d", per)
	}
}
