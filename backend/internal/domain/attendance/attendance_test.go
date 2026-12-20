package attendance

import (
	"testing"
	"time"
)

func TestAttendanceRequiresDateAndUniqueStudents(t *testing.T) {
	now := time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)
	if _, err := New("a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "t", "c", "Matemática", "p", "02/03/2026", nil, now); err == nil {
		t.Fatal("data inválida deveria falhar")
	}
	_, err := New("a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "t", "c", "Matemática", "p", "2026-03-02", []Mark{
		{StudentID: "s1", Present: true},
		{StudentID: "s1", Present: false},
	}, now)
	if err == nil {
		t.Fatal("aluno repetido na chamada deveria falhar")
	}
}
