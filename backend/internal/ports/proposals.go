package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/proposal"
)

// ProposalStore guarda a tabela de preços e as propostas comerciais do
// backoffice. Não pertencem a uma escola: a proposta pode ser para uma escola
// que ainda não está no Didax.
type ProposalStore interface {
	// PriceTable devolve a tabela; a padrão (preços zerados, versão 0) se
	// nunca configurada.
	PriceTable(ctx context.Context) (proposal.PriceTable, error)
	// SavePriceTable grava com t.Version = base+1; VersionConflict se a
	// versão gravada não for base.
	SavePriceTable(ctx context.Context, t proposal.PriceTable, base int) error
	// NextProposalNumber devolve o próximo número sequencial (1, 2, …).
	NextProposalNumber(ctx context.Context) (int, error)
	InsertProposal(ctx context.Context, p *proposal.Proposal) error
	// UpdateProposal grava com p.Version = base+1; VersionConflict se a
	// versão gravada não for base; NotFound se não existir.
	UpdateProposal(ctx context.Context, p *proposal.Proposal, base int) error
	GetProposal(ctx context.Context, id string) (*proposal.Proposal, error)
	// ListProposals devolve todas, da mais recente para a mais antiga.
	ListProposals(ctx context.Context) ([]proposal.Proposal, error)
	// DeleteProposal apaga; NotFound se não existir.
	DeleteProposal(ctx context.Context, id string) error
}
