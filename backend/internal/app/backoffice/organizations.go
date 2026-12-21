package backoffice

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/organization"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Coleções do backoffice 2.0 (D-23).
const (
	KindOrganizations = "organizations"
	KindOrgLinks      = "organization_links"
)

// Ações auditadas das organizações (RF-002, RF-011).
const (
	ActionOrgCreate   = "organizacao.criar"
	ActionOrgUpdate   = "organizacao.editar"
	ActionOrgStatus   = "organizacao.status"
	ActionOrgDelete   = "organizacao.excluir"
	ActionOrgLink     = "organizacao.vincular_escola"
	ActionOrgTransfer = "escola.transferir"
)

func (s *Service) needRecords() error {
	if s.records == nil {
		return lessonplan.NotFound("cadastros do backoffice indisponíveis")
	}
	return nil
}

func isNotFound(err error) bool {
	var e *lessonplan.Error
	return errors.As(err, &e) && e.Code == lessonplan.CodeNotFound
}

// OrganizationSummary é a organização com o resumo das escolas (RF-002).
type OrganizationSummary struct {
	organization.Organization
	Schools []OrgSchool
	// Totais das escolas vinculadas.
	SchoolsActive    int
	SchoolsSuspended int
	Teachers         int
	Students         int
	MonthlyCents     int64
	OverdueCents     int64
	// ContractEndsOn é o fim de contrato mais próximo entre as escolas.
	ContractEndsOn string
	Expiring       bool
	Finance        string
}

// OrgSchool é uma escola vinculada, no resumo da organização.
type OrgSchool struct {
	ID       string
	Name     string
	Status   school.Status
	Students int
	Teachers int
	LinkedAt string
}

func (s *Service) loadOrganizations(ctx context.Context) ([]organization.Organization, error) {
	if err := s.needRecords(); err != nil {
		return nil, err
	}
	var list []organization.Organization
	if err := s.records.ListRecords(ctx, KindOrganizations, &list); err != nil {
		return nil, err
	}
	return list, nil
}

func (s *Service) loadLinks(ctx context.Context) ([]organization.Link, error) {
	if err := s.needRecords(); err != nil {
		return nil, err
	}
	var list []organization.Link
	if err := s.records.ListRecords(ctx, KindOrgLinks, &list); err != nil {
		return nil, err
	}
	return list, nil
}

