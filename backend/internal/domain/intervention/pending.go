package intervention

import "github.com/tonnarruda/didax/backend/internal/domain/diagnosis"

// Flag é um aluno sinalizado numa habilidade, dentro de uma turma. É a
// unidade do acompanhamento (F02-1).
type Flag struct {
	StudentID string
	ClassID   string
	SkillCode string
	Status    diagnosis.Status
}

// PendingFlag é o par sem intervenção em andamento.
type PendingFlag struct {
	Flag
	// Returned: já houve intervenção concluída para o par, e a sinalização
	// continua (F02-5).
	Returned bool
}

// Pending devolve, na ordem recebida, os pares sem intervenção em andamento
// (F02-2). Só cobre o par a intervenção da mesma turma, com o mesmo aluno e a
// mesma habilidade. A cancelada não conta como acompanhamento (F02-4).
// Dificuldade e hipótese saem com a situação de origem, para quem chama nunca
// somar uma na outra (F02-3); outra situação não é sinalização e fica fora.
func Pending(flags []Flag, list []*Intervention) []PendingFlag {
	type pair struct{ class, student, skill string }
	active, done := map[pair]bool{}, map[pair]bool{}
	for _, it := range list {
		var into map[pair]bool
		switch it.Status {
		case StatusActive:
			into = active
		case StatusDone:
			into = done
		default:
			continue
		}
		for _, st := range it.StudentIDs {
			for _, sk := range it.SkillCodes {
				into[pair{it.ClassID, st, sk}] = true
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
		out = append(out, PendingFlag{Flag: f, Returned: done[k]})
	}
	return out
}
