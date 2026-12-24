// Package backoffice reúne as operações do operador Didax: escolas, importação
// de usuários e turmas, convites e status de usuário (SPEC-015).
//
// Não é exposto pela API do app: o operador usa a CLI didax-admin. A futura
// tela de backoffice deve chamar este mesmo serviço.
package backoffice

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/aibudget"
	"github.com/tonnarruda/didax/backend/internal/app/correctionpacks"
	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	appletramento "github.com/tonnarruda/didax/backend/internal/app/letramento"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Deps monta o serviço.
type Deps struct {
	Users    ports.UserDirectory
	Schools  ports.SchoolRepository
	Classes  ports.ClassRepository
	Invites  ports.InviteStore
	Identity *appidentity.Service
	Clock    sys.Clock
	IDs      sys.IDGen
	// Backoffice com tela (SPEC-016). Opcionais para a CLI.
	Operators ports.OperatorRepository
	Audit     ports.AuditLog
	Sessions  ports.SessionStore
	Auth      *OperatorAuth
	// Painel (BO-15). Opcionais: sem eles o painel mostra zero nessas métricas.
	Usage    ports.AIUsageReader
	Expiring ports.ExpiringInvites
	// Saldo pré-pago na Anthropic. Opcional.
	Topups ports.AnthropicTopups
	// Pacotes de correções do Letramento (DIDAX-COM-002). Opcional: sem ele
	// as rotas de pacotes falham.
	Packs *correctionpacks.Service
	// AIBudget é a franquia mensal de IA das escolas (DIDAX-COM-003 §6).
	AIBudget *aibudget.Service
	// Qualidade da IA (F2-10). Opcional: sem ele a rota falha.
	AIContent ports.AIContentReader
	// Módulos por escola (SPEC-022). Opcionais: sem Modules a troca falha;
	// sem ModuleCounts a confirmação mostra zero.
	Modules      ports.SchoolModulesWriter
	ModuleCounts ports.ModuleContentCounter
	// LiveSessions encerra as partidas abertas ao desligar Engajamento
	// (MD-14). Opcional: sem ele, as partidas seguem até expirar.
	LiveSessions LiveSessionEnder
	// Notifications grava o aviso de limite de professores (LP-03). Opcional.
	Notifications ports.NotificationStore
	// FairUse guarda o limite do alerta de uso justo (SPEC-022 UJ-02).
	// Opcional: sem ele vale o padrão e não dá para trocar.
	FairUse ports.FairUseSettings
	// Proposals guarda a tabela de preços e as propostas comerciais.
	// Opcional: sem ele as rotas de propostas falham.
	Proposals ports.ProposalStore
	// Letramento escolhe os professores com o módulo. Opcional.
	Letramento *appletramento.Service
	// LiteracyResults dá a concordância professor × IA (SPEC-023 OB-03). Opcional.
	LiteracyResults ports.LiteracyResultRepository
	// Contracts guarda contratos e cobranças (SPEC-024). Opcional: sem ele
	// as rotas de contrato falham e a lista mostra "sem contrato".
	Contracts ports.ContractStore
	// SchoolAudit é o histórico de alterações da escola (F0-06), para o
	// convite de professor feito pela escola (SPEC-025 PF-01). Opcional.
	SchoolAudit ports.AuditRecorder
	// FX é o cadastro de câmbio (DIDAX-BACKOFFICE-001 §3.6). Opcional: sem ele,
	// vale o câmbio do contrato ou da tabela, como antes.
	FX ports.FXRateStore
	// AIRoutes e ModelPrices: configuração de IA por funcionalidade e preços
	// dos modelos (DIDAX-RF-001). Opcionais.
	AIRoutes    ports.AIRouteStore
	ModelPrices ports.ModelPriceStore
	// Records guarda os cadastros do backoffice 2.0: organizações, planos,
	// chamados, configurações e políticas de IA (DIDAX-BACKOFFICE-003 D-23).
	// Opcional: sem ele essas rotas falham.
	Records ports.RecordStore
	// Students e Enrollments dão alunos cadastrados e ativos para o
	// licenciamento (RF-005). Opcionais: sem eles, conta os usuários aluno.
	Students    ports.StudentRepository
	Enrollments ports.EnrollmentRepository
}

// LiveSessionEnder encerra as partidas ao vivo abertas de uma escola.
type LiveSessionEnder interface {
	EndSchoolSessions(ctx context.Context, tenantID string) (int, error)
}

