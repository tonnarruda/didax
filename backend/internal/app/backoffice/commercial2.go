package backoffice

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/commercialplan"
	"github.com/tonnarruda/didax/backend/internal/domain/contract"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/proposal"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Planos comerciais e termos 2.0 do contrato (RF-005, D-11, D-12).
const (
	KindPlans          = "commercial_plans"
	KindContractTerms  = "contract_terms"
	ActionPlanCreate   = "plano.criar"
	ActionPlanUpdate   = "plano.editar"
	ActionPlanPrice    = "plano.preco"
	ActionTermsUpdate  = "contrato.termos"
	maxTermsConditions = 2_000
)

// EnsurePlanSeed cria os planos do COM-001 na primeira subida.
func (s *Service) EnsurePlanSeed(ctx context.Context) error {
	if s.records == nil {
		return nil
	}
	list, err := s.ListPlans(ctx)
	if err != nil || len(list) > 0 {
		return err
	}
	now := s.clock.Now()
	for _, p := range commercialplan.Defaults() {
		p = p.Normalize()
		p.Version = 1
		p.CreatedAt, p.UpdatedAt = now, now
		p.Versions = []commercialplan.Version{{Version: 1, At: now, By: "sistema", Terms: p.Terms}}
		if err := s.records.InsertRecord(ctx, KindPlans, p.ID, p); err != nil {
			return err
		}
	}
	return nil
}

// ListPlans lista os planos, ativos primeiro.
func (s *Service) ListPlans(ctx context.Context) ([]commercialplan.Plan, error) {
	if err := s.needRecords(); err != nil {
		return nil, err
	}
	var list []commercialplan.Plan
	if err := s.records.ListRecords(ctx, KindPlans, &list); err != nil {
		return nil, err
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].Status != list[j].Status {
			return list[i].Status == commercialplan.StatusActive
		}
		return false
	})
	return list, nil
}

// FindPlan lê um plano.
func (s *Service) FindPlan(ctx context.Context, id string) (*commercialplan.Plan, error) {
	if err := s.needRecords(); err != nil {
		return nil, err
	}
	var p commercialplan.Plan
	if err := s.records.GetRecord(ctx, KindPlans, id, &p); err != nil {
		if isNotFound(err) {
			return nil, lessonplan.NotFound("plano não encontrado")
		}
		return nil, err
	}
	return &p, nil
}

// CreatePlan cadastra um plano (versão 1).
func (s *Service) CreatePlan(ctx context.Context, p commercialplan.Plan) (*commercialplan.Plan, error) {
	if err := s.needRecords(); err != nil {
		return nil, err
	}
	p = p.Normalize()
	if err := p.Validate(); err != nil {
		return nil, err
	}
	now := s.clock.Now()
	p.ID = s.ids.NewID("plan")
	p.Version = 1
	p.CreatedAt, p.UpdatedAt = now, now
	p.Versions = []commercialplan.Version{{Version: 1, At: now, By: s.actor(ctx), Terms: p.Terms}}
	if err := s.records.InsertRecord(ctx, KindPlans, p.ID, p); err != nil {
		return nil, err
	}
	return &p, s.record(ctx, ActionPlanCreate, "", p.ID, p.Name)
}

