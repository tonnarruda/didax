package intervention

// ActivityEvidence é uma atividade da intervenção e as notas que ela tem. A
// apagada não entra: quem chama a deixa de fora.
type ActivityEvidence struct {
	ID    string
	Draft bool
	// Before e After dizem se há nota de aluno da intervenção corrigida antes
	// e depois da abertura.
	Before, After bool
}

// Stage é o ponto do ciclo de uma intervenção em andamento.
type Stage string

const (
	// StageActivity: nenhuma atividade que possa medir o depois.
	StageActivity Stage = "activity"
	// StagePublish: só rascunhos; nenhum aluno recebeu.
	StagePublish Stage = "publish"
	// StageWaiting: atividade publicada, ainda sem nota depois da abertura.
	StageWaiting Stage = "waiting"
	// StageResult: já há nota depois da abertura.
	StageResult Stage = "result"
)

// StageOf é a mesma regra da tela da intervenção (nextStep, em
// frontend/src/lib/interventions.js). Atividade só com nota de antes da
// abertura não mede o depois: esperar por ela seria esperar o que não vem.
// draft é o primeiro rascunho, em StagePublish.
func StageOf(acts []ActivityEvidence) (stage Stage, draft string) {
	live := false
	published := false
	for _, a := range acts {
		if a.After {
			return StageResult, ""
		}
		if a.Before {
			continue
		}
		live = true
		if !a.Draft {
			published = true
		} else if draft == "" {
			draft = a.ID
		}
	}
	switch {
	case !live:
		return StageActivity, ""
	case published:
		return StageWaiting, ""
	}
	return StagePublish, draft
}
