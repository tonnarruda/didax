package memrepo

import (
	"context"
	"maps"
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/proposal"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

var _ ports.ProposalStore = (*Repo)(nil)

func cloneTable(t proposal.PriceTable) proposal.PriceTable {
	t.Levels = maps.Clone(t.Levels)
	if t.Levels == nil {
		t.Levels = map[string]int64{}
	}
	return t
}

// PriceTable devolve a tabela de preços; a padrão se nunca configurada.
func (r *Repo) PriceTable(_ context.Context) (proposal.PriceTable, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.priceTable == nil {
		return proposal.DefaultTable(), nil
	}
	return cloneTable(*r.priceTable), nil
}

// SavePriceTable grava a tabela se a versão gravada for base.
func (r *Repo) SavePriceTable(_ context.Context, t proposal.PriceTable, base int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	current := 0
	if r.priceTable != nil {
		current = r.priceTable.Version
	}
	if current != base {
		return proposal.VersionConflict("a tabela de preços")
	}
	t = cloneTable(t)
	t.Version = base + 1
	r.priceTable = &t
	return nil
}

// NextProposalNumber devolve o próximo número.
func (r *Repo) NextProposalNumber(_ context.Context) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.proposalSeq++
	return r.proposalSeq, nil
}

// InsertProposal grava uma proposta nova.
func (r *Repo) InsertProposal(_ context.Context, p *proposal.Proposal) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.proposals == nil {
		r.proposals = map[string]proposal.Proposal{}
	}
	if _, ok := r.proposals[p.ID]; ok {
		return lessonplan.Conflict("proposta já existe")
	}
	r.proposals[p.ID] = *p
	return nil
}

// UpdateProposal grava se a versão gravada for base.
func (r *Repo) UpdateProposal(_ context.Context, p *proposal.Proposal, base int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cur, ok := r.proposals[p.ID]
	if !ok {
		return lessonplan.NotFound("proposta não encontrada")
	}
	if cur.Version != base {
		return proposal.VersionConflict("a proposta")
	}
	p.Version = base + 1
	r.proposals[p.ID] = *p
	return nil
}

// GetProposal devolve uma proposta.
func (r *Repo) GetProposal(_ context.Context, id string) (*proposal.Proposal, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.proposals[id]
	if !ok {
		return nil, lessonplan.NotFound("proposta não encontrada")
	}
	return &p, nil
}

// ListProposals devolve da mais recente para a mais antiga.
func (r *Repo) ListProposals(_ context.Context) ([]proposal.Proposal, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]proposal.Proposal, 0, len(r.proposals))
	for _, p := range r.proposals {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Number > out[j].Number })
	return out, nil
}

// DeleteProposal apaga uma proposta.
func (r *Repo) DeleteProposal(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.proposals[id]; !ok {
		return lessonplan.NotFound("proposta não encontrada")
	}
	delete(r.proposals, id)
	return nil
}