// SchoolOrganizations devolve o vínculo vigente de cada escola: escola → organização.
func (s *Service) SchoolOrganizations(ctx context.Context) (map[string]string, error) {
	if s.records == nil {
		return map[string]string{}, nil
	}
	links, err := s.loadLinks(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, l := range links {
		if l.Current() {
			out[l.SchoolID] = l.OrganizationID
		}
	}
	return out, nil
}

// OrganizationNames devolve id → nome, para as telas que mostram a organização.
func (s *Service) OrganizationNames(ctx context.Context) (map[string]string, error) {
	out := map[string]string{}
	if s.records == nil {
		return out, nil
	}
	list, err := s.loadOrganizations(ctx)
	if err != nil {
		return nil, err
	}
	for _, o := range list {
		out[o.ID] = o.Name
	}
	return out, nil
}

// FindOrganization lê uma organização.
func (s *Service) FindOrganization(ctx context.Context, id string) (*organization.Organization, error) {
	if err := s.needRecords(); err != nil {
		return nil, err
	}
	var o organization.Organization
	if err := s.records.GetRecord(ctx, KindOrganizations, id, &o); err != nil {
		if isNotFound(err) {
			return nil, lessonplan.NotFound("organização não encontrada")
		}
		return nil, err
	}
	return &o, nil
}

// EnsureOrganizations dá uma organização a cada escola sem vínculo (D-07).
// Roda na subida; é idempotente.
func (s *Service) EnsureOrganizations(ctx context.Context) (int, error) {
	if s.records == nil {
		return 0, nil
	}
	s.orgMu.Lock()
	defer s.orgMu.Unlock()
	schools, err := s.schools.ListSchools(ctx)
	if err != nil {
		return 0, err
	}
	links, err := s.loadLinks(ctx)
	if err != nil {
		return 0, err
	}
	linked := map[string]bool{}
	for _, l := range links {
		if l.Current() {
			linked[l.SchoolID] = true
		}
	}
	created := 0
	now := s.clock.Now()
	for _, sc := range schools {
		if linked[sc.ID] {
			continue
		}
		st := organization.StatusActive
		if sc.Status == school.StatusSuspended {
			st = organization.StatusSuspended
		}
		a := sc.Address
		o := organization.Organization{
			ID: s.ids.NewID("org"),
			Profile: organization.Profile{
				Name: sc.Name, LegalName: sc.LegalName, CNPJ: sc.CNPJ,
				Email: sc.Contact.Email, Phone: sc.Contact.Phone, Address: a,
				AdminContact: organization.Contact{Name: sc.Contact.Name, Email: sc.Contact.Email, Phone: sc.Contact.Phone},
			}.Normalize(),
			Status: st, CreatedAt: sc.CreatedAt, UpdatedAt: now, Backfilled: true,
		}
		if o.CreatedAt.IsZero() {
			o.CreatedAt = now
		}
		if o.Profile.Validate() != nil {
			// Cadastro antigo com dado fora do padrão: guarda só o nome.
			o.Profile = organization.Profile{Name: sc.Name}
		}
		if err := s.records.InsertRecord(ctx, KindOrganizations, o.ID, o); err != nil {
			return created, err
		}
		l := organization.Link{ID: s.ids.NewID("lnk"), SchoolID: sc.ID, OrganizationID: o.ID, StartedAt: now, By: "sistema", Reason: "organização criada para escola existente"}
		if err := s.records.InsertRecord(ctx, KindOrgLinks, l.ID, l); err != nil {
			return created, err
		}
		created++
	}
	return created, nil
}

// ListOrganizations lista as organizações com o resumo das escolas.
func (s *Service) ListOrganizations(ctx context.Context) ([]OrganizationSummary, error) {
	orgs, err := s.loadOrganizations(ctx)
	if err != nil {
		return nil, err
	}
	links, err := s.loadLinks(ctx)
	if err != nil {
		return nil, err
	}
	stats, err := s.ListSchoolStats(ctx)
	if err != nil {
		return nil, err
	}
	byID := map[string]SchoolStats{}
	for _, st := range stats {
		byID[st.School.ID] = st
	}
	bySchoolOrg := map[string][]organization.Link{}
	for _, l := range links {
		if l.Current() {
			bySchoolOrg[l.OrganizationID] = append(bySchoolOrg[l.OrganizationID], l)
		}
	}
	today := s.today()
	out := make([]OrganizationSummary, 0, len(orgs))
	for _, o := range orgs {
		sum := OrganizationSummary{Organization: o, Schools: []OrgSchool{}, Finance: "sem_contrato"}
		for _, l := range bySchoolOrg[o.ID] {
			st, ok := byID[l.SchoolID]
			if !ok {
				continue
			}
			sum.Schools = append(sum.Schools, OrgSchool{
				ID: st.School.ID, Name: st.School.Name, Status: st.School.Status,
				Students: st.Students, Teachers: st.Teachers.Active, LinkedAt: l.StartedAt.In(statementZone).Format("2006-01-02"),
			})
			if st.School.Status == school.StatusSuspended {
				sum.SchoolsSuspended++
			} else {
				sum.SchoolsActive++
			}
			sum.Teachers += st.Teachers.Active
			sum.Students += st.Students
			if b := st.Billing; b != nil {
				if !b.Expired {
					sum.MonthlyCents += b.MonthlyCents
				}
				sum.OverdueCents += b.OverdueCents
				if b.EndsOn != "" && b.EndsOn >= today && (sum.ContractEndsOn == "" || b.EndsOn < sum.ContractEndsOn) {
					sum.ContractEndsOn = b.EndsOn
				}
				sum.Expiring = sum.Expiring || b.Expiring
				switch {
				case b.Finance == "em_atraso":
					sum.Finance = "em_atraso"
				case sum.Finance == "sem_contrato":
					sum.Finance = b.Finance
				}
			}
		}
		sort.Slice(sum.Schools, func(i, j int) bool { return sum.Schools[i].Name < sum.Schools[j].Name })
		out = append(out, sum)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out, nil
}

// GetOrganization devolve o resumo de uma organização.
func (s *Service) GetOrganization(ctx context.Context, id string) (*OrganizationSummary, error) {
	list, err := s.ListOrganizations(ctx)
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].ID == id {
			return &list[i], nil
		}
	}
	return nil, lessonplan.NotFound("organização não encontrada")
}

