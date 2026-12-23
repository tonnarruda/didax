package backoffice

import (
	"context"
	"fmt"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/commercialplan"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/proposal"
)

// Propostas comerciais: condições comerciais do Didax e as propostas que o
// operador monta para uma escola, nova ou já cadastrada (DIDAX-COM-001).

// ProposalInput é o que o operador preenche. Preço por aluno, mínimo e
// condições não vêm daqui: saem do plano do nível e das condições comerciais.
type ProposalInput struct {
	Customer proposal.Customer
	Terms    proposal.Terms
}

// ProposalView é a proposta com a conta feita e a validade conferida.
type ProposalView struct {
	proposal.Proposal
	Totals  proposal.Totals
	Expired bool
}

func (s *Service) proposalStore() error {
	if s.proposals == nil {
		return lessonplan.Internal("propostas indisponíveis", nil)
	}
	return nil
}

func (s *Service) today() string {
	return s.clock.Now().In(statementZone).Format("2006-01-02")
}

func (s *Service) view(p proposal.Proposal) ProposalView {
	return ProposalView{Proposal: p, Totals: p.Terms.Compute(), Expired: p.Expired(s.today())}
}

// PriceTable devolve as condições comerciais em vigor.
func (s *Service) PriceTable(ctx context.Context) (proposal.PriceTable, error) {
	if err := s.proposalStore(); err != nil {
		return proposal.PriceTable{}, err
	}
	return s.proposals.PriceTable(ctx)
}

// SavePriceTable troca as condições comerciais, com a versão lida (409 se
// outra pessoa salvou antes) e auditoria. Propostas enviadas guardam as
// condições da época; rascunhos pegam as novas quando forem salvos de novo.
func (s *Service) SavePriceTable(ctx context.Context, t proposal.PriceTable, base int) (proposal.PriceTable, error) {
	if err := s.proposalStore(); err != nil {
		return proposal.PriceTable{}, err
	}
	if err := t.Validate(); err != nil {
		return proposal.PriceTable{}, err
	}
	before, err := s.PriceTable(ctx)
	if err != nil {
		return proposal.PriceTable{}, err
	}
	t.UpdatedAt = s.clock.Now()
	if err := s.proposals.SavePriceTable(ctx, t, base); err != nil {
		return proposal.PriceTable{}, err
	}
	after, err := s.PriceTable(ctx)
	if err != nil {
		return proposal.PriceTable{}, err
	}
	if diff := priceTableDiff(before, after); diff != "" {
		if err := s.record(ctx, operator.ActionPriceTable, "", "condicoes_comerciais", diff); err != nil {
			return after, err
		}
	}
	return after, nil
}

// priceTableDiff: "implantação R$ 1.500,00 → R$ 1.200,00; piloto 3 → 2 meses".
func priceTableDiff(a, b proposal.PriceTable) string {
	var out []string
	if a.SetupFeeCents != b.SetupFeeCents {
		out = append(out, fmt.Sprintf("implantação %s → %s", brl(a.SetupFeeCents), brl(b.SetupFeeCents)))
	}
	if a.UpfrontDiscountPct != b.UpfrontDiscountPct {
		out = append(out, fmt.Sprintf("desconto à vista %d%% → %d%%", a.UpfrontDiscountPct, b.UpfrontDiscountPct))
	}
	if a.PilotMonths != b.PilotMonths {
		out = append(out, fmt.Sprintf("piloto %d → %d meses", a.PilotMonths, b.PilotMonths))
	}
	if a.PilotDiscountPct != b.PilotDiscountPct {
		out = append(out, fmt.Sprintf("desconto do piloto %d%% → %d%%", a.PilotDiscountPct, b.PilotDiscountPct))
	}
	return strings.Join(out, "; ")
}

