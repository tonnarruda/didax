package ports

import (
	"context"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/answersheet"
	"github.com/tonnarruda/didax/backend/internal/domain/scan"
)

// AnswerSheetRepository guarda as folhas de resposta (SPEC-021 SC-02).
type AnswerSheetRepository interface {
	// InsertAnswerSheet devolve Conflict se o aluno já tem folha na avaliação.
	InsertAnswerSheet(context.Context, *answersheet.Sheet) error
	UpdateAnswerSheet(context.Context, *answersheet.Sheet) error
	FindAnswerSheetByID(ctx context.Context, tenantID, id string) (*answersheet.Sheet, error)
	FindAnswerSheetByTokenHash(ctx context.Context, tenantID, hash string) (*answersheet.Sheet, error)
	ListAnswerSheets(ctx context.Context, tenantID, assessmentID string) ([]*answersheet.Sheet, error)
}

// ScanRepository guarda lotes e páginas lidas (SPEC-021 SC-10 a SC-24).
type ScanRepository interface {
	InsertScanBatch(context.Context, *scan.Batch) error
	FindScanBatch(ctx context.Context, tenantID, id string) (*scan.Batch, error)
	// ListScanBatches devolve os lotes da avaliação, o mais recente primeiro.
	ListScanBatches(ctx context.Context, tenantID, assessmentID string) ([]*scan.Batch, error)

	InsertScanPages(context.Context, []*scan.Page) error
	UpdateScanPage(context.Context, *scan.Page) error
	FindScanPage(ctx context.Context, tenantID, id string) (*scan.Page, error)
	// ListScanPages devolve as páginas do lote na ordem de envio.
	ListScanPages(ctx context.Context, tenantID, batchID string) ([]*scan.Page, error)
	// ClaimScanPage pega a próxima página da fila, de qualquer escola: na fila,
	// ou em processamento com o prazo vencido (API reiniciada no meio). Marca
	// processing, soma uma tentativa e segura até now+lease. Sem página: nil, nil.
	ClaimScanPage(ctx context.Context, now time.Time, lease time.Duration) (*scan.Page, error)
}

// SheetKeyStore guarda a chave que assina o QR das folhas (SPEC-021 SC-03),
// uma para o Didax todo. Gerada uma vez e reaproveitada depois: sobrevive a
// deploys e reinícios, ao contrário de uma chave sorteada na subida.
type SheetKeyStore interface {
	// LoadOrCreateSheetKey devolve a chave gravada; se não houver, grava
	// candidate e a devolve. Duas instâncias subindo juntas recebem a mesma.
	LoadOrCreateSheetKey(ctx context.Context, candidate []byte) ([]byte, error)
}