// Service executa as operações do operador.
type Service struct {
	users         ports.UserDirectory
	schools       ports.SchoolRepository
	classes       ports.ClassRepository
	invites       ports.InviteStore
	identity      *appidentity.Service
	clock         sys.Clock
	ids           sys.IDGen
	operators     ports.OperatorRepository
	audit         ports.AuditLog
	sessions      ports.SessionStore
	auth          *OperatorAuth
	usage         ports.AIUsageReader
	expiring      ports.ExpiringInvites
	packs         *correctionpacks.Service
	aiBudget      *aibudget.Service
	topups        ports.AnthropicTopups
	aiContent     ports.AIContentReader
	modules       ports.SchoolModulesWriter
	modCounts     ports.ModuleContentCounter
	live          LiveSessionEnder
	notifications ports.NotificationStore
	fairUse       ports.FairUseSettings
	proposals     ports.ProposalStore
	letramento    *appletramento.Service
	litResults    ports.LiteracyResultRepository
	contracts     ports.ContractStore
	schoolAudit   ports.AuditRecorder
	fx            ports.FXRateStore
	routes        ports.AIRouteStore
	prices        ports.ModelPriceStore
	aiTasks       map[string]bool
	aiProviders   map[string]bool
	records       ports.RecordStore
	students      ports.StudentRepository
	enrollments   ports.EnrollmentRepository
	// orgMu serializa os vínculos escola → organização (um vigente por escola).
	orgMu sync.Mutex
}

// New monta o serviço.
func New(d Deps) *Service {
	if d.Clock == nil {
		d.Clock = sys.NewClock()
	}
	if d.IDs == nil {
		d.IDs = sys.NewIDGen()
	}
	return &Service{
		users: d.Users, schools: d.Schools, classes: d.Classes, invites: d.Invites,
		identity: d.Identity, clock: d.Clock, ids: d.IDs,
		operators: d.Operators, audit: d.Audit, sessions: d.Sessions, auth: d.Auth,
		usage: d.Usage, expiring: d.Expiring, aiContent: d.AIContent,
		packs: d.Packs, topups: d.Topups, aiBudget: d.AIBudget,
		modules: d.Modules, modCounts: d.ModuleCounts, live: d.LiveSessions, notifications: d.Notifications,
		fairUse: d.FairUse, proposals: d.Proposals, letramento: d.Letramento, litResults: d.LiteracyResults,
		contracts: d.Contracts, schoolAudit: d.SchoolAudit, fx: d.FX,
		routes: d.AIRoutes, prices: d.ModelPrices, records: d.Records, students: d.Students, enrollments: d.Enrollments,
	}
}

// CreateSchool cadastra uma escola ativa com o cadastro completo (SC-01,
// BO-11). Nasce no Core (SPEC-022 MD-05).
func (s *Service) CreateSchool(ctx context.Context, id string, p school.Profile) (*school.School, error) {
	return s.CreateSchoolWithPackage(ctx, id, p, school.PackageCore, false)
}

// CreateSchoolWithPackage é CreateSchool com os módulos de um nível (MD-05),
// mais o Letramento quando fluency (vendido à parte). Nível vazio vale
// Core.
func (s *Service) CreateSchoolWithPackage(ctx context.Context, id string, p school.Profile, pkg string, fluency bool) (*school.School, error) {
	if pkg == "" {
		pkg = school.PackageCore
	}
	mods, ok := school.PackageModules(pkg)
	if !ok {
		return nil, lessonplan.Invalid("nível de módulos desconhecido: "+pkg,
			lessonplan.FieldError{Field: "package", Reason: "invalid"})
	}
	if fluency {
		mods = school.WithFluency(mods)
	}
	return s.CreateSchoolWithModules(ctx, id, p, mods)
}

// CreateSchoolWithModules é CreateSchool com a lista de recursos
// (DIDAX-COM-004), que precisa se sustentar (dependências dentro).
func (s *Service) CreateSchoolWithModules(ctx context.Context, id string, p school.Profile, mods []school.Module) (*school.School, error) {
	if err := school.ValidateSelection(mods, "modules"); err != nil {
		return nil, err
	}
	mods, _ = school.NormalizeModules(mods)
	now := s.clock.Now()
	sc, err := school.New(id, p.Name, now)
	if err != nil {
		return nil, err
	}
	sc.Modules = mods
	if err := sc.ApplyProfile(p, now); err != nil {
		return nil, err
	}
	if taken, err := s.addressTaken(ctx, sc.ID); err != nil {
		return nil, err
	} else if taken {
		return nil, lessonplan.Invalid("já existe escola com este endereço: escolha outro ID",
			lessonplan.FieldError{Field: "id", Reason: "taken"})
	}
	if err := s.schools.InsertSchool(ctx, sc); err != nil {
		return nil, err
	}
	return sc, s.record(ctx, operator.ActionSchoolCreate, sc.ID, sc.ID, sc.Name)
}

// reservedSlugs são os endereços de didaxedu.app que não podem ser de escola
// (frontend: schoolAddress.js).
var reservedSlugs = map[string]bool{"www": true, "app": true, "api": true, "admin": true, "backoffice": true}

// addressTaken diz se o endereço que sai do ID já é de outra escola:
// sch_a_b e sch_a-b são IDs diferentes, mas dariam o mesmo a-b. ID repetido é
// com o InsertSchool.
func (s *Service) addressTaken(ctx context.Context, id string) (bool, error) {
	slug := school.Slug(id)
	if slug == "" {
		return false, lessonplan.Invalid("ID da escola precisa ter letra ou número depois de sch_",
			lessonplan.FieldError{Field: "id", Reason: "invalid"})
	}
	if reservedSlugs[slug] {
		return true, nil
	}
	all, err := s.schools.ListSchools(ctx)
	if err != nil {
		return false, err
	}
	for _, sc := range all {
		if sc.ID != id && sc.URLSlug() == slug {
			return true, nil
		}
	}
	return false, nil
}