// planPrices resolve os planos da proposta (decisão de 2026-12-23): os
// escolhidos pelo ID, ativos, sem repetir e com no máximo um principal; sem
// ID (rascunho antigo), o primeiro ativo e por aluno do nível. Vazio se não
// houver.
func (s *Service) planPrices(ctx context.Context, refs []proposal.PlanRef, pkg string) ([]proposal.PlanPrice, error) {
	planIDs := make([]string, len(refs))
	wanted := map[string]int{}
	for i, r := range refs {
		planIDs[i] = r.ID
		wanted[r.ID] = r.Corrections
	}
	if s.records == nil {
		return nil, nil
	}
	plans, err := s.ListPlans(ctx)
	if err != nil {
		return nil, err
	}
	price := func(p commercialplan.Plan) proposal.PlanPrice {
		out := proposal.PlanPrice{PlanID: p.ID, PlanVersion: p.Version, PlanName: p.Name, Modules: p.ModuleList(),
			Principal: p.Kind != commercialplan.KindAddon, PerStudent: p.Pricing == commercialplan.PerStudent}
		switch p.Pricing {
		case commercialplan.PerStudent:
			out.StudentPriceCents, out.MinimumCents = p.PricePerStudentCents, p.MinimumCents
		case commercialplan.PerCorrection:
			out.PerCorrection, out.CorrectionPriceCents = true, p.PricePerCorrectionCents
			out.Corrections = p.MinCorrections
			out.Scope = commercialplan.CorrectionScope(p.ModuleList())
		default:
			out.FixedCents = p.FixedCents
		}
		return out
	}
	if len(planIDs) == 0 {
		for _, p := range plans {
			if p.Status == commercialplan.StatusActive && p.Package == pkg && p.Pricing == commercialplan.PerStudent {
				return []proposal.PlanPrice{price(p)}, nil
			}
		}
		return nil, nil
	}
	byID := map[string]commercialplan.Plan{}
	for _, p := range plans {
		byID[p.ID] = p
	}
	out := make([]proposal.PlanPrice, 0, len(planIDs))
	seen := map[string]bool{}
	var principal string
	for _, id := range planIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		p, ok := byID[id]
		if !ok || p.Status != commercialplan.StatusActive {
			return nil, lessonplan.Invalid("um dos planos escolhidos não existe ou está inativo",
				lessonplan.FieldError{Field: "terms.plan_ids", Reason: "not_found"})
		}
		pp := price(p)
		if pp.PerCorrection {
			// Sem quantidade, o mínimo do plano; abaixo dele, recusa.
			if n := wanted[id]; n != 0 {
				if n < p.MinCorrections || n > commercialplan.MaxCorrections {
					return nil, lessonplan.Invalid(fmt.Sprintf("%s: o mínimo é %d correções por mês", p.Name, p.MinCorrections),
						lessonplan.FieldError{Field: "terms.plan_corrections." + id, Reason: "below_minimum"})
				}
				pp.Corrections = n
			}
		}
		if pp.Principal {
			if principal != "" {
				return nil, lessonplan.Invalid(fmt.Sprintf("a proposta aceita um plano principal só: %s e %s são principais", principal, p.Name),
					lessonplan.FieldError{Field: "terms.plan_ids", Reason: "two_principals"})
			}
			principal = p.Name
		}
		out = append(out, pp)
	}
	return out, nil
}

// Proposals lista as propostas, da mais recente para a mais antiga.
func (s *Service) Proposals(ctx context.Context) ([]ProposalView, error) {
	if err := s.proposalStore(); err != nil {
		return nil, err
	}
	list, err := s.proposals.ListProposals(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ProposalView, 0, len(list))
	for _, p := range list {
		out = append(out, s.view(p))
	}
	return out, nil
}

// Proposal devolve uma proposta.
func (s *Service) Proposal(ctx context.Context, id string) (*ProposalView, error) {
	if err := s.proposalStore(); err != nil {
		return nil, err
	}
	p, err := s.proposals.GetProposal(ctx, id)
	if err != nil {
		return nil, err
	}
	v := s.view(*p)
	return &v, nil
}