// UpdatePlan edita o plano. Mudança de preço vira versão nova; contratos
// existentes guardam os próprios valores e não mudam (RF-005 regra 8).
func (s *Service) UpdatePlan(ctx context.Context, id string, in commercialplan.Plan) (*commercialplan.Plan, error) {
	cur, err := s.FindPlan(ctx, id)
	if err != nil {
		return nil, err
	}
	in = in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	next := *cur
	next.Name, next.Description, next.Package, next.Addons, next.Features, next.Status = in.Name, in.Description, in.Package, in.Addons, in.Features, in.Status
	next.Modules, next.Kind = in.Modules, in.Kind
	now := s.clock.Now()
	next.UpdatedAt = now
	priceDiff := commercialplan.TermsDiff(cur.Terms, in.Terms)
	if priceDiff != "" {
		next.Terms = in.Terms
		next.Version = cur.Version + 1
		next.Versions = append(append([]commercialplan.Version(nil), cur.Versions...), commercialplan.Version{Version: next.Version, At: now, By: s.actor(ctx), Terms: in.Terms})
	}
	if err := s.records.PutRecord(ctx, KindPlans, id, next); err != nil {
		return nil, err
	}
	if priceDiff != "" {
		if err := s.record(ctx, ActionPlanPrice, "", id, fmt.Sprintf("%s v%d: %s", next.Name, next.Version, priceDiff)); err != nil {
			return &next, err
		}
	}
	var changes []string
	if cur.Name != next.Name {
		changes = append(changes, fmt.Sprintf("nome %q → %q", cur.Name, next.Name))
	}
	if cur.Status != next.Status {
		changes = append(changes, fmt.Sprintf("status %s → %s", cur.Status, next.Status))
	}
	if cur.Normalize().Kind != next.Kind {
		changes = append(changes, fmt.Sprintf("tipo %s → %s", cur.Normalize().Kind, next.Kind))
	}
	if before, after := cur.ModuleList(), next.ModuleList(); !sameModules(before, after) {
		// Contratos fechados guardam os próprios recursos (DIDAX-COM-004 R-03).
		changes = append(changes, fmt.Sprintf("recursos %s → %s", joinModules(before), joinModules(after)))
	}
	if cur.Description != next.Description || strings.Join(cur.Features, "|") != strings.Join(next.Features, "|") || strings.Join(cur.Addons, "|") != strings.Join(next.Addons, "|") {
		changes = append(changes, "descrição ou funcionalidades")
	}
	if len(changes) > 0 {
		return &next, s.record(ctx, ActionPlanUpdate, "", id, strings.Join(changes, "; "))
	}
	return &next, nil
}

// ContractTerms são os termos do 2.0 que o contrato da SPEC-024 não guarda:
// plano, alunos licenciados, desconto e condições (D-11). Um por escola.
type ContractTerms struct {
	SchoolID         string        `json:"school_id"`
	PlanID           string        `json:"plan_id"`
	PlanVersion      int           `json:"plan_version"`
	LicensedStudents int           `json:"licensed_students"`
	DiscountCents    int64         `json:"discount_cents"`
	Conditions       string        `json:"conditions"`
	UpdatedAt        time.Time     `json:"updated_at"`
	UpdatedBy        string        `json:"updated_by"`
	History          []TermsChange `json:"history"`
}

// TermsChange é uma alteração dos termos, para o histórico contratual.
type TermsChange struct {
	At     time.Time `json:"at"`
	By     string    `json:"by"`
	Detail string    `json:"detail"`
}

// TermsInput é a edição dos termos.
type TermsInput struct {
	PlanID           string
	LicensedStudents int
	DiscountCents    int64
	Conditions       string
}

// SchoolTerms lê os termos da escola; vazio se nunca gravados.
func (s *Service) SchoolTerms(ctx context.Context, schoolID string) (ContractTerms, error) {
	t := ContractTerms{SchoolID: schoolID, History: []TermsChange{}}
	if err := s.needRecords(); err != nil {
		return t, err
	}
	if err := s.records.GetRecord(ctx, KindContractTerms, schoolID, &t); err != nil && !isNotFound(err) {
		return t, err
	}
	if t.History == nil {
		t.History = []TermsChange{}
	}
	return t, nil
}

