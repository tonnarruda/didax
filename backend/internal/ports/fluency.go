package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
)

// FluencyTaskFilter filtra listagens de tarefas.
type FluencyTaskFilter struct {
	Status   fluency.Status
	ClassID  string
	Modality fluency.Modality
}

// FluencyAttemptFilter filtra tentativas.
type FluencyAttemptFilter struct {
	TaskID    string
	StudentID string
	Status    fluency.AttemptStatus
}

// FluencyRepository persiste tarefas e tentativas de fluência.
type FluencyRepository interface {
	InsertFluencyTask(context.Context, *fluency.Task) error
	UpdateFluencyTask(context.Context, *fluency.Task) error
	FindFluencyTaskByID(ctx context.Context, tenantID, id string) (*fluency.Task, error)
	ListFluencyTasks(ctx context.Context, tenantID, ownerID string, filter FluencyTaskFilter) ([]*fluency.Task, error)

	InsertFluencyAttempt(context.Context, *fluency.Attempt) error
	UpdateFluencyAttempt(context.Context, *fluency.Attempt) error
	FindFluencyAttemptByID(ctx context.Context, tenantID, id string) (*fluency.Attempt, error)
	ListFluencyAttempts(ctx context.Context, tenantID string, filter FluencyAttemptFilter) ([]*fluency.Attempt, error)
}

// BlobStorage guarda arquivos binários (áudio).
type BlobStorage interface {
	Put(ctx context.Context, key string, data []byte, contentType string) error
	Get(ctx context.Context, key string) ([]byte, string, error)
	// Delete apaga o arquivo. Usado para não deixar áudio ou scan de aluno
	// órfão quando a operação falha depois do Put (M11).
	Delete(ctx context.Context, key string) error
}

// SpeechTranscriber converte áudio em texto.
type SpeechTranscriber interface {
	Transcribe(ctx context.Context, audio []byte, language string) (string, error)
}

// FluencyScoreInput é a entrada da rubrica de fluência.
type FluencyScoreInput struct {
	Modality   fluency.Modality
	Reference  string
	Transcript string
	Grade      string
}

// FluencyAI pontua a leitura do aluno.
type FluencyAI interface {
	ScoreFluency(context.Context, FluencyScoreInput) (fluency.ScoreResult, error)
}
