package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/contract"
)

// ContractStore guarda os contratos das escolas, as mensalidades e o livro
// de pagamentos e ajustes (SPEC-024, SPEC-026). Um contrato tem várias versões com o mesmo ID; só uma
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
	// SetContractStatus grava status, ended_on e end_reason da versão
	// c.Version se a situação dela ainda é from (encerrar ou renovar a
	// vigente, SPEC-026 EN-04, RV-03, e desfazer se o passo seguinte falhar).
	// VersionConflict se não é.
	SetContractStatus(ctx context.Context, c *contract.Contract, from string) error
	// EnsureCharges grava as mensalidades que ainda não existem (idempotente
	// pelo ID) e não mexe nas que já existem.
	EnsureCharges(ctx context.Context, charges []contract.Charge) error
	// UpdateCharges troca valor, vencimento, versão e cancelamento das
	// mensalidades dadas (ED-02, EN-02).
	UpdateCharges(ctx context.Context, charges []contract.Charge) error
	// ListCharges devolve as mensalidades da escola por período; schoolID
	// vazio devolve as de todas as escolas.
	ListCharges(ctx context.Context, schoolID string) ([]contract.Charge, error)
	// AppendEntry grava um lançamento no livro da escola. VersionConflict
	// se o número (escola + Seq) já existe: outra pessoa lançou antes.
	AppendEntry(ctx context.Context, e *contract.Entry) error
	// ListEntries devolve os lançamentos da escola em ordem de número;
	// schoolID vazio devolve os de todas as escolas.
	ListEntries(ctx context.Context, schoolID string) ([]contract.Entry, error)
}