// SetSchoolTerms grava plano, licença, desconto e condições da escola.
func (s *Service) SetSchoolTerms(ctx context.Context, schoolID string, in TermsInput) (ContractTerms, error) {
	if _, err := s.schools.FindSchool(ctx, schoolID); err != nil {
		return ContractTerms{}, err
	}
	cur, err := s.SchoolTerms(ctx, schoolID)
	if err != nil {
		return cur, err
	}
	var fe []lessonplan.FieldError
	if in.LicensedStudents < 0 || in.LicensedStudents > commercialplan.MaxStudents {
		fe = append(fe, lessonplan.FieldError{Field: "licensed_students", Reason: "out_of_range"})
	}
	if in.DiscountCents < 0 || in.DiscountCents > commercialplan.MaxCents {
		fe = append(fe, lessonplan.FieldError{Field: "discount_cents", Reason: "out_of_range"})
	}
	in.Conditions = strings.TrimSpace(in.Conditions)
	if utf8.RuneCountInString(in.Conditions) > maxTermsConditions {
		fe = append(fe, lessonplan.FieldError{Field: "conditions", Reason: "too_long"})
	}
	next := cur
	if in.PlanID != "" {
		p, err := s.FindPlan(ctx, in.PlanID)
		if err != nil {
			return cur, err
		}
		if p.StudentLimit > 0 && in.LicensedStudents > p.StudentLimit {
			fe = append(fe, lessonplan.FieldError{Field: "licensed_students", Reason: "above_plan_limit"})
		}
		if in.PlanID != cur.PlanID {
			next.PlanVersion = p.Version
		}
	} else {
		next.PlanVersion = 0
	}
	if len(fe) > 0 {
		return cur, lessonplan.Invalid("confira os termos do contrato", fe...)
	}
	next.PlanID, next.LicensedStudents, next.DiscountCents, next.Conditions = in.PlanID, in.LicensedStudents, in.DiscountCents, in.Conditions
	var changes []string
	if cur.PlanID != next.PlanID {
		changes = append(changes, fmt.Sprintf("plano %s → %s (v%d)", orDash(cur.PlanID), orDash(next.PlanID), next.PlanVersion))
	}
	if cur.LicensedStudents != next.LicensedStudents {
		changes = append(changes, fmt.Sprintf("alunos licenciados %d → %d", cur.LicensedStudents, next.LicensedStudents))
	}
	if cur.DiscountCents != next.DiscountCents {
		changes = append(changes, fmt.Sprintf("desconto %d → %d centavos", cur.DiscountCents, next.DiscountCents))
	}
	if cur.Conditions != next.Conditions {
		changes = append(changes, "condições comerciais")
	}
	if len(changes) == 0 {
		return cur, nil
	}
	now := s.clock.Now()
	detail := strings.Join(changes, "; ")
	next.UpdatedAt, next.UpdatedBy = now, s.actor(ctx)
	next.History = append([]TermsChange{{At: now, By: next.UpdatedBy, Detail: detail}}, cur.History...)
	if err := s.records.PutRecord(ctx, KindContractTerms, schoolID, next); err != nil {
		return cur, err
	}
	return next, s.record(ctx, ActionTermsUpdate, schoolID, schoolID, detail)
}

// Licensing é o controle de licenciamento da escola (RF-005).
type Licensing struct {
	Licensed   int
	Registered int
	Active     int
	// Percent é cadastrados ÷ licenciados, em %; 0 sem licença.
	Percent int
	Over    bool
}

// schoolLicensing conta alunos cadastrados (ativos no cadastro) e ativos
// (com matrícula ativa). Sem o cadastro de alunos, usa os usuários aluno.
func (s *Service) schoolLicensing(ctx context.Context, schoolID string, licensed, studentUsers int) Licensing {
	l := Licensing{Licensed: licensed, Registered: studentUsers, Active: studentUsers}
	if s.students != nil {
		if list, err := s.students.ListStudents(ctx, schoolID, ports.StudentFilter{Status: student.StatusActive}); err == nil {
			l.Registered = len(list)
			l.Active = len(list)
		}
	}
	if s.enrollments != nil {
		if list, err := s.enrollments.ListActiveEnrollments(ctx, schoolID); err == nil {
			seen := map[string]bool{}
			for _, e := range list {
				seen[e.StudentID] = true
			}
			l.Active = len(seen)
		}
	}
	if licensed > 0 {
		l.Percent = l.Registered * 100 / licensed
		l.Over = l.Registered > licensed
	}
	return l
}

// Status do contrato no 2.0 (D-10).
const (
	ContractDraft     = "draft"
	ContractPending   = "pending"
	ContractActive    = "active"
	ContractExpired   = "expired"
	ContractSuspended = "suspended"
	ContractCanceled  = "canceled"
	ContractNone      = "none"
)

// ContractStatus2 traduz o contrato da SPEC-024 para os status do PRD.
func ContractStatus2(c *contract.Contract, schoolSuspended bool, today string) string {
	switch {
	case c == nil:
		return ContractNone
	case c.Status == contract.StatusEnded:
		return ContractCanceled
	case c.Expired(today):
		return ContractExpired
	case schoolSuspended:
		return ContractSuspended
	default:
		return ContractActive
	}
}

