package opengrade

import "time"

// JobStatus é o estado da correção em segundo plano (RN-P3-29).
type JobStatus string

const (
	// JobRunning: enviada à fila de lote da Anthropic, esperando o resultado.
	JobRunning JobStatus = "running"
	// JobDone: resultado aplicado (pode ter partes com falha, devolvidas).
	JobDone JobStatus = "done"
	// JobFailed: a fila não aceitou o envio ou não devolveu nada; o débito
	// inteiro volta.
	JobFailed JobStatus = "failed"
)

// JobPart é uma chamada da fila: uma parte de uma questão. Numbers liga o
// número da resposta no prompt ao grupo (GroupKey), sem guardar o texto.
type JobPart struct {
	CustomID  string
	ItemIndex int
	Numbers   map[int]string
	Units     int
	// Failed marca a parte que não voltou (erro, expirada ou inválida).
	Failed bool
}

// Job é uma correção da turma enviada para a fila de lote (fase 2).
type Job struct {
	ID           string
	TenantID     string
	OwnerID      string
	AssessmentID string
	ClassID      string
	Status       JobStatus
	BatchID      string
	Parts        []JobPart
	// ChargeKey e ChargedCredits ligam o job ao débito, para devolver o que
	// a fila não completar (RN-P3-30). UnitWeight é o peso por bloco cobrado.
	ChargeKey      string
	ChargedCredits int
	UnitWeight     int
	RefundedUnits  int
	Error          string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	FinishedAt     time.Time
}

// FailedUnits soma os blocos das partes com falha.
func (j *Job) FailedUnits() int {
	total := 0
	for _, p := range j.Parts {
		if p.Failed {
			total += p.Units
		}
	}
	return total
}

// TotalUnits soma os blocos de todas as partes.
func (j *Job) TotalUnits() int {
	total := 0
	for _, p := range j.Parts {
		total += p.Units
	}
	return total
}