// UpdateSchoolProfile edita os dados cadastrais (BO-11). O ID não muda.
func (s *Service) UpdateSchoolProfile(ctx context.Context, id string, p school.Profile) (*school.School, error) {
	sc, err := s.schools.FindSchool(ctx, id)
	if err != nil {
		return nil, err
	}
	before := sc.Profile()
	if err := sc.ApplyProfile(p, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.schools.UpdateSchool(ctx, sc); err != nil {
		return nil, err
	}
	return sc, s.record(ctx, operator.ActionSchoolUpdate, sc.ID, sc.ID, changedFields(before, sc.Profile()))
}

// changedFields lista os campos alterados, sem os valores (o log não guarda dado pessoal do responsável).
func changedFields(a, b school.Profile) string {
	var out []string
	add := func(label string, x, y string) {
		if x != y {
			out = append(out, label)
		}
	}
	add("nome", a.Name, b.Name)
	add("razão social", a.LegalName, b.LegalName)
	add("CNPJ", a.CNPJ, b.CNPJ)
	if a.Address != b.Address {
		out = append(out, "endereço")
	}
	if a.Contact != b.Contact {
		out = append(out, "responsável")
	}
	if len(out) == 0 {
		return "sem alterações"
	}
	return strings.Join(out, ", ")
}

// ListSchools lista as escolas.
func (s *Service) ListSchools(ctx context.Context) ([]*school.School, error) {
	return s.schools.ListSchools(ctx)
}

// SetSchoolStatus suspende ou reativa a escola (SC-02, SC-03).
func (s *Service) SetSchoolStatus(ctx context.Context, id string, status school.Status) (*school.School, error) {
	sc, err := s.schools.FindSchool(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := sc.SetStatus(status, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.schools.UpdateSchool(ctx, sc); err != nil {
		return nil, err
	}
	action := operator.ActionSchoolActivate
	if status == school.StatusSuspended {
		action = operator.ActionSchoolSuspend
	}
	return sc, s.record(ctx, action, sc.ID, sc.ID, "")
}

// IssueInvite emite um convite novo para o usuário do login (CL-04).
func (s *Service) IssueInvite(ctx context.Context, login string, ttl time.Duration) (*appidentity.IssuedInvite, error) {
	u, err := s.identity.FindByLogin(ctx, login)
	if err != nil {
		return nil, err
	}
	return s.IssueInviteByID(ctx, u.ID, ttl)
}

// IssueInviteByID emite um convite novo para o usuário. O token nunca vai
// para a auditoria.
func (s *Service) IssueInviteByID(ctx context.Context, userID string, ttl time.Duration) (*appidentity.IssuedInvite, error) {
	inv, err := s.identity.IssueInvite(ctx, userID, ttl)
	if err != nil {
		return nil, err
	}
	return inv, s.record(ctx, operator.ActionInvite, inv.User.TenantID, inv.User.Login(), "")
}

// SetUserStatus desativa ou reativa o usuário do login (US-06).
func (s *Service) SetUserStatus(ctx context.Context, login string, status domainid.Status) (*domainid.User, error) {
	u, err := s.identity.FindByLogin(ctx, login)
	if err != nil {
		return nil, err
	}
	return s.SetUserStatusByID(ctx, u.ID, status)
}

// SetUserStatusByID desativa ou reativa o usuário.
func (s *Service) SetUserStatusByID(ctx context.Context, userID string, status domainid.Status) (*domainid.User, error) {
	// Reativar professor ocupa vaga de novo: confere o limite (LP-04).
	if status != domainid.StatusDisabled {
		prev, err := s.users.FindUserByID(ctx, userID)
		if err != nil {
			return nil, err
		}
		if prev.Role == lessonplan.RoleProfessor && prev.Status.Effective() == domainid.StatusDisabled {
			if err := s.ensureTeacherSeats(ctx, prev.TenantID, 1); err != nil {
				return nil, err
			}
		}
	}
	u, err := s.identity.SetUserStatus(ctx, userID, status)
	if err != nil {
		return nil, err
	}
	if u.Role == lessonplan.RoleProfessor && status != domainid.StatusDisabled {
		s.warnTeacherLimit(ctx, u.TenantID)
	}
	action := operator.ActionUserEnable
	detail := string(u.Status)
	if status == domainid.StatusDisabled {
		action = operator.ActionUserDisable
	}
	return u, s.record(ctx, action, u.TenantID, u.Login(), detail)
}

// parseRole aceita os papéis do app escritos em português (SPEC-015 §5).
func parseRole(v string) (lessonplan.Role, bool) {
	r := lessonplan.Role(slugPart(v, ""))
	return r, r.Valid()
}
