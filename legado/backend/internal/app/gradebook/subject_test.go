package gradebook

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
)

func TestSubjectOf(t *testing.T) {
	now := time.Now()
	c, _ := classroom.New("c1", "t", "ana", "7º A", "7º ano", "Ciências", now)
	_ = c.Assign("beto", "Matemática", now)
	_ = c.Assign("beto", "Física", now)
	cases := []struct {
		name, owner, text, want string
		ok                      bool
	}{
		{"autor com uma disciplina, texto qualquer", "ana", "Biologia", "Ciências", true},
		{"autor com duas, texto bate", "beto", "física", "Física", true},
		{"autor com duas, texto não bate", "beto", "Química", "", false},
		{"autor sem vínculo, texto bate", "dir", "matemática", "Matemática", true},
		{"autor sem vínculo, texto não bate", "dir", "Artes", "", false},
	}
	for _, tc := range cases {
		got, ok := SubjectOf(c, &assessment.Assessment{OwnerID: tc.owner, Subject: tc.text})
		if got != tc.want || ok != tc.ok {
			t.Errorf("%s: (%q, %v), quer (%q, %v)", tc.name, got, ok, tc.want, tc.ok)
		}
	}
	single, _ := classroom.New("c2", "t", "ana", "8º A", "8º ano", "", now)
	if got, ok := SubjectOf(single, &assessment.Assessment{OwnerID: "outro", Subject: "Qualquer"}); !ok || got != "" {
		t.Errorf("turma de uma disciplina (anterior à F1-02): (%q, %v)", got, ok)
	}
}