// CreateOrganization cadastra uma organização (RF-002). Status vazio = prospect.
func (s *Service) CreateOrganization(ctx context.Context, p organization.Profile, status organization.Status) (*organization.Organization, error) {
	if err := s.needRecords(); err != nil {
		return nil, err
	}
	if status == "" {
		status = organization.StatusProspect
	}
	if !status.Valid() || status == organization.StatusSuspended || status == organization.StatusCanceled {
		return nil, lessonplan.Invalid("status inicial inválido", lessonplan.FieldError{Field: "status", Reason: "invalid"})
	}
	p = p.Normalize()
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if err := s.ensureUniqueCNPJ(ctx, "", p.CNPJ); err != nil {
		return nil, err
	}
	now := s.clock.Now()
	o := organization.Organization{ID: s.ids.NewID("org"), Profile: p, Status: status, CreatedAt: now, UpdatedAt: now}
	if err := s.records.InsertRecord(ctx, KindOrganizations, o.ID, o); err != nil {
		return nil, err
	}
	return &o, s.record(ctx, ActionOrgCreate, "", o.ID, fmt.Sprintf("%s (status %s)", o.Name, o.Status))
}

func (s *Service) ensureUniqueCNPJ(ctx context.Context, selfID, cnpj string) error {
	if cnpj == "" {
		return nil
	}
	list, err := s.loadOrganizations(ctx)
	if err != nil {
		return err
	}
	for _, o := range list {
		if o.ID != selfID && o.CNPJ == cnpj && o.Status != organization.StatusCanceled {
			return lessonplan.Conflict("já existe uma organização com este CNPJ: " + o.Name)
		}
	}
	return nil
}

// UpdateOrganization edita o cadastro; a auditoria guarda antes → depois.
func (s *Service) UpdateOrganization(ctx context.Context, id string, p organization.Profile) (*organization.Organization, error) {
	o, err := s.FindOrganization(ctx, id)
	if err != nil {
		return nil, err
	}
	p = p.Normalize()
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if err := s.ensureUniqueCNPJ(ctx, id, p.CNPJ); err != nil {
		return nil, err
	}
	before := o.Profile
	o.Profile = p
	o.UpdatedAt = s.clock.Now()
	if err := s.records.PutRecord(ctx, KindOrganizations, o.ID, o); err != nil {
		return nil, err
	}
	return o, s.record(ctx, ActionOrgUpdate, "", o.ID, organization.Diff(before, p))
}

