package ports

import (
	"context"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
)

// FluencyRepository guarda textos, sessões e auditoria do módulo.
type FluencyRepository interface {
	InsertText(context.Context, *fluency.Text) error
	UpdateText(context.Context, *fluency.Text) error
	FindText(ctx context.Context, tenantID, id string) (*fluency.Text, error)
	ListTexts(ctx context.Context, tenantID string, grade int) ([]*fluency.Text, error)
	InsertTextVersion(context.Context, *fluency.TextVersion) error
	FindTextVersion(ctx context.Context, tenantID, versionID string) (*fluency.TextVersion, error)

	InsertFluencySession(context.Context, *fluency.Session) error
	UpdateFluencySession(context.Context, *fluency.Session) error
	FindFluencySession(ctx context.Context, tenantID, id string) (*fluency.Session, error)
	FindFluencySessionByIdempotency(ctx context.Context, tenantID, key string) (*fluency.Session, error)
	ListFluencySessions(ctx context.Context, tenantID string, f FluencySessionFilter) ([]*fluency.Session, error)
	ListFluencySessionsDuePurge(ctx context.Context, now time.Time) ([]*fluency.Session, error)
	ListFluencySessionsByState(ctx context.Context, state fluency.SessionState) ([]*fluency.Session, error)

	InsertFluencyAudit(context.Context, fluency.AuditLog) error
	ListFluencyAudit(ctx context.Context, tenantID, sessionID string) ([]fluency.AuditLog, error)

	InsertFluencyThreshold(context.Context, *fluency.ThresholdVersion) error
	FindLatestFluencyThreshold(ctx context.Context, tenantID string) (*fluency.ThresholdVersion, error)
}

// FluencySessionFilter recorta a fila de revisão e o painel.
type FluencySessionFilter struct {
	ClassID    string
	StudentRef string
	State      fluency.SessionState
	WindowID   string
}

// FluencyAnalyzer processa o áudio e devolve o rascunho da IA.
type FluencyAnalyzer interface {
	Analyze(ctx context.Context, audio []byte, text string, grade int, kind ...fluency.MaterialKind) (fluency.Analysis, fluency.AudioQuality, error)
}

// FluencyMaterialInput pede um texto ou uma lista de palavras para o ano.
type FluencyMaterialInput struct {
	Grade int
	Kind  fluency.MaterialKind
}

// GeneratedFluencyMaterial é o rascunho da IA. Não entra no banco oficial:
// o professor revisa antes de pedir a leitura, e a curadoria publica.
type GeneratedFluencyMaterial struct {
	Title     string
	Body      string
	Words     []string
	BNCCCodes []string
}

// FluencyMaterialAI gera texto ou lista de palavras para a Fluência Leitora.
type FluencyMaterialAI interface {
	GenerateFluencyMaterial(ctx context.Context, in FluencyMaterialInput) (GeneratedFluencyMaterial, error)
}
