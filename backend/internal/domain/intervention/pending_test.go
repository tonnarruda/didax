package intervention

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
)

// Concluir não é avaliar (F02-5): o par só volta com correção depois da
// conclusão mais recente.
func TestPendingWaitsForNewEvaluation(t *testing.T) {
	t0 := time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)
	done := func(closed time.Time) *Intervention {
		return &Intervention{Status: StatusDone, ClassID: "5a", StudentIDs: []string{"ana"}, SkillCodes: []string{"EF05MA03"}, ClosedAt: &closed}
	}
	for _, c := range []struct {
		name    string
		graded  time.Time
		list    []*Intervention
		waiting bool
	}{
		{"sem correção depois", t0.Add(-time.Hour), []*Intervention{done(t0)}, true},
		{"correção no mesmo instante não é depois", t0, []*Intervention{done(t0)}, true},
		{"correção depois", t0.Add(time.Hour), []*Intervention{done(t0)}, false},
		{"duas concluídas: vale a mais recente", t0.Add(time.Hour), []*Intervention{done(t0.Add(2 * time.Hour)), done(t0)}, true},
	} {
		got := Pending([]Flag{{StudentID: "ana", ClassID: "5a", SkillCode: "EF05MA03", Status: diagnosis.StatusDifficulty, LastGraded: c.graded}}, c.list)
		if len(got) != 1 || got[0].Waiting != c.waiting || got[0].Returned == c.waiting || got[0].ClosedAt.IsZero() {
			t.Errorf("%s: %+v", c.name, got)
		}
	}
}

func TestPending(t *testing.T) {
	flag := func(st diagnosis.Status) []Flag {
		return []Flag{{StudentID: "ana", ClassID: "5a", SkillCode: "EF05MA03", Status: st, LastGraded: time.Unix(1, 0)}}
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
