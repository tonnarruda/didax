package intervention

import (
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
)

// Flag é um aluno sinalizado numa habilidade, dentro de uma turma. É a
// unidade do acompanhamento (F02-1).
type Flag struct {
	StudentID string
	ClassID   string
	SkillCode string
	Status    diagnosis.Status
	// LastGraded é a correção mais recente do aluno nessa habilidade.
	LastGraded time.Time
}

// PendingFlag é o par sem intervenção em andamento.
type PendingFlag struct {
	Flag
	// Returned: já houve intervenção concluída para o par, e a sinalização
	// continua (F02-5).
	Returned bool
	// Waiting: a intervenção foi concluída e ainda não houve correção depois
	// (F02-5). A sinalização é a de antes: não dá para dizer que continua.
	Waiting bool
	// ClosedAt é a conclusão mais recente; zero quando não houve.
	ClosedAt time.Time
}

// Pending devolve, na ordem recebida, os pares sem intervenção em andamento
// (F02-2). Só cobre o par a intervenção da mesma turma, com o mesmo aluno e a
// mesma habilidade. A cancelada não conta como acompanhamento (F02-4). Na
// concluída, só a correção depois da conclusão diz se a dificuldade continua.
// Dificuldade e hipótese saem com a situação de origem, para quem chama nunca
// somar uma na outra (F02-3); outra situação não é sinalização e fica fora.
func Pending(flags []Flag, list []*Intervention) []PendingFlag {
	type pair struct{ class, student, skill string }
	active, done := map[pair]bool{}, map[pair]time.Time{}
	for _, it := range list {
		if it.Status != StatusActive && it.Status != StatusDone {
			continue
		}
		closed := it.UpdatedAt
		if it.ClosedAt != nil {
			closed = *it.ClosedAt
		}
		for _, st := range it.StudentIDs {
			for _, sk := range it.SkillCodes {
				k := pair{it.ClassID, st, sk}
				if it.Status == StatusActive {
					active[k] = true
				} else if was, ok := done[k]; !ok || closed.After(was) {
					done[k] = closed
				}
			}
		}
	}
	out := []PendingFlag{}
	for _, f := range flags {
		if f.Status != diagnosis.StatusDifficulty && f.Status != diagnosis.StatusHypothesis {
			continue
		}
		k := pair{f.ClassID, f.StudentID, f.SkillCode}
		if active[k] {
			continue
		}
		closed, had := done[k]
		waiting := had && !f.LastGraded.After(closed)
		out = append(out, PendingFlag{Flag: f, Returned: had && !waiting, Waiting: waiting, ClosedAt: closed})
	}
	return out
}
