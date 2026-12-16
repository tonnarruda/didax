package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/contract"
)

// ContractStore guarda os contratos das escolas e as cobranças de cada
// período (SPEC-024). Um contrato tem várias versões com o mesmo ID; só uma
// é vigente.
type ContractStore interface {
	// CurrentContract devolve a versão vigente da escola; NotFound se a
	// escola não tem contrato.
	CurrentContract(ctx context.Context, schoolID string) (*contract.Contract, error)
	// CurrentContracts devolve a versão vigente de todas as escolas com contrato.
	CurrentContracts(ctx context.Context) ([]contract.Contract, error)
	// ContractVersions devolve todas as versões da escola, da mais nova
	// para a mais antiga.
	ContractVersions(ctx context.Context, schoolID string) ([]contract.Contract, error)
	// InsertContract grava a primeira versão; Conflict se a escola já tem
	// contrato vigente.
	InsertContract(ctx context.Context, c *contract.Contract) error
	// ReplaceContract marca a versão vigente como substituída e grava next
	// como vigente; VersionConflict se a vigente não for next.Version-1.
	ReplaceContract(ctx context.Context, next *contract.Contract) error
	// EnsureCharges grava as cobranças que ainda não existem (idempotente
	// pelo ID) e não mexe nas que já existem (BL-05).
	EnsureCharges(ctx context.Context, charges []contract.Charge) error
	// ListCharges devolve as cobranças da escola por período; schoolID vazio
	// devolve as de todas as escolas.
	ListCharges(ctx context.Context, schoolID string) ([]contract.Charge, error)
	// SetChargePaid marca (paidOn preenchido) ou desmarca (paidOn vazio) o
	// pagamento; NotFound se a cobrança não é da escola.
	SetChargePaid(ctx context.Context, schoolID, chargeID, paidOn, note, by string) (*contract.Charge, error)
}