// fill aplica a entrada, os preços da tabela e confere.
func (s *Service) fill(ctx context.Context, p *proposal.Proposal, in ProposalInput) error {
	p.Customer = in.Customer
	t := in.Terms
	p.Terms = proposal.Terms{
		Mode: t.Mode, Package: t.Package, PlanID: t.PlanID, Plans: t.Plans, Students: t.Students, Upfront: t.Upfront, Pilot: t.Pilot, NoSetupFee: t.NoSetupFee,
		FixedCents: t.FixedCents, FixedPeriod: t.FixedPeriod, Months: t.Months, ValidUntil: t.ValidUntil, Notes: t.Notes,
	}
	p.Normalize()
	if p.Customer.SchoolID != "" {
		if _, err := s.schools.FindSchool(ctx, p.Customer.SchoolID); err != nil {
			if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
				return lessonplan.Invalid("a escola escolhida não existe mais",
					lessonplan.FieldError{Field: "customer.school_id", Reason: "not_found"})
			}
			return err
		}
	}
	table, err := s.PriceTable(ctx)
	if err != nil {
		return err
	}
	refs := in.Terms.Plans
	if len(refs) == 0 {
		for _, id := range in.Terms.PlanIDs() {
			refs = append(refs, proposal.PlanRef{ID: id})
		}
	}
	plans, err := s.planPrices(ctx, refs, p.Terms.Package)
	if err != nil {
		return err
	}
	p.ApplyPrices(table, plans)
	return p.Validate()
}

// CreateProposal grava um rascunho novo, numerado.
func (s *Service) CreateProposal(ctx context.Context, in ProposalInput) (*ProposalView, error) {
	if err := s.proposalStore(); err != nil {
		return nil, err
	}
	now := s.clock.Now()
	p := &proposal.Proposal{ID: s.ids.NewID("prp"), Status: proposal.StatusDraft, Version: 1,
		CreatedBy: OperatorFrom(ctx).Name, CreatedAt: now, UpdatedAt: now}
	if p.CreatedBy == "" {
		p.CreatedBy = OperatorFrom(ctx).Email
	}
	if err := s.fill(ctx, p, in); err != nil {
		return nil, err
	}
	n, err := s.proposals.NextProposalNumber(ctx)
	if err != nil {
		return nil, err
	}
	p.Number = n
	if err := s.proposals.InsertProposal(ctx, p); err != nil {
		return nil, err
	}
	if err := s.record(ctx, operator.ActionProposalCreate, p.Customer.SchoolID, p.ID, proposalDetail(p)); err != nil {
		return nil, err
	}
	v := s.view(*p)
	return &v, nil
}

func proposalDetail(p *proposal.Proposal) string {
	return fmt.Sprintf("proposta %s para %s: %s", proposal.NumberLabel(p.Number), p.Customer.Name, brl(p.Terms.Compute().MonthlyCents)+" por mês")
}

// UpdateProposal salva o rascunho, com a versão lida. Proposta enviada não
// muda: o que a escola recebeu fica como foi.
func (s *Service) UpdateProposal(ctx context.Context, id string, base int, in ProposalInput) (*ProposalView, error) {
	if err := s.proposalStore(); err != nil {
		return nil, err
	}
	p, err := s.proposals.GetProposal(ctx, id)
	if err != nil {
		return nil, err
	}
	if !p.Editable() {
		return nil, lessonplan.Conflict("só o rascunho pode ser editado: duplique a proposta para mudar as condições")
	}
	if err := s.fill(ctx, p, in); err != nil {
		return nil, err
	}
	p.UpdatedAt = s.clock.Now()
	if err := s.proposals.UpdateProposal(ctx, p, base); err != nil {
		return nil, err
	}
	if err := s.record(ctx, operator.ActionProposalUpdate, p.Customer.SchoolID, p.ID, proposalDetail(p)); err != nil {
		return nil, err
	}
	v := s.view(*p)
	return &v, nil
}