// SetOrganizationStatus troca o status (RF-002). Suspender e cancelar
// suspendem as escolas ativas da organização; reativar devolve só as que a
// suspensão da organização suspendeu (D-09). Nada é apagado.
func (s *Service) SetOrganizationStatus(ctx context.Context, id string, to organization.Status, reason string) (*organization.Organization, []string, error) {
	o, err := s.FindOrganization(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	if !to.Valid() {
		return nil, nil, lessonplan.Invalid("status inválido", lessonplan.FieldError{Field: "status", Reason: "invalid"})
	}
	if !organization.CanMove(o.Status, to) {
		return nil, nil, lessonplan.Conflict(fmt.Sprintf("não é possível passar de %s para %s", o.Status, to))
	}
	reason = strings.TrimSpace(reason)
	if (to == organization.StatusSuspended || to == organization.StatusCanceled) && reason == "" {
		return nil, nil, lessonplan.Invalid("informe o motivo", lessonplan.FieldError{Field: "reason", Reason: "required"})
	}
	links, err := s.loadLinks(ctx)
	if err != nil {
		return nil, nil, err
	}
	var touched []string
	switch to {
	case organization.StatusSuspended, organization.StatusCanceled:
		for _, l := range links {
			if !l.Current() || l.OrganizationID != id {
				continue
			}
			sc, err := s.schools.FindSchool(ctx, l.SchoolID)
			if err != nil {
				return nil, touched, err
			}
			if sc.Status == school.StatusSuspended {
				continue
			}
			if _, err := s.SetSchoolStatus(ctx, sc.ID, school.StatusSuspended); err != nil {
				return nil, touched, err
			}
			touched = append(touched, sc.ID)
		}
		o.SuspendedSchools = append(o.SuspendedSchools, touched...)
	case organization.StatusActive:
		if o.Status == organization.StatusSuspended {
			current := map[string]bool{}
			for _, l := range links {
				if l.Current() && l.OrganizationID == id {
					current[l.SchoolID] = true
				}
			}
			for _, sid := range o.SuspendedSchools {
				if !current[sid] {
					continue
				}
				if _, err := s.SetSchoolStatus(ctx, sid, school.StatusActive); err != nil {
					return nil, touched, err
				}
				touched = append(touched, sid)
			}
			o.SuspendedSchools = nil
		}
	}
	from := o.Status
	o.Status = to
	o.UpdatedAt = s.clock.Now()
	if err := s.records.PutRecord(ctx, KindOrganizations, o.ID, o); err != nil {
		return nil, touched, err
	}
	detail := fmt.Sprintf("status: %s → %s", from, to)
	if reason != "" {
		detail += "; motivo: " + reason
	}
	if len(touched) > 0 {
		detail += fmt.Sprintf("; %d escola(s) afetada(s)", len(touched))
	}
	return o, touched, s.record(ctx, ActionOrgStatus, "", o.ID, detail)
}

// DeleteOrganization apaga só organização sem histórico: nunca teve escola
// (RF-002 regra 6). As demais são canceladas, não apagadas.
func (s *Service) DeleteOrganization(ctx context.Context, id string) error {
	o, err := s.FindOrganization(ctx, id)
	if err != nil {
		return err
	}
	links, err := s.loadLinks(ctx)
	if err != nil {
		return err
	}
	for _, l := range links {
		if l.OrganizationID == id {
			return lessonplan.Conflict("a organização tem histórico de escolas; cancele em vez de excluir")
		}
	}
	if err := s.records.DeleteRecord(ctx, KindOrganizations, id); err != nil {
		return err
	}
	return s.record(ctx, ActionOrgDelete, "", id, o.Name)
}

// LinkSchool vincula a escola, ainda sem organização, a uma organização.
func (s *Service) LinkSchool(ctx context.Context, schoolID, orgID string) error {
	if _, err := s.FindOrganization(ctx, orgID); err != nil {
		return err
	}
	if _, err := s.schools.FindSchool(ctx, schoolID); err != nil {
		return err
	}
	s.orgMu.Lock()
	defer s.orgMu.Unlock()
	links, err := s.loadLinks(ctx)
	if err != nil {
		return err
	}
	for _, l := range links {
		if l.Current() && l.SchoolID == schoolID {
			return lessonplan.Conflict("a escola já pertence a uma organização; use a transferência")
		}
	}
	l := organization.Link{ID: s.ids.NewID("lnk"), SchoolID: schoolID, OrganizationID: orgID, StartedAt: s.clock.Now(), By: s.actor(ctx)}
	if err := s.records.InsertRecord(ctx, KindOrgLinks, l.ID, l); err != nil {
		return err
	}
	return s.record(ctx, ActionOrgLink, schoolID, orgID, "escola "+schoolID)
}

// TransferSchool move a escola para outra organização, preservando o
// histórico (RF-003, D-08).
func (s *Service) TransferSchool(ctx context.Context, schoolID, toOrgID, reason string) error {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return lessonplan.Invalid("informe o motivo da transferência", lessonplan.FieldError{Field: "reason", Reason: "required"})
	}
	to, err := s.FindOrganization(ctx, toOrgID)
	if err != nil {
		return err
	}
	if to.Status == organization.StatusCanceled {
		return lessonplan.Conflict("a organização de destino está cancelada")
	}
	s.orgMu.Lock()
	defer s.orgMu.Unlock()
	links, err := s.loadLinks(ctx)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	from := ""
	for _, l := range links {
		if !l.Current() || l.SchoolID != schoolID {
			continue
		}
		if l.OrganizationID == toOrgID {
			return lessonplan.Conflict("a escola já pertence a esta organização")
		}
		from = l.OrganizationID
		end := now
		l.EndedAt = &end
		if err := s.records.PutRecord(ctx, KindOrgLinks, l.ID, l); err != nil {
			return err
		}
	}
	if from == "" {
		if _, err := s.schools.FindSchool(ctx, schoolID); err != nil {
			return err
		}
	}
	l := organization.Link{ID: s.ids.NewID("lnk"), SchoolID: schoolID, OrganizationID: toOrgID, StartedAt: now, By: s.actor(ctx), Reason: reason}
	if err := s.records.InsertRecord(ctx, KindOrgLinks, l.ID, l); err != nil {
		return err
	}
	return s.record(ctx, ActionOrgTransfer, schoolID, toOrgID, fmt.Sprintf("organização %s → %s; motivo: %s", orDash(from), toOrgID, reason))
}

