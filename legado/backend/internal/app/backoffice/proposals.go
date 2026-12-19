package backoffice

import (
	"context"
	"fmt"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/proposal"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// Propostas comerciais: tabela de preços do Didax e as propostas que o
// operador monta para uma escola, nova ou já cadastrada.

// ProposalInput é o que o operador preenche. Os preços por professor não
// vêm daqui: saem da tabela.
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

// PriceTable devolve a tabela de preços em vigor.
func (s *Service) PriceTable(ctx context.Context) (proposal.PriceTable, error) {
	if err := s.proposalStore(); err != nil {
		return proposal.PriceTable{}, err
	}
	t, err := s.proposals.PriceTable(ctx)
	if err != nil {
		return t.Current(), err
	}
	t = t.Current()
	// O câmbio da tabela é o do cadastro de câmbio (§3.6), não um valor fixo.
	if cents, ok, err := s.currentFX(ctx); err != nil {
		return t, err
	} else if ok {
		t.BRLPerUSDCents = cents
	}
	return t, nil
}

// SavePriceTable troca a tabela, com a versão lida (409 se outra pessoa
// salvou antes) e auditoria. Não muda propostas já enviadas: elas guardam o
// preço da época. Rascunhos pegam o preço novo quando forem salvos de novo.
func (s *Service) SavePriceTable(ctx context.Context, t proposal.PriceTable, base int) (proposal.PriceTable, error) {
	if err := s.proposalStore(); err != nil {
		return proposal.PriceTable{}, err
	}
	// O câmbio não se edita aqui: vem do cadastro de câmbio (§3.6).
	if cents, ok, err := s.currentFX(ctx); err != nil {
		return proposal.PriceTable{}, err
	} else if ok {
		t.BRLPerUSDCents = cents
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
		if err := s.record(ctx, operator.ActionPriceTable, "", "tabela_de_precos", diff); err != nil {
			return after, err
		}
	}
	return after, nil
}

// priceTableDiff: "Core R$ 0,00 → R$ 80,00; franquia 100 → 120 créditos".
func priceTableDiff(a, b proposal.PriceTable) string {
	var out []string
	for _, pkg := range school.PackageNames() {
		if a.LevelPrice(pkg) != b.LevelPrice(pkg) {
			out = append(out, fmt.Sprintf("%s %s → %s", proposal.PackageLabel(pkg), brl(a.LevelPrice(pkg)), brl(b.LevelPrice(pkg))))
		}
	}
	if a.Letramento != b.Letramento {
		out = append(out, fmt.Sprintf("Letramento %s → %s", brl(a.Letramento), brl(b.Letramento)))
	}
	if a.CreditsPerTeacher != b.CreditsPerTeacher {
		out = append(out, fmt.Sprintf("franquia %d → %d créditos por professor", a.CreditsPerTeacher, b.CreditsPerTeacher))
	}
	if a.BRLPerUSDCents != b.BRLPerUSDCents {
		out = append(out, fmt.Sprintf("câmbio %s → %s", brl(a.BRLPerUSDCents), brl(b.BRLPerUSDCents)))
	}
	return strings.Join(out, "; ")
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
		Mode: t.Mode, Package: t.Package, Fluency: t.Fluency, LetramentoTeachers: t.LetramentoTeachers, Teachers: t.Teachers,
		DiscountPct: t.DiscountPct, FixedCents: t.FixedCents, FixedPeriod: t.FixedPeriod, CreditsPerTeacher: t.CreditsPerTeacher,
		Months: t.Months, ValidUntil: t.ValidUntil, Notes: t.Notes,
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
	p.ApplyPrices(table)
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
func (s *Service) ProposalPDF(ctx context.Context, id string) (*StatementFile, error) {
	v, err := s.Proposal(ctx, id)
	if err != nil {
		return nil, err
	}
	body, err := RenderProposalPDF(v.Proposal, s.clock.Now()).Bytes()
	if err != nil {
		return nil, lessonplan.Internal("falha ao gerar o PDF da proposta", err)
	}
	return &StatementFile{Filename: "proposta-didax-" + proposal.NumberLabel(v.Number) + "-" + slugPart(v.Customer.Name, "-") + ".pdf", Body: body}, nil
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
