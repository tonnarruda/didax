package ports

import (
	"context"
	"errors"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/correctionpack"
)

// ErrCorrectionUseExists: já existe consumo com a mesma chave.
var ErrCorrectionUseExists = errors.New("ports: consumo de correção já registrado")

// CorrectionPackStore guarda os pacotes de correções do Letramento das
// escolas e o consumo de cada correção. Débitos são atômicos por pacote.
type CorrectionPackStore interface {
	InsertCorrectionPack(ctx context.Context, p correctionpack.Pack) error
	// ListCorrectionPacks devolve todos os pacotes da escola, vencidos inclusive.
	ListCorrectionPacks(ctx context.Context, tenantID string) ([]correctionpack.Pack, error)
	// ConsumeCorrectionPack soma 1 a Used se o pacote vale em now e tem saldo.
	ConsumeCorrectionPack(ctx context.Context, tenantID, packID string, now time.Time) (ok bool, err error)
	// ReturnCorrectionPack desconta 1 de Used (devolução).
	ReturnCorrectionPack(ctx context.Context, tenantID, packID string) error
	// InsertCorrectionUse grava o consumo; ErrCorrectionUseExists se a chave já existe.
	InsertCorrectionUse(ctx context.Context, u correctionpack.Use) error
	FindCorrectionUse(ctx context.Context, tenantID, key string) (*correctionpack.Use, error)
	// MarkCorrectionUseRefunded marca a devolução; ok é false se já estava devolvido.
	MarkCorrectionUseRefunded(ctx context.Context, tenantID, key string) (ok bool, err error)
	// CountCorrectionUses conta os consumos não devolvidos em [from, to),
	// por escola. tenantID vazio conta todas.
	CountCorrectionUses(ctx context.Context, tenantID string, from, to time.Time) (map[string]int, error)
	// CutContractPacks faz os pacotes do contrato vencerem em at (contrato
	// encerrado antes do fim): os meses que ainda não começaram não valem.
	CutContractPacks(ctx context.Context, tenantID, contractID string, at time.Time) (int, error)
}
