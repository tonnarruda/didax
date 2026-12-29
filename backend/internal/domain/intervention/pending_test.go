package intervention

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
)

func TestPending(t *testing.T) {
	flag := func(st diagnosis.Status) []Flag {
		return []Flag{{StudentID: "ana", ClassID: "5a", SkillCode: "EF05MA03", Status: st}}
	}
	it := func(status Status, class, student string, skills ...string) *Intervention {
		return &Intervention{Status: status, ClassID: class, StudentIDs: []string{"bia", student}, SkillCodes: skills}
	}
	cases := []struct {
		name     string
		status   diagnosis.Status
		list     []*Intervention
		pending  bool
		returned bool
	}{
		{"nenhuma intervenção", diagnosis.StatusDifficulty, nil, true, false},
		{"em andamento cobre", diagnosis.StatusDifficulty, []*Intervention{it(StatusActive, "5a", "ana", "EF05MA07", "EF05MA03")}, false, false},
		{"outra habilidade", diagnosis.StatusDifficulty, []*Intervention{it(StatusActive, "5a", "ana", "EF05MA07")}, true, false},
		{"outra turma", diagnosis.StatusDifficulty, []*Intervention{it(StatusActive, "5b", "ana", "EF05MA03")}, true, false},
		{"outro aluno", diagnosis.StatusDifficulty, []*Intervention{it(StatusActive, "5a", "caio", "EF05MA03")}, true, false},
		{"cancelada não conta nem marca", diagnosis.StatusDifficulty, []*Intervention{it(StatusCanceled, "5a", "ana", "EF05MA03")}, true, false},
		{"concluída volta marcada", diagnosis.StatusDifficulty, []*Intervention{it(StatusDone, "5a", "ana", "EF05MA03")}, true, true},
		{"concluída de outra habilidade não marca", diagnosis.StatusDifficulty, []*Intervention{it(StatusDone, "5a", "ana", "EF05MA07")}, true, false},
		{"concluída e outra em andamento", diagnosis.StatusDifficulty,
			[]*Intervention{it(StatusDone, "5a", "ana", "EF05MA03"), it(StatusActive, "5a", "ana", "EF05MA03")}, false, false},
		{"hipótese sai como hipótese", diagnosis.StatusHypothesis, nil, true, false},
		{"adequado não é sinalização", diagnosis.StatusAdequate, nil, false, false},
		{"evidência insuficiente não é sinalização", diagnosis.StatusInsufficient, nil, false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Pending(flag(c.status), c.list)
			if (len(got) == 1) != c.pending {
				t.Fatalf("pendentes = %+v", got)
			}
			if c.pending && (got[0].Returned != c.returned || got[0].Status != c.status) {
				t.Fatalf("par = %+v", got[0])
			}
		})
	}
}