// SchoolLinkHistory devolve os vínculos da escola, do mais novo ao mais antigo.
func (s *Service) SchoolLinkHistory(ctx context.Context, schoolID string) ([]organization.Link, error) {
	links, err := s.loadLinks(ctx)
	if err != nil {
		return nil, err
	}
	out := []organization.Link{}
	for _, l := range links {
		if l.SchoolID == schoolID {
			out = append(out, l)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Current() != out[j].Current() {
			return out[i].Current()
		}
		return out[i].StartedAt.After(out[j].StartedAt)
	})
	return out, nil
}

// OrganizationHistory devolve a auditoria da organização (RF-002 histórico).
func (s *Service) OrganizationHistory(ctx context.Context, id string) ([]operator.AuditEntry, error) {
	if _, err := s.FindOrganization(ctx, id); err != nil {
		return nil, err
	}
	if s.audit == nil {
		return []operator.AuditEntry{}, nil
	}
	return s.audit.ListAudit(ctx, ports.AuditFilter{Target: id, Limit: 200})
}

func (s *Service) actor(ctx context.Context) string {
	if op := OperatorFrom(ctx); op.Email != "" {
		return op.Email
	}
	return "sistema"
}

func orDash(v string) string {
	if v == "" {
		return "—"
	}
	return v
}

// CreateSchoolInOrganization cadastra a escola e a vincula (RF-003): à
// organização informada ou, sem ela, a uma organização nova com o nome da
// escola, em implantação.
func (s *Service) CreateSchoolInOrganization(ctx context.Context, orgID, id string, p school.Profile, pkg string, fluency bool) (*school.School, error) {
	if s.records != nil && orgID != "" {
		o, err := s.FindOrganization(ctx, orgID)
		if err != nil {
			return nil, err
		}
		if o.Status == organization.StatusCanceled {
			return nil, lessonplan.Conflict("a organização está cancelada")
		}
	}
	sc, err := s.CreateSchoolWithPackage(ctx, id, p, pkg, fluency)
	if err != nil || s.records == nil {
		return sc, err
	}
	if orgID == "" {
		o, err := s.CreateOrganization(ctx, organization.Profile{
			Name: sc.Name, LegalName: sc.LegalName, CNPJ: sc.CNPJ, Address: sc.Address,
			AdminContact: organization.Contact{Name: sc.Contact.Name, Email: sc.Contact.Email, Phone: sc.Contact.Phone},
		}, organization.StatusOnboarding)
		if err != nil {
			// CNPJ repetido ou dado fora do padrão: a organização nasce só com o nome.
			if o, err = s.CreateOrganization(ctx, organization.Profile{Name: sc.Name}, organization.StatusOnboarding); err != nil {
				return sc, fmt.Errorf("escola criada, mas a organização falhou: %w", err)
			}
		}
		orgID = o.ID
	}
	if err := s.LinkSchool(ctx, sc.ID, orgID); err != nil {
		return sc, fmt.Errorf("escola criada, mas o vínculo com a organização falhou: %w", err)
	}
	return sc, nil
}
