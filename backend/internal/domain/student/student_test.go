package student

import (
	"testing"
	"time"
)

func TestStudentRecordAndEnrollment(t *testing.T) {
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	st, err := New("a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", Input{
		Name: "Ana Souza", RegistrationCode: "2026-01", Email: "ana.souza@escola.didax",
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if st.Status != StatusActive {
		t.Fatalf("aluno novo = %s", st.Status)
	}
	en := Enrollment{
		ID: "c2eebc99-9c0b-4ef8-bb6d-6bb9bd380a33", TenantID: st.TenantID, StudentID: st.ID,
		ClassID: "d3eebc99-9c0b-4ef8-bb6d-6bb9bd380a44", SchoolYear: 2026, Status: EnrollmentActive, StartedAt: now,
	}
	if err := en.End(ReasonTransferred, now); err != nil {
		t.Fatal(err)
	}
	if en.IsActive() || en.EndReason != ReasonTransferred {
		t.Fatal("transferência encerra a matrícula antiga")
	}
}

func TestInactiveStudentLeavesSchool(t *testing.T) {
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	st, err := New("a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", Input{Name: "Bruno Lima"}, now)
	if err != nil {
		t.Fatal(err)
	}
	st.Status = StatusInactive
	if st.IsActive() {
		t.Fatal("encerramento tira o aluno da escola")
	}
}