var proposalStatusLabel = map[string]string{
	proposal.StatusDraft: "rascunho", proposal.StatusSent: "enviada",
	proposal.StatusAccepted: "aceita", proposal.StatusDeclined: "recusada",
}

// SetProposalStatus marca como enviada, aceita ou recusada.
func (s *Service) SetProposalStatus(ctx context.Context, id string, base int, to string) (*ProposalView, error) {
	if err := s.proposalStore(); err != nil {
		return nil, err
	}
	if _, ok := proposalStatusLabel[to]; !ok {
		return nil, lessonplan.Invalid("situação desconhecida", lessonplan.FieldError{Field: "status", Reason: "invalid"})
	}
	p, err := s.proposals.GetProposal(ctx, id)
	if err != nil {
		return nil, err
	}
	from := p.Status
	if err := p.Transition(to, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.proposals.UpdateProposal(ctx, p, base); err != nil {
		return nil, err
	}
	detail := fmt.Sprintf("proposta %s para %s: %s → %s", proposal.NumberLabel(p.Number), p.Customer.Name, proposalStatusLabel[from], proposalStatusLabel[to])
	if err := s.record(ctx, operator.ActionProposalStatus, p.Customer.SchoolID, p.ID, detail); err != nil {
		return nil, err
	}
	v := s.view(*p)
	return &v, nil
}

// DuplicateProposal cria um rascunho com as mesmas condições, a validade
// padrão a partir de hoje e os preços atuais da tabela.
func (s *Service) DuplicateProposal(ctx context.Context, id string) (*ProposalView, error) {
	if err := s.proposalStore(); err != nil {
		return nil, err
	}
	src, err := s.proposals.GetProposal(ctx, id)
	if err != nil {
		return nil, err
	}
	in := ProposalInput{Customer: src.Customer, Terms: src.Terms}
	in.Terms.ValidUntil = s.clock.Now().In(statementZone).AddDate(0, 0, proposal.DefaultValidity).Format("2006-01-02")
	if in.Customer.SchoolID != "" {
		if _, err := s.schools.FindSchool(ctx, in.Customer.SchoolID); lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
			in.Customer.SchoolID = ""
		}
	}
	return s.CreateProposal(ctx, in)
}

// DeleteProposal apaga um rascunho. Enviada fica como registro do que foi
// oferecido.
func (s *Service) DeleteProposal(ctx context.Context, id string) error {
	if err := s.proposalStore(); err != nil {
		return err
	}
	p, err := s.proposals.GetProposal(ctx, id)
	if err != nil {
		return err
	}
	if !p.Editable() {
		return lessonplan.Conflict("só o rascunho pode ser excluído: a proposta enviada fica como registro")
	}
	if err := s.proposals.DeleteProposal(ctx, id); err != nil {
		return err
	}
	return s.record(ctx, operator.ActionProposalDelete, p.Customer.SchoolID, p.ID,
		fmt.Sprintf("proposta %s para %s", proposal.NumberLabel(p.Number), p.Customer.Name))
}

// ProposalPDF gera o PDF que vai para a escola.
func (s *Service) ProposalPDF(ctx context.Context, id string) (*File, error) {
	v, err := s.Proposal(ctx, id)
	if err != nil {
		return nil, err
	}
	body, err := RenderProposalPDF(v.Proposal, s.clock.Now()).Bytes()
	if err != nil {
		return nil, lessonplan.Internal("falha ao gerar o PDF da proposta", err)
	}
	return &File{Filename: "proposta-didax-" + proposal.NumberLabel(v.Number) + "-" + slugPart(v.Customer.Name, "-") + ".pdf", Body: body}, nil
}

// brl: 123456 → "R$ 1.234,56".
func brl(cents int64) string {
	neg := cents < 0
	if neg {
		cents = -cents
	}
	s := "R$ " + strings.ReplaceAll(thousands(int(cents/100)), "−", "") + fmt.Sprintf(",%02d", cents%100)
	if neg {
		return "−" + s
	}
	return s
}
