package literacy

import "time"

// Tarefa de processamento (SPEC-023 Entrega G, PRD §13.4). Fila no próprio
// MongoDB, como a das folhas de resposta (SPEC-021): posse com lease,
// retentativas com espera crescente e "dead" no fim (dead-letter).

// JobKind é o tipo de tarefa.
type JobKind string

const (
	JobTranscribe JobKind = "transcribe"
	JobEvaluate   JobKind = "evaluate"
	// JobRecognize é o reconhecimento de fala de uma parte da leitura (Fase 3).
	JobRecognize JobKind = "recognize"
	// JobDiagnose é o diagnóstico da leitura medida; VersionID é o ID dele.
	JobDiagnose JobKind = "diagnose"
)

// UsesPack diz se a tarefa consome o pacote de correções. A Fluência Leitora não.
func (k JobKind) UsesPack() bool { return k != JobRecognize && k != JobDiagnose }

// JobStatus é o estado da tarefa.
type JobStatus string

const (
	JobQueued JobStatus = "queued"
	// JobWaitingPack: a escola está sem pacote de correções válido.
	JobWaitingPack JobStatus = "waiting_pack"
	JobProcessing  JobStatus = "processing"
	JobDone        JobStatus = "done"
	JobDead        JobStatus = "dead"
)

// Parâmetros da fila.
const (
	JobMaxAttempts = 3
	JobLease       = 5 * time.Minute
	// PackRetry é de quanto em quanto tempo uma tarefa sem pacote tenta de novo.
	PackRetry = 10 * time.Minute
)

// jobBackoff é a espera antes de cada nova tentativa (JB-04).
var jobBackoff = []time.Duration{30 * time.Second, 2 * time.Minute, 10 * time.Minute}

// Job é uma tarefa da fila.
type Job struct {
	ID           string
	TenantID     string
	Kind         JobKind
	SubmissionID string
	VersionID    string
	// IdempotencyKey = kind:version: enfileirar duas vezes não duplica (JB-03).
	IdempotencyKey string
	Status         JobStatus
	Attempts       int
	MaxAttempts    int
	NotBefore      time.Time
	LeaseUntil     *time.Time
	LastError      string
	TraceID        string
	// ChargedTo e ChargeKey guardam o consumo do pacote, para devolver se a tarefa morrer.
	ChargedTo string
	ChargeKey string
	Charged   bool
	// Feature é a funcionalidade cobrada, gravada ao enfileirar: correção ENEM
	// e de produção textual têm pesos diferentes. Vazio em tarefa antiga: vale
	// a da espécie da tarefa.
	Feature string
	// Part é a parte do Letramento cobrada (produção textual ou Redação
	// ENEM, DIDAX-COM-004): só pacote que a cobre paga. Vazio em tarefa
	// antiga: vale a do Feature.
	Part      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// JobKey é a chave de idempotência da tarefa.
func JobKey(kind JobKind, versionOrSubmission string) string {
	return string(kind) + ":" + versionOrSubmission
}

// NewJob monta uma tarefa na fila.
func NewJob(id, tenantID string, kind JobKind, submissionID, versionID, key, trace string, now time.Time) *Job {
	return &Job{ID: id, TenantID: tenantID, Kind: kind, SubmissionID: submissionID, VersionID: versionID, IdempotencyKey: key,
		Status: JobQueued, MaxAttempts: JobMaxAttempts, NotBefore: now, TraceID: trace, CreatedAt: now, UpdatedAt: now}
}

// Done fecha a tarefa com sucesso.
func (j *Job) Done(now time.Time) {
	j.Status, j.LeaseUntil, j.LastError, j.UpdatedAt = JobDone, nil, "", now
}

// Fail registra uma falha: volta para a fila com espera crescente ou morre
// depois da última tentativa. Devolve true se morreu.
func (j *Job) Fail(reason string, now time.Time) (dead bool) {
	j.LastError, j.LeaseUntil, j.UpdatedAt = reason, nil, now
	if j.Attempts >= j.MaxAttempts {
		j.Status = JobDead
		return true
	}
	wait := jobBackoff[len(jobBackoff)-1]
	if j.Attempts-1 < len(jobBackoff) && j.Attempts >= 1 {
		wait = jobBackoff[j.Attempts-1]
	}
	j.Status = JobQueued
	j.NotBefore = now.Add(wait)
	return false
}

// WaitPack deixa a tarefa parada até a escola ter pacote de correções. Não
// conta como tentativa.
func (j *Job) WaitPack(now time.Time) {
	if j.Status == JobProcessing && j.Attempts > 0 {
		j.Attempts--
	}
	j.Status, j.LeaseUntil, j.NotBefore, j.UpdatedAt = JobWaitingPack, nil, now.Add(PackRetry), now
}

// Retry põe uma tarefa morta de volta na fila, a pedido do professor.
func (j *Job) Retry(now time.Time) {
	j.Status, j.Attempts, j.NotBefore, j.LastError, j.UpdatedAt = JobQueued, 0, now, "", now
}