// ContractRow é uma linha da gestão de contratos (RF-005).
type ContractRow struct {
	SchoolID         string
	SchoolName       string
	SchoolStatus     string
	OrganizationID   string
	OrganizationName string
	Status           string
	// Contrato vigente (ou o último), quando há.
	Contract *contract.Contract
	Terms    ContractTerms
	PlanName string
	// ReferenceCents é o valor mensal que o plano daria para a licença.
	ReferenceCents int64
	Licensing      Licensing
	// ProposalID/ProposalNumber: proposta aberta (draft ou pending) da escola.
	ProposalID     string
	ProposalNumber int
}

// ContractsOverview lista os contratos de todas as escolas no formato do 2.0.
func (s *Service) ContractsOverview(ctx context.Context) ([]ContractRow, error) {
	if err := s.contractStore(); err != nil {
		return nil, err
	}
	stats, err := s.ListSchoolStats(ctx)
	if err != nil {
		return nil, err
	}
	orgOf, err := s.SchoolOrganizations(ctx)
	if err != nil {
		return nil, err
	}
	orgNames, err := s.OrganizationNames(ctx)
	if err != nil {
		return nil, err
	}
	plans := map[string]commercialplan.Plan{}
	if s.records != nil {
		list, err := s.ListPlans(ctx)
		if err != nil {
			return nil, err
		}
		for _, p := range list {
			plans[p.ID] = p
		}
	}
	openProposal := map[string]proposal.Proposal{}
	if s.proposals != nil {
		list, err := s.proposals.ListProposals(ctx)
		if err != nil {
			return nil, err
		}
		for _, p := range list {
			if (p.Status == proposal.StatusDraft || p.Status == proposal.StatusSent) && p.Customer.SchoolID != "" {
				if _, ok := openProposal[p.Customer.SchoolID]; !ok {
					openProposal[p.Customer.SchoolID] = p
				}
			}
		}
	}
	today := s.today()
	out := make([]ContractRow, 0, len(stats))
	for _, st := range stats {
		row := ContractRow{
			SchoolID: st.School.ID, SchoolName: st.School.Name, SchoolStatus: string(st.School.Status),
			OrganizationID: orgOf[st.School.ID], OrganizationName: orgNames[orgOf[st.School.ID]],
		}
		versions, err := s.contracts.ContractVersions(ctx, st.School.ID)
		if err != nil {
			return nil, err
		}
		if len(versions) > 0 {
			c := versions[0]
			for _, v := range versions {
				if v.Status == contract.StatusCurrent {
					c = v
					break
				}
			}
			row.Contract = &c
		}
		row.Status = ContractStatus2(row.Contract, st.School.Status == "suspended", today)
		if p, ok := openProposal[st.School.ID]; ok {
			row.ProposalID, row.ProposalNumber = p.ID, p.Number
			if row.Status == ContractNone || row.Status == ContractCanceled || row.Status == ContractExpired {
				row.Status = ContractDraft
				if p.Status == proposal.StatusSent {
					row.Status = ContractPending
				}
			}
		}
		if s.records != nil {
			if row.Terms, err = s.SchoolTerms(ctx, st.School.ID); err != nil {
				return nil, err
			}
		}
		if p, ok := plans[row.Terms.PlanID]; ok {
			row.PlanName = p.Name
			terms := p.Terms
			for _, v := range p.Versions {
				if v.Version == row.Terms.PlanVersion {
					terms = v.Terms
				}
			}
			row.ReferenceCents = terms.MonthlyCents(row.Terms.LicensedStudents) - row.Terms.DiscountCents
			if row.ReferenceCents < 0 {
				row.ReferenceCents = 0
			}
		}
		row.Licensing = s.schoolLicensing(ctx, st.School.ID, row.Terms.LicensedStudents, st.Students)
		out = append(out, row)
	}
	sort.SliceStable(out, func(i, j int) bool { return strings.ToLower(out[i].SchoolName) < strings.ToLower(out[j].SchoolName) })
	return out, nil
}
