// Package httpapi expõe o módulo Plano de Aula por HTTP.
//
// Roteamento com o ServeMux do Go 1.22 — o módulo tem ~22 rotas e nenhuma
// necessidade que justifique um framework (plan.md D1).
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/app/aichat"
	appanalytics "github.com/tonnarruda/didax/backend/internal/app/analytics"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	appaudit "github.com/tonnarruda/didax/backend/internal/app/audit"
	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/app/correctionpacks"
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	appfluency "github.com/tonnarruda/didax/backend/internal/app/fluency"
	"github.com/tonnarruda/didax/backend/internal/app/gradebook"
	appguardians "github.com/tonnarruda/didax/backend/internal/app/guardians"
	"github.com/tonnarruda/didax/backend/internal/app/home"
	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	appinterventions "github.com/tonnarruda/didax/backend/internal/app/interventions"
	appinvestigations "github.com/tonnarruda/didax/backend/internal/app/investigations"
	"github.com/tonnarruda/didax/backend/internal/app/letramento"
	"github.com/tonnarruda/didax/backend/internal/app/library"
	appliteracy "github.com/tonnarruda/didax/backend/internal/app/literacy"
	applive "github.com/tonnarruda/didax/backend/internal/app/live"
	"github.com/tonnarruda/didax/backend/internal/app/materials"
	"github.com/tonnarruda/didax/backend/internal/app/notifications"
	appobservations "github.com/tonnarruda/didax/backend/internal/app/observations"
	appops "github.com/tonnarruda/didax/backend/internal/app/ops"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	appprivacy "github.com/tonnarruda/didax/backend/internal/app/privacy"
	"github.com/tonnarruda/didax/backend/internal/app/questions"
	"github.com/tonnarruda/didax/backend/internal/app/quizzes"
	apprecovery "github.com/tonnarruda/didax/backend/internal/app/recovery"
	"github.com/tonnarruda/didax/backend/internal/app/reports"
	"github.com/tonnarruda/didax/backend/internal/app/scans"
	appsettings "github.com/tonnarruda/didax/backend/internal/app/settings"
	"github.com/tonnarruda/didax/backend/internal/app/skilllinks"
	"github.com/tonnarruda/didax/backend/internal/app/terms"
	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/pkg/dbstats"
	"github.com/tonnarruda/didax/backend/internal/pkg/reqid"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Server atende as rotas do módulo.
type Server struct {
	svc           *plans.Service
	classes       *classes.Service
	settings      *appsettings.Service
	terms         *terms.Service
	gradebook     *gradebook.Service
	calendar      *calendar.Service
	questions     *questions.Service
	assessments   *assessments.Service
	materials     *materials.Service
	corrections   *corrections.Service
	letramento    *letramento.Service
	literacy      *appliteracy.Service
	fluency       *appfluency.Service
	quizzes       *quizzes.Service
	live          *applive.Service
	scans         *scans.Service
	reports       *reports.Service
	library       *library.Service
	aichat        *aichat.Service
	home          *home.Service
	notifications *notifications.Service
	identity      *appidentity.Service
	backoffice    *backoffice.Service
	auth          Authenticator
	bncc          *bncc.Catalog
	log           *slog.Logger
	exposeDocs    bool
	hsts          bool
	limiter       *aiLimiter
	schoolLimiter *aiLimiter
	loginLimiter  *aiLimiter
	// packs é o pacote de correções do Letramento (saldo para a gestão).
	packs *correctionpacks.Service
	// weekly conta as ações de IA por pessoa e semana (D-21). nil: sem limite.
	weekly         ports.WeeklyAIActions
	weeklyPerClass weeklyPerClass
	// aiBudget é a franquia mensal de IA da escola (COM-003 §6). nil: sem franquia.
	aiBudget aiBudgetChecker
	// idem evita gerar duas vezes a mesma tentativa de IA. nil: sem proteção.
	idem ports.IdempotencyStore
	// SPEC-015/016: convites, backoffice e contador de IA por escola.
	inviteLimiter *aiLimiter
	// joinLimiter e joinMissLimiter limitam a entrada no quiz ao vivo (QZ-22).
	joinLimiter     *aiLimiter
	joinMissLimiter *aiLimiter
	// streamsDone fecha os streams do quiz ao vivo no desligamento.
	streamsDone          chan struct{}
	streamsOnce          sync.Once
	operatorLoginLimiter *aiLimiter
	trustedProxies       []netip.Prefix
	appBaseURL           string
	schoolURLTemplate    string
	aiCatalog            AICatalogInfo
	ops                  *appops.Service
	history              *appaudit.Service
	privacy              *appprivacy.Service
	guardians            *appguardians.Service
	observations         *appobservations.Service
	recovery             *apprecovery.Service
	interventions        *appinterventions.Service
	investigations       *appinvestigations.Service
	skillLinks           *skilllinks.Service
	opsRecorder          *appops.Recorder
	ping                 func(ctx context.Context) error
	// rootMux e authedMux dão o padrão da rota fora dos handlers (contagem
	// de 4xx e pânico, F0-07).
	rootMux, authedMux *http.ServeMux
	// schoolGate confere suspensão e módulos da escola a cada requisição
	// (SPEC-022). nil: sem conferência (testes que não tratam de módulos).
	schoolGate *SchoolGate
	// routeOwners é o dono de cada rota autenticada (MD-12), para o teste.
	routeOwners map[string]Owner
}

// Deps reúne os serviços expostos pelo servidor.
type Deps struct {
	Plans       *plans.Service
	Classes     *classes.Service
	Settings    *appsettings.Service
	Calendar    *calendar.Service
	Questions   *questions.Service
	Assessments *assessments.Service
	Materials   *materials.Service
	Corrections *corrections.Service
	// Letramento: professores com o módulo quando o contrato limita.
	Letramento *letramento.Service
	// Literacy é a Produção Textual do Letramento (SPEC-023); opcional.
	Literacy *appliteracy.Service
	// Fluency é o módulo Fluência Leitora; opcional.
	Fluency *appfluency.Service
	// Quizzes é o quiz ao vivo enquanto documento (SPEC-020); opcional.
	Quizzes *quizzes.Service
	// Live é a partida do quiz ao vivo (SPEC-020); opcional.
	Live *applive.Service
	// Scans é a folha de respostas com QR (SPEC-021); opcional.
	Scans         *scans.Service
	Reports       *reports.Service
	Library       *library.Service
	AIChat        *aichat.Service
	Home          *home.Service
	Notifications *notifications.Service
	Identity      *appidentity.Service
	Backoffice    *backoffice.Service
	Terms         *terms.Service
	Gradebook     *gradebook.Service
	// Packs é opcional: sem ele, a gestão não vê o saldo do Letramento.
	Packs *correctionpacks.Service
	// History é o histórico de alterações da escola (F0-06); opcional.
	History *appaudit.Service
	// Privacy atende os pedidos do titular sobre dados de alunos (F4-03); opcional.
	Privacy *appprivacy.Service
	// Guardians é o portal dos responsáveis (F4-02).
	Guardians *appguardians.Service
	// Observations são as observações pedagógicas sobre alunos (F2-05); opcional.
	Observations *appobservations.Service
	// Recovery gera a recuperação a partir do diagnóstico (F2-07); opcional.
	Recovery *apprecovery.Service
	// Interventions são as intervenções pedagógicas (F2-08); opcional.
	Interventions *appinterventions.Service
	// Investigations e SkillLinks são do Radar (R2 e R3); opcionais.
	Investigations *appinvestigations.Service
	SkillLinks     *skilllinks.Service
	// Ops, OpsRecorder e Ping são a observabilidade do backoffice (F0-07);
	// opcionais: sem eles, nada é gravado e o healthz não confere o banco.
	Ops         *appops.Service
	OpsRecorder *appops.Recorder
	Ping        func(ctx context.Context) error
	// SchoolGate confere suspensão e módulos da escola (SPEC-022); opcional.
	SchoolGate *SchoolGate
}

// NewServer monta o servidor. catalog pode ser nil (busca BNCC devolve lista vazia).
func NewServer(deps Deps, auth Authenticator, log *slog.Logger, catalog *bncc.Catalog) *Server {
	if log == nil {
		log = slog.Default()
	}
	return &Server{
		svc: deps.Plans, classes: deps.Classes, settings: deps.Settings,
		calendar: deps.Calendar, questions: deps.Questions, assessments: deps.Assessments,
		materials: deps.Materials, corrections: deps.Corrections, letramento: deps.Letramento, literacy: deps.Literacy, fluency: deps.Fluency, quizzes: deps.Quizzes, live: deps.Live, scans: deps.Scans,
		reports: deps.Reports, library: deps.Library, aichat: deps.AIChat,
		home: deps.Home, notifications: deps.Notifications, identity: deps.Identity,
		backoffice: deps.Backoffice, terms: deps.Terms, gradebook: deps.Gradebook,
		packs: deps.Packs, history: deps.History, privacy: deps.Privacy, guardians: deps.Guardians, observations: deps.Observations, recovery: deps.Recovery, interventions: deps.Interventions, investigations: deps.Investigations, skillLinks: deps.SkillLinks,
		ops: deps.Ops, opsRecorder: deps.OpsRecorder, ping: deps.Ping, schoolGate: deps.SchoolGate,
		auth: auth, bncc: catalog, log: log,
		exposeDocs: true,
		limiter:    newAILimiter(60, time.Minute),
		// Limite invisível contra abuso por escola (AI_SCHOOL_QUOTA,
		// DIDAX-COM-001 §8.1). Teto alto: um professor normal nunca encosta.
		schoolLimiter: newAILimiter(1000, time.Hour),
		// Falhas de login por e-mail: 10 em 15 min. Chaveado por conta, não por
		// IP, para não bloquear a escola inteira atrás do mesmo NAT.
		loginLimiter:         newAILimiter(10, 15*time.Minute),
		inviteLimiter:        newAILimiter(inviteRateMax, time.Minute),
		joinLimiter:          newAILimiter(liveJoinPerCode, time.Minute),
		joinMissLimiter:      newAILimiter(liveJoinMisses, time.Minute),
		streamsDone:          make(chan struct{}),
		operatorLoginLimiter: newAILimiter(operatorLoginRate, time.Minute),
	}
}

// ConfigureSecurity liga ou desliga Swagger e HSTS.
func (s *Server) ConfigureSecurity(exposeDocs, hsts bool) *Server {
	s.exposeDocs = exposeDocs
	s.hsts = hsts
	return s
}

// SetAIRateLimit substitui a cota de rotas caras (sub+tenant).
func (s *Server) SetAIRateLimit(max int, window time.Duration) *Server {
	s.limiter = newAILimiter(max, window)
	return s
}

// SetAISchoolQuota substitui a cota compartilhada da escola (tenant).
func (s *Server) SetAISchoolQuota(max int, window time.Duration) *Server {
	s.schoolLimiter = newAILimiter(max, window)
	return s
}

// SetInviteRateLimit substitui o limite por IP das rotas de convite (IV-10).
func (s *Server) SetInviteRateLimit(max int, window time.Duration) *Server {
	s.inviteLimiter = newAILimiter(max, window)
	return s
}

// Handler devolve o roteador com os middlewares aplicados.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// Health check fica fora da autenticação. Swagger só em ambiente não-prod.
	mux.HandleFunc("GET /v1/healthz", s.health)
	if s.exposeDocs {
		mux.HandleFunc("GET /v1/openapi.yaml", s.spec)
		mux.HandleFunc("GET /docs", s.docs)
		mux.HandleFunc("GET /docs/", s.docs)
	} else {
		gone := func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) }
		mux.HandleFunc("GET /v1/openapi.yaml", gone)
		mux.HandleFunc("GET /docs", gone)
		mux.HandleFunc("GET /docs/", gone)
	}
	mux.HandleFunc("GET /v1/schools/by-slug/{slug}", s.schoolBySlug)
	mux.HandleFunc("POST /v1/auth/login", s.login)
	mux.HandleFunc("POST /v1/auth/refresh", s.refresh)
	mux.HandleFunc("POST /v1/auth/logout", s.logout)
	mux.HandleFunc("POST /v1/auth/invites/inspect", s.limitByIP(s.inspectInvite))
	mux.HandleFunc("POST /v1/auth/invites/accept", s.limitByIP(s.acceptInvite))
	// Quiz ao vivo, lado do jogador (SPEC-020 QZ-22, QZ-25, QZ-27): fora da
	// autenticação obrigatória. A entrada aceita credencial opcional; as
	// demais, o token do jogador. O stream atende também o telão (Bearer).
	mux.HandleFunc("POST /v1/live/join", s.joinLive)
	// Sem sessão da escola, o Gestão é conferido pela escola da
	// partida (SPEC-022 MD-14).
	mux.HandleFunc("GET /v1/live/sessions/{id}/me", s.liveSessionModule(s.getLiveMe))
	mux.HandleFunc("POST /v1/live/sessions/{id}/answers", s.liveSessionModule(s.answerLive))
	mux.HandleFunc("GET /v1/live/sessions/{id}/images/{imageId}", s.liveSessionModule(s.getLiveImage))
	mux.HandleFunc("GET /v1/live/sessions/{id}/stream", s.liveSessionModule(s.liveStream))
	s.registerBackoffice(mux)

	authed := http.NewServeMux()
	s.routeOwners = map[string]Owner{}

	s.route(authed, "GET /v1/lesson-plans/onboarding", ownPlanejamento, s.onboarding)
	s.route(authed, "GET /v1/bncc/skills", ownBase, s.searchBNCC)

	// generate cobra no handler: o plano anual só se revela no corpo (CR-01).
	s.route(authed, "POST /v1/lesson-plans/generate", ownPlanejamento, s.limitAIDeferred(usage.FeaturePlanGenerate, s.generate))
	s.route(authed, "POST /v1/lesson-plans/clarify", ownPlanejamento, s.limitAI(usage.FeaturePlanClarify, s.clarifyPlan))
	s.route(authed, "GET /v1/lesson-plans", ownPlanejamento, s.list)
	s.route(authed, "GET /v1/lesson-plans/{id}", ownPlanejamento, s.get)
	s.route(authed, "PATCH /v1/lesson-plans/{id}", ownPlanejamento, s.update)
	s.route(authed, "DELETE /v1/lesson-plans/{id}", ownPlanejamento, s.trash)

	// "trash" é literal e vence "{id}" no ServeMux. Os IDs de plano são UUID,
	// então nenhum plano fica inalcançável por causa desta rota.
	s.route(authed, "POST /v1/lesson-plans/trash/empty", ownPlanejamento, s.emptyTrash)
	s.route(authed, "DELETE /v1/lesson-plans/{id}/purge", ownPlanejamento, s.purge)

	s.route(authed, "POST /v1/lesson-plans/{id}/publish", ownPlanejamento, s.publish)
	s.route(authed, "POST /v1/lesson-plans/{id}/approve", ownPlanejamento, s.approve)
	s.route(authed, "POST /v1/lesson-plans/{id}/return", ownPlanejamento, s.returnPlan)
	s.route(authed, "POST /v1/lesson-plans/{id}/submit-review", ownPlanejamento, s.submitReview)
	s.route(authed, "POST /v1/lesson-plans/{id}/duplicate", ownPlanejamento, s.duplicate)
	s.route(authed, "POST /v1/lesson-plans/{id}/archive", ownPlanejamento, s.archive)
	s.route(authed, "POST /v1/lesson-plans/{id}/unarchive", ownPlanejamento, s.unarchive)
	s.route(authed, "POST /v1/lesson-plans/{id}/restore", ownPlanejamento, s.restore)

	s.route(authed, "PUT /v1/lesson-plans/{id}/favorite", ownPlanejamento, s.favorite(true))
	s.route(authed, "DELETE /v1/lesson-plans/{id}/favorite", ownPlanejamento, s.favorite(false))

	// A rota de diff precede a de {number} porque "diff" casaria como número
	// inválido — o ServeMux resolve pelo padrão mais específico, mas manter a
	// ordem explícita deixa a intenção clara para quem lê.
	s.route(authed, "GET /v1/lesson-plans/{id}/versions/diff", ownPlanejamento, s.diffVersions)
	s.route(authed, "GET /v1/lesson-plans/{id}/versions", ownPlanejamento, s.listVersions)
	s.route(authed, "GET /v1/lesson-plans/{id}/versions/{number}", ownPlanejamento, s.getVersion)
	s.route(authed, "POST /v1/lesson-plans/{id}/versions/{number}/restore", ownPlanejamento, s.restoreVersion)

	s.route(authed, "POST /v1/lesson-plans/{id}/shares", ownPlanejamento, s.share)
	s.route(authed, "DELETE /v1/lesson-plans/{id}/shares/{shareId}", ownPlanejamento, s.unshare)

	// Aulas agendadas do plano (P1.1).
	s.route(authed, "GET /v1/lesson-plans/{id}/lessons", ownPlanejamento, s.listLessons)
	s.route(authed, "POST /v1/lesson-plans/{id}/lessons", ownPlanejamento, s.scheduleLesson)
	s.route(authed, "DELETE /v1/lesson-plans/{id}/lessons/{lessonId}", ownPlanejamento, s.unscheduleLesson)
	s.route(authed, "PUT /v1/lesson-plans/{id}/lessons/{lessonId}/record", ownPlanejamento, s.recordLesson)
	// Versões adaptadas do plano (P3.3).
	s.route(authed, "GET /v1/lesson-plans/{id}/adaptations", ownPlanejamento, s.listAdaptations)
	s.route(authed, "POST /v1/lesson-plans/{id}/adaptations", ownPlanejamento, s.limitAIDeferred(usage.FeaturePlanTransform, s.createAdaptation))
	// Aulas de uma unidade do plano anual e o plano completo de cada uma (P1.2).
	s.route(authed, "POST /v1/lesson-plans/{id}/sequence", ownPlanejamento, s.limitAI(usage.FeaturePlanSequence, s.generateSequence))
	s.route(authed, "POST /v1/lesson-plans/{id}/complete", ownPlanejamento, s.limitAI(usage.FeaturePlanGenerate, s.completeLesson))

	s.route(authed, "GET /v1/lesson-plans/{id}/export", ownPlanejamento, s.export)
	s.route(authed, "POST /v1/lesson-plans/{id}/ai/{action}", ownPlanejamento, s.limitAIDeferred(usage.FeaturePlanTransform, s.applyAI))

	s.route(authed, "POST /v1/classes", ownBase, s.createClass)
	s.route(authed, "GET /v1/classes", ownBase, s.listClasses)
	s.route(authed, "GET /v1/classes/{id}", ownBase, s.getClass)
	s.route(authed, "PATCH /v1/classes/{id}", ownBase, s.updateClass)
	s.route(authed, "DELETE /v1/classes/{id}", ownBase, s.deleteClass)
	// Matrícula (SPEC-025 MT): a gestão matricula, transfere e encerra.
	s.route(authed, "GET /v1/classes/{id}/students", ownBase, s.classRoster)
	s.route(authed, "POST /v1/classes/{id}/enrollments", ownBase, s.enrollStudents)
	s.route(authed, "POST /v1/classes/{id}/students/{studentId}/end", ownBase, s.endStudentInClass)
	s.route(authed, "POST /v1/classes/{id}/students/{studentId}/transfer", ownBase, s.transferStudentInClass)
	s.route(authed, "POST /v1/enrollments/{id}/end", ownBase, s.endEnrollment)
	s.route(authed, "POST /v1/enrollments/{id}/transfer", ownBase, s.transferEnrollment)
	// Cadastro único do aluno na escola (SPEC-025 AL, AA).
	s.route(authed, "GET /v1/school/students", ownBase, s.listStudents)
	s.route(authed, "POST /v1/school/students", ownBase, s.createStudent)
	s.route(authed, "GET /v1/school/students/{id}", ownBase, s.getStudent)
	s.route(authed, "PATCH /v1/school/students/{id}", ownBase, s.updateStudent)
	s.route(authed, "POST /v1/school/students/{id}/access", ownBase, s.studentAccessByID)
	// Convite de professor pela escola (SPEC-025 PF).
	s.route(authed, "POST /v1/school/teachers/invites", ownBase, s.inviteTeacher)
	s.route(authed, "POST /v1/school/teachers/{id}/invite", ownBase, s.reissueTeacherInvite)
	// Professores da turma (F1-02): a gestão vincula e troca (SPEC-025 TU-04).
	s.route(authed, "POST /v1/classes/{id}/teachers", ownBase, s.assignTeacher)
	s.route(authed, "PUT /v1/classes/{id}/teachers", ownBase, s.replaceTeacher)
	s.route(authed, "DELETE /v1/classes/{id}/teachers", ownBase, s.unassignTeacher)
	s.route(authed, "GET /v1/school/teachers", ownBase, s.schoolTeachers)
	s.route(authed, "PUT /v1/classes/{id}/status", ownBase, s.setClassStatus)
	// Turmas de cada coordenador (F1-01b): só a administração define.
	s.route(authed, "GET /v1/school/coordinators", ownBase, s.schoolCoordinators)
	s.route(authed, "PUT /v1/school/coordinators/{id}/classes", ownBase, s.setCoordinatorClasses)
	s.route(authed, "GET /v1/school/rollover", ownBase, s.rolloverPreview)
	s.route(authed, "POST /v1/school/rollover", ownBase, s.rollover)
	s.route(authed, "POST /v1/classes/{id}/students/{studentId}/access", ownBase, s.studentAccess)
	s.route(authed, "POST /v1/classes/{id}/students/access", ownBase, s.studentsAccessAll)
	s.route(authed, "PUT /v1/classes/{id}/attendance", ownFamiliaBoletim, s.upsertAttendance)
	s.route(authed, "GET /v1/classes/{id}/attendance", ownFamiliaBoletim, s.listAttendance)

	s.route(authed, "GET /v1/me/settings", ownBase, s.getSettings)
	s.route(authed, "PATCH /v1/me/settings", ownBase, s.updateSettings)
	s.route(authed, "GET /v1/me/avatar", ownBase, s.getAvatar)
	s.route(authed, "PUT /v1/me/avatar", ownBase, s.putAvatar)
	s.route(authed, "DELETE /v1/me/avatar", ownBase, s.deleteAvatar)
	s.route(authed, "GET /v1/terms", ownBase, s.getTerm)
	s.route(authed, "PUT /v1/terms/{year}", ownBase, s.putTerm)
	s.route(authed, "GET /v1/classes/{id}/gradebook", ownFamiliaBoletim, s.classGradebook)
	s.route(authed, "POST /v1/classes/{id}/gradebook/close", ownFamiliaBoletim, s.closeGradebook)
	s.route(authed, "POST /v1/classes/{id}/gradebook/reopen", ownFamiliaBoletim, s.reopenGradebook)
	s.route(authed, "GET /v1/aluno/boletim", ownFamiliaBoletim, s.studentReportCard)

	s.route(authed, "POST /v1/calendar/events", ownBase, s.createCalendarEvent)
	s.route(authed, "GET /v1/calendar/events", ownBase, s.listCalendarEvents)
	s.route(authed, "GET /v1/calendar/events/{id}", ownBase, s.getCalendarEvent)
	s.route(authed, "PATCH /v1/calendar/events/{id}", ownBase, s.updateCalendarEvent)
	s.route(authed, "DELETE /v1/calendar/events/{id}", ownBase, s.deleteCalendarEvent)

	s.route(authed, "POST /v1/questions", ownAvaliacoes, s.createQuestion)
	s.route(authed, "GET /v1/questions", ownAvaliacoes, s.listQuestions)
	s.route(authed, "POST /v1/questions/generate", ownAvaliacoes, s.limitAIDeferred(usage.FeatureQuestions, s.generateQuestions))
	s.route(authed, "GET /v1/questions/{id}", ownAvaliacoes, s.getQuestion)
	s.route(authed, "PATCH /v1/questions/{id}", ownAvaliacoes, s.updateQuestion)
	s.route(authed, "DELETE /v1/questions/{id}", ownAvaliacoes, s.deleteQuestion)

	// Quiz ao vivo: o documento (SPEC-020 QZ-01 a QZ-05, QZ-10).
	s.route(authed, "POST /v1/quizzes", ownQuizAoVivo, s.createQuiz)
	s.route(authed, "POST /v1/quizzes/generate", ownQuizAoVivo, s.limitAI(usage.FeatureQuiz, s.generateQuiz))
	s.route(authed, "POST /v1/quizzes/{id}/ai-edit", ownQuizAoVivo, s.limitAI(usage.FeatureQuizEdit, s.aiEditQuiz))
	s.route(authed, "GET /v1/quizzes", ownQuizAoVivo, s.listQuizzes)
	s.route(authed, "GET /v1/quizzes/{id}", ownQuizAoVivo, s.getQuiz)
	s.route(authed, "PATCH /v1/quizzes/{id}", ownQuizAoVivo, s.updateQuiz)
	s.route(authed, "DELETE /v1/quizzes/{id}", ownQuizAoVivo, s.trashQuiz)
	s.route(authed, "POST /v1/quizzes/{id}/restore", ownQuizAoVivo, s.restoreQuiz)
	s.route(authed, "POST /v1/quizzes/{id}/duplicate", ownQuizAoVivo, s.duplicateQuiz)
	s.route(authed, "GET /v1/quizzes/{id}/export.pdf", ownQuizAoVivo, s.exportQuizPDF)
	s.route(authed, "POST /v1/quizzes/{id}/import-questions", ownQuizAoVivo, s.importQuizQuestions)
	s.route(authed, "POST /v1/quiz-images", ownQuizAoVivo, s.uploadQuizImage)
	s.route(authed, "GET /v1/quiz-images/{id}", ownQuizAoVivo, s.getQuizImage)

	// Partida do quiz ao vivo, lado do professor (SPEC-020 QZ-20 a QZ-40).
	s.route(authed, "POST /v1/quizzes/{id}/sessions", ownQuizAoVivo, s.openLiveSession)
	s.route(authed, "GET /v1/quizzes/{id}/sessions", ownQuizAoVivo, s.listLiveSessions)
	s.route(authed, "GET /v1/live/sessions/{id}/host", ownQuizAoVivo, s.getLiveHost)
	s.route(authed, "POST /v1/live/sessions/{id}/commands", ownQuizAoVivo, s.runLiveCommand)
	s.route(authed, "GET /v1/live/sessions/{id}/report", ownQuizAoVivo, s.getLiveReport)
	s.route(authed, "GET /v1/live/sessions/{id}/report.csv", ownQuizAoVivo, s.getLiveReportCSV)

	s.route(authed, "POST /v1/assessments", ownAvaliacoes, s.createAssessment)
	s.route(authed, "GET /v1/assessments", ownAvaliacoes, s.listAssessments)
	s.route(authed, "POST /v1/assessments/generate", ownAvaliacoes, s.limitAIDeferred(usage.FeatureAssessment, s.generateAssessment))
	s.route(authed, "POST /v1/assessments/from-handoff", ownAvaliacoes, s.createAssessmentFromHandoff)
	s.route(authed, "GET /v1/assessments/{id}", ownAvaliacoes, s.getAssessment)
	s.route(authed, "PATCH /v1/assessments/{id}", ownAvaliacoes, s.updateAssessment)
	s.route(authed, "DELETE /v1/assessments/{id}", ownAvaliacoes, s.deleteAssessment)
	s.route(authed, "POST /v1/assessments/{id}/publish", ownAvaliacoes, s.publishAssessment)
	s.route(authed, "GET /v1/assessments/{id}/export", ownAvaliacoes, s.exportAssessment)
	s.route(authed, "GET /v1/assessments/{id}/skill-results", ownCorrecao, s.assessmentSkillResults)
	// Correção de discursiva por questão (P3).
	s.route(authed, "GET /v1/assessments/{id}/open-answers", ownCorrecao, s.openAnswers)
	s.route(authed, "GET /v1/assessments/{id}/correction", ownCorrecao, s.assessmentCorrection)
	s.route(authed, "POST /v1/assessments/{id}/open-grades/ai", ownCorrecao, s.limitAIDeferred(usage.FeatureOpenGradeBatch, s.openGradesAI))
	s.route(authed, "POST /v1/assessments/{id}/open-grades", ownCorrecao, s.concludeOpenGrades)

	s.route(authed, "POST /v1/materials", ownMateriais, s.createMaterial)
	s.route(authed, "GET /v1/materials", ownMateriais, s.listMaterials)
	s.route(authed, "POST /v1/materials/generate", ownMateriais, s.limitAI(usage.FeatureMaterial, s.generateMaterial))
	s.route(authed, "POST /v1/materials/from-handoff", ownMateriais, s.materialFromHandoff)
	s.route(authed, "GET /v1/materials/{id}", ownMateriais, s.getMaterial)
	s.route(authed, "PATCH /v1/materials/{id}", ownMateriais, s.updateMaterial)
	s.route(authed, "DELETE /v1/materials/{id}", ownMateriais, s.deleteMaterial)
	s.route(authed, "POST /v1/materials/{id}/publish", ownMateriais, s.publishMaterial)
	s.route(authed, "GET /v1/materials/{id}/export", ownMateriais, s.exportMaterial)

	s.route(authed, "POST /v1/corrections", ownCorrecao, s.createCorrection)
	s.route(authed, "GET /v1/corrections", ownCorrecao, s.listCorrections)
	// Correção por foto cobra no handler: um peso por arquivo (CR-06).
	s.route(authed, "GET /v1/corrections/{id}", ownCorrecao, s.getCorrection)
	s.route(authed, "GET /v1/corrections/{id}/exam", ownCorrecao, s.getCorrectionExam)
	s.route(authed, "POST /v1/corrections/{id}/grade", ownCorrecao, s.gradeCorrection)
	s.route(authed, "POST /v1/corrections/{id}/auto-grade", ownCorrecao, s.autoGradeCorrection)
	s.route(authed, "POST /v1/corrections/{id}/ai/feedback", ownCorrecao, s.limitAI(usage.FeatureFeedback, s.suggestCorrectionFeedback))
	s.route(authed, "GET /v1/corrections/{id}/attachments/{idx}", ownCorrecao, s.getCorrectionAttachment)

	// Folha de respostas com QR (SPEC-021).
	s.route(authed, "GET /v1/assessments/{id}/answer-sheets.pdf", ownCorrecao, s.answerSheetsPDF)
	s.route(authed, "POST /v1/assessments/{id}/scan-batches", ownCorrecao, s.createScanBatch)
	s.route(authed, "GET /v1/assessments/{id}/scan-batches", ownCorrecao, s.listScanBatches)
	s.route(authed, "GET /v1/scan-batches/{id}", ownCorrecao, s.getScanBatch)
	s.route(authed, "POST /v1/scan-batches/{id}/files", ownCorrecao, s.addScanFile)
	s.route(authed, "GET /v1/scan-pages/{id}/image", ownCorrecao, s.getScanPageImage)
	s.route(authed, "POST /v1/scan-pages/{id}/review", ownCorrecao, s.reviewScanPage)
	s.route(authed, "POST /v1/scan-pages/{id}/reprocess", ownCorrecao, s.reprocessScanPage)
	s.route(authed, "DELETE /v1/scan-pages/{id}", ownCorrecao, s.discardScanPage)

	s.route(authed, "GET /v1/fluency/access", ownLetramento, s.letramentoAccess)
	s.route(authed, "GET /v1/fluency/teachers", ownLetramento, s.letramentoTeachers)
	s.route(authed, "PUT /v1/fluency/teachers", ownLetramento, s.setLetramentoTeachers)
	s.registerLiteracyRoutes(authed)
	s.registerFluencyRoutes(authed)

	s.route(authed, "GET /v1/reports/summary", ownPaineis, s.reportSummary)
	s.route(authed, "GET /v1/analytics", ownPaineis, s.getAnalytics)
	// Diagnóstico e intervenções são do Gestão (MD-03, 09/12/2026).
	s.route(authed, "GET /v1/diagnosis", ownRadar, s.getDiagnosis)
	s.route(authed, "GET /v1/diagnosis/attention", ownRadar, s.getDiagnosisAttention)
	s.route(authed, "POST /v1/diagnosis/recovery", ownRadar, s.limitAIDeferred(usage.FeatureRecovery, s.generateRecovery))
	s.route(authed, "GET /v1/next-steps", ownProximoPasso, s.listNextSteps)
	s.route(authed, "POST /v1/next-steps/snooze", ownProximoPasso, s.snoozeNextStep)
	s.route(authed, "DELETE /v1/next-steps/snooze", ownProximoPasso, s.resumeNextStep)
	s.registerRadarRoutes(authed)
	s.route(authed, "GET /v1/interventions", ownRadar, s.listInterventions)
	s.route(authed, "POST /v1/interventions", ownRadar, s.createIntervention)
	s.route(authed, "GET /v1/interventions/pending", ownRadar, s.listPendingInterventions)
	s.route(authed, "GET /v1/interventions/pending/total", ownPaineis, s.pendingInterventionsTotal)
	s.route(authed, "GET /v1/interventions/{id}", ownRadar, s.getIntervention)
	s.route(authed, "PATCH /v1/interventions/{id}", ownRadar, s.updateIntervention)
	s.route(authed, "POST /v1/interventions/{id}/activities", ownRadar, s.linkInterventionActivity)
	s.route(authed, "DELETE /v1/interventions/{id}/activities/{assessmentId}", ownRadar, s.unlinkInterventionActivity)
	s.route(authed, "GET /v1/classes/{id}/students/{studentId}/observations", ownBase, s.listObservations)
	s.route(authed, "POST /v1/classes/{id}/students/{studentId}/observations", ownBase, s.createObservation)
	s.route(authed, "PATCH /v1/observations/{id}", ownBase, s.updateObservation)
	s.route(authed, "DELETE /v1/observations/{id}", ownBase, s.deleteObservation)
	s.route(authed, "GET /v1/privacy/catalog", ownBase, s.privacyCatalog)
	s.route(authed, "GET /v1/privacy/students/{id}/export", ownBase, s.privacyExport)
	s.route(authed, "POST /v1/privacy/students/{id}/anonymize", ownBase, s.privacyAnonymize)
	s.route(authed, "POST /v1/privacy/students/{id}/delete", ownBase, s.privacyDelete)
	// Portal dos responsáveis (F4-02): a administração configura em
	// /v1/school/guardians; o responsável lê em /v1/guardian/ (o único
	// prefixo que o token dele alcança, ver guardianGate).
	s.route(authed, "GET /v1/school/guardians", ownFamiliaBoletim, s.guardiansAdmin)
	s.route(authed, "POST /v1/school/guardians/links", ownFamiliaBoletim, s.guardiansCreateLink)
	s.route(authed, "POST /v1/school/guardians/links/{id}/revoke", ownFamiliaBoletim, s.guardiansRevokeLink)
	s.route(authed, "POST /v1/school/guardians/links/{id}/invite", ownFamiliaBoletim, s.guardiansReissueInvite)
	s.route(authed, "GET /v1/guardian/portal", ownFamiliaBoletim, s.guardianPortal)
	s.route(authed, "GET /v1/guardian/students/{id}/report-card", ownFamiliaBoletim, s.guardianReportCard)
	s.route(authed, "GET /v1/guardian/students/{id}/activities", ownFamiliaBoletim, s.guardianActivities)
	s.route(authed, "GET /v1/guardian/students/{id}/grades", ownFamiliaBoletim, s.guardianGrades)
	s.route(authed, "GET /v1/analytics/reports/{kind}", ownPaineis, s.getAnalyticsReport)
	s.route(authed, "GET /v1/analytics/reports/{kind}/pdf", ownPaineis, s.getAnalyticsReportPDF)
	s.route(authed, "GET /v1/analytics/management", ownPaineis, s.getManagement)
	s.route(authed, "GET /v1/analytics/management/pdf", ownPaineis, s.getManagementPDF)
	s.route(authed, "GET /v1/reports/bncc-coverage", ownPaineis, s.reportBNCCCoverage)
	s.route(authed, "GET /v1/library", ownBase, s.searchLibrary)
	s.route(authed, "GET /v1/ai/threads/current/messages", ownAssistente, s.denyStudents(s.listAIChatMessages))
	s.route(authed, "POST /v1/ai/threads/current/messages", ownAssistente, s.limitAIChat(s.postAIChatMessage))
	s.route(authed, "GET /v1/ai/tip", ownBase, s.aiDailyTip)
	s.route(authed, "GET /v1/home", ownBase, s.getHome)
	s.route(authed, "GET /v1/handoffs/{module}", ownBase, s.getHandoff)
	s.route(authed, "GET /v1/coordenador/home", ownBase, s.getCoordinatorHome)
	s.route(authed, "GET /v1/aluno/home", ownBase, s.getStudentHome)
	s.route(authed, "GET /v1/notifications", ownBase, s.listNotifications)
	// Franquia mensal de IA da escola: percentual para a gestão (COM-003 §6).
	s.route(authed, "GET /v1/ai-budget", ownBase, s.getAIBudget)
	s.route(authed, "PATCH /v1/notifications/{id}/read", ownBase, s.markNotificationRead)
	s.route(authed, "GET /v1/auth/me", ownBase, s.me)
	s.route(authed, "GET /v1/school-history", ownBase, s.schoolHistory)

	mux.Handle("/", s.authenticate(s.schoolCheck(s.guardianGate(authed))))
	s.rootMux, s.authedMux = mux, authed

	return s.requestID(s.recoverPanic(serverTiming(s.logRequests(s.securityHeaders(compressJSON(mux))))))
}

// limitAI protege uma rota de geração com IA: papel e limites de volume
// (por usuário e por escola, AI_SCHOOL_QUOTA). A IA não é cobrada da escola
// por ação: o custo é acompanhado pela Didax no backoffice (DIDAX-COM-001 §8).
func (s *Server) limitAI(feature usage.Feature, h http.HandlerFunc) http.HandlerFunc {
	return s.limitAIWith(feature, h)
}

// limitAIDeferred é limitAI para rotas que trocam a funcionalidade marcada
// depois de ler o pedido (plano anual, arquivos da correção).
func (s *Server) limitAIDeferred(feature usage.Feature, h http.HandlerFunc) http.HandlerFunc {
	return s.limitAIWith(feature, h)
}

func (s *Server) limitAIWith(feature usage.Feature, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor := actorFrom(r.Context())
		// Papel antes da cota: aluno e coordenação não geram conteúdo, e a
		// tentativa negada consumia a cota da escola. 200 chamadas negadas de
		// um aluno bloqueavam os professores por até 1h (A5).
		if !access.Allows(actor, access.AIGeneration, access.Manage) {
			s.writeError(w, r, lessonplan.Forbidden("geração com IA disponível apenas para professores"))
			return
		}
		// Repetição da mesma tentativa: antes da cota, para não gastar nada com ela.
		s.idempotent(w, r, actor, func(w http.ResponseWriter, r *http.Request) {
			var ok bool
			if r, ok = s.debitAI(w, r, actor, s.schoolLimiter, feature); !ok {
				return
			}
			r = withAIOrigin(r, actor, feature)
			h(w, r)
		})
	}
}

// withAIOrigin marca escola, usuário e funcionalidade no contexto: o adaptador de IA
// lê essa marca para contar cada chamada real ao modelo no painel (BO-15).
func withAIOrigin(r *http.Request, actor lessonplan.Actor, feature usage.Feature) *http.Request {
	return r.WithContext(usage.WithOrigin(r.Context(), usage.Origin{TenantID: actor.TenantID, UserID: actor.UserID, Feature: feature}))
}

// denyStudents fecha a rota para o papel aluno (SPEC-018 CR-16).
func (s *Server) denyStudents(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if lessonplan.IsStudent(actorFrom(r.Context())) {
			s.writeError(w, r, lessonplan.Forbidden("o Tuco está disponível apenas para a escola"))
			return
		}
		h(w, r)
	}
}

// limitAIChat é a cota do chat do Tuco: professores, coordenação e
// administração, na cota da escola. Aluno não usa o chat (SPEC-018 CR-16, D1).
func (s *Server) limitAIChat(h http.HandlerFunc) http.HandlerFunc {
	return s.denyStudents(func(w http.ResponseWriter, r *http.Request) {
		actor := actorFrom(r.Context())
		s.idempotent(w, r, actor, func(w http.ResponseWriter, r *http.Request) {
			var ok bool
			if r, ok = s.debitAI(w, r, actor, s.schoolLimiter, usage.FeatureChat); !ok {
				return
			}
			r = withAIOrigin(r, actor, usage.FeatureChat)
			h(w, r)
		})
	})
}

// debitAI aplica a cota por usuário, a cota compartilhada indicada e o
// limite semanal de ações (D-21). Devolve a requisição marcada para a
// devolução da ação se a resposta for de erro.
func (s *Server) debitAI(w http.ResponseWriter, r *http.Request, actor lessonplan.Actor, pool *aiLimiter, feature usage.Feature) (*http.Request, bool) {
	key := actor.TenantID + "\x00" + actor.UserID
	if s.limiter != nil && !s.limiter.Allow(key) {
		s.writeError(w, r, errRateLimited())
		return r, false
	}
	if pool != nil && !pool.Allow(actor.TenantID) {
		s.writeError(w, r, errRateLimited())
		return r, false
	}
	if !s.allowBudget(w, r, actor, feature) {
		return r, false
	}
	r, ok := s.chargeWeekly(w, r, actor, feature)
	if !ok {
		return r, false
	}
	s.log.InfoContext(r.Context(), "ia: uso",
		slog.String("tenant", actor.TenantID),
		slog.String("route", r.URL.Path),
	)
	// O contador do painel não fica aqui: ele conta chamadas reais ao modelo,
	// no adaptador de IA, e não requisições (BO-15).
	return r, true
}

func (s *Server) searchBNCC(w http.ResponseWriter, r *http.Request) {
	if s.bncc == nil {
		writeJSON(w, http.StatusOK, map[string]any{"items": []map[string]string{}})
		return
	}
	// codes=EF05MA03,EF05MA04 devolve a descrição oficial dos códigos pedidos,
	// para a tela mostrar o que cada habilidade significa ao passar o mouse.
	// Código que não existe no catálogo não volta.
	if raw := strings.TrimSpace(r.URL.Query().Get("codes")); raw != "" {
		codes := strings.Split(raw, ",")
		if len(codes) > 100 {
			s.writeError(w, r, lessonplan.Invalid("no máximo 100 códigos",
				lessonplan.FieldError{Field: "codes", Reason: "too_many"}))
			return
		}
		out := make([]map[string]string, 0, len(codes))
		seen := map[string]bool{}
		for _, code := range codes {
			skill, ok := s.bncc.Lookup(code)
			if !ok || seen[skill.Code] {
				continue
			}
			seen[skill.Code] = true
			out = append(out, map[string]string{"code": skill.Code, "description": skill.Description})
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": out})
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	subject := strings.TrimSpace(r.URL.Query().Get("subject"))
	grade := strings.TrimSpace(r.URL.Query().Get("grade"))
	stage := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("stage")))
	if stage != "" && !lessonplan.SchoolStage(stage).Valid() {
		s.writeError(w, r, lessonplan.Invalid("etapa inválida",
			lessonplan.FieldError{Field: "stage", Reason: "invalid"}))
		return
	}
	limit := 20
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 100 {
			s.writeError(w, r, lessonplan.Invalid("limite inválido",
				lessonplan.FieldError{Field: "limit", Reason: "invalid"}))
			return
		}
		limit = n
	}
	items := s.bncc.Search(bncc.Query{
		Q: q, Stage: stage, Subject: subject, Grade: grade, Limit: limit,
	})
	if items == nil {
		items = []bncc.Skill{}
	}
	// Resposta enxuta para o autocomplete do wizard.
	out := make([]map[string]string, 0, len(items))
	for _, it := range items {
		out = append(out, map[string]string{
			"code": it.Code, "description": it.Description,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

// ------------------------------------------------------------------ criação --

func (s *Server) generate(w http.ResponseWriter, r *http.Request) {
	var req generateRequest
	var files generateFiles
	if isMultipart(r) {
		var err error
		if files, err = readGenerateMultipart(w, r, &req); err != nil {
			s.writeError(w, r, err)
			return
		}
	} else if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	wiz := req.toWizard()
	wiz.BookFile, wiz.BookFileName = files.Book, files.BookName
	wiz.RefFile, wiz.RefFileName = files.Ref, files.RefName
	feature := usage.FeaturePlanGenerate
	if wiz.Kind == lessonplan.KindAnnual {
		// O gasto do plano anual aparece separado no painel (BO-15).
		feature = usage.FeaturePlanAnnual
		if o, ok := usage.OriginFrom(r.Context()); ok {
			o.Feature = feature
			r = r.WithContext(usage.WithOrigin(r.Context(), o))
		}
	}
	ctx := r.Context()
	var sse *sseWriter
	if r.URL.Query().Get("stream") == "1" {
		sse = newSSE(w)
		ctx = lessonplan.WithProgress(ctx, func(section string) {
			sse.event("progress", map[string]string{"section": section})
		})
	}
	p, err := s.svc.Generate(ctx, actorFrom(ctx), wiz)
	if sse != nil && sse.started {
		if err != nil {
			s.sseError(sse, r, err)
			return
		}
		sse.event("plan", newPlanResponse(p))
		return
	}
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, newPlanResponse(p))
}

func (s *Server) duplicate(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := s.svc.Duplicate(r.Context(), actorFrom(r.Context()), id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, newPlanResponse(p))
}

// ------------------------------------------------------------------ leitura --

func (s *Server) get(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := s.svc.Get(r.Context(), actorFrom(r.Context()), id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newPlanResponse(p))
}

func (s *Server) list(w http.ResponseWriter, r *http.Request) {
	q, err := parseQuery(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	page, err := s.svc.List(r.Context(), actorFrom(r.Context()), q)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]planResponse, 0, len(page.Items))
	for _, p := range page.Items {
		items = append(items, newPlanResponse(p))
	}
	writeJSON(w, http.StatusOK, listResponse{
		Items: items, Total: page.Total, NextCursor: page.NextCursor,
	})
}

func (s *Server) onboarding(w http.ResponseWriter, r *http.Request) {
	ob, err := s.svc.Onboarding(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, onboardingResponse{
		FirstAccess: ob.FirstAccess, OwnedPlanCount: ob.OwnedPlanCount,
	})
}

// parseQuery lê os filtros da query string — FR-19 a FR-21.
func parseQuery(r *http.Request) (lessonplan.Query, error) {
	v := r.URL.Query()

	q := lessonplan.Query{
		Subject:      v.Get("subject"),
		Grade:        v.Get("grade"),
		ClassID:      v.Get("class_id"),
		Origin:       lessonplan.Origin(v.Get("origin")),
		Kind:         lessonplan.Kind(v.Get("kind")),
		Text:         v.Get("q"),
		FavoriteOnly: v.Get("favorite") == "true",
		SharedOnly:   v.Get("shared") == "true",
	}

	if raw := v.Get("year"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return q, lessonplan.Invalid("ano inválido",
				lessonplan.FieldError{Field: "year", Reason: "not_a_number"})
		}
		q.Year = n
	}
	if raw := v.Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return q, lessonplan.Invalid("limite inválido",
				lessonplan.FieldError{Field: "limit", Reason: "not_a_number"})
		}
		q.Limit = n
	}
	for _, raw := range v["status"] {
		for _, s := range strings.Split(raw, ",") {
			if s = strings.TrimSpace(s); s != "" {
				q.Statuses = append(q.Statuses, lessonplan.Status(s))
			}
		}
	}

	cursor, err := lessonplan.DecodeCursor(v.Get("cursor"))
	if err != nil {
		return q, err
	}
	q.Cursor = cursor
	return q, nil
}

// ------------------------------------------------------------------- edição --

func (s *Server) update(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	var req updateRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := s.svc.Update(r.Context(), actorFrom(r.Context()), id, req.toInput())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newPlanResponse(p))
}

func (s *Server) favorite(value bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := planID(r)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		p, err := s.svc.SetFavorite(r.Context(), actorFrom(r.Context()), id, value)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, newPlanResponse(p))
	}
}

// ------------------------------------------------------------ ciclo de vida --

// transition é a assinatura comum das transições de estado do serviço.
type transition func(ctx context.Context, actor lessonplan.Actor, id string) (*lessonplan.Plan, error)

// lifecycle reduz a repetição dos handlers que só chamam uma transição.
func (s *Server) lifecycle(w http.ResponseWriter, r *http.Request, fn transition) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := fn(r.Context(), actorFrom(r.Context()), id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newPlanResponse(p))
}

func (s *Server) publish(w http.ResponseWriter, r *http.Request) {
	s.lifecycle(w, r, s.svc.Publish)
}

func (s *Server) approve(w http.ResponseWriter, r *http.Request) {
	s.reviewPlan(w, r, s.svc.ApproveWithReview)
}

func (s *Server) returnPlan(w http.ResponseWriter, r *http.Request) {
	s.reviewPlan(w, r, s.svc.ReturnForRevision)
}

func (s *Server) submitReview(w http.ResponseWriter, r *http.Request) {
	s.lifecycle(w, r, s.svc.SubmitForReview)
}

type reviewBody struct {
	Comment string `json:"comment"`
	DueAt   string `json:"due_at"`
}

func (s *Server) reviewPlan(w http.ResponseWriter, r *http.Request, fn func(context.Context, lessonplan.Actor, string, plans.ReviewInput) (*lessonplan.Plan, error)) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	var body reviewBody
	if err := decodeJSONIfPresent(r, &body); err != nil {
		s.writeError(w, r, err)
		return
	}
	due, err := parseDueAt(body.DueAt)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := fn(r.Context(), actorFrom(r.Context()), id, plans.ReviewInput{Comment: body.Comment, DueAt: due})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newPlanResponse(p))
}

func parseDueAt(raw string) (*time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, lessonplan.Invalid("prazo inválido", lessonplan.FieldError{Field: "due_at", Reason: "invalid"})
	}
	return &t, nil
}

func (s *Server) archive(w http.ResponseWriter, r *http.Request) {
	s.lifecycle(w, r, s.svc.Archive)
}

func (s *Server) unarchive(w http.ResponseWriter, r *http.Request) {
	s.lifecycle(w, r, s.svc.Unarchive)
}

func (s *Server) trash(w http.ResponseWriter, r *http.Request) {
	s.lifecycle(w, r, s.svc.Trash)
}

func (s *Server) restore(w http.ResponseWriter, r *http.Request) {
	s.lifecycle(w, r, s.svc.Restore)
}

// purge apaga o plano e o histórico em definitivo — FR-37.
func (s *Server) purge(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if err := s.svc.Purge(r.Context(), actorFrom(r.Context()), id); err != nil {
		s.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// emptyTrash apaga em definitivo tudo o que está na lixeira do ator — FR-37.
func (s *Server) emptyTrash(w http.ResponseWriter, r *http.Request) {
	n, err := s.svc.EmptyTrash(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"purged": n})
}

// ------------------------------------------------------------------ versões --

func (s *Server) listVersions(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	versions, err := s.svc.Versions(r.Context(), actorFrom(r.Context()), id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]versionSummary, 0, len(versions))
	for _, v := range versions {
		items = append(items, newVersionSummary(v))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) getVersion(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	number, err := pathInt(r, "number")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	v, err := s.svc.Version(r.Context(), actorFrom(r.Context()), id, number)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newVersionResponse(v))
}

func (s *Server) restoreVersion(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	number, err := pathInt(r, "number")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := s.svc.RestoreVersion(r.Context(), actorFrom(r.Context()), id, number)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newPlanResponse(p))
}

func (s *Server) diffVersions(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	from, err := queryInt(r, "from")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	to, err := queryInt(r, "to")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	diff, err := s.svc.DiffVersions(r.Context(), actorFrom(r.Context()), id, from, to)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newDiffResponse(diff))
}

// ------------------------------------------------------ compartilhamento -----

func (s *Server) share(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	var req shareRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	share, err := s.svc.Share(r.Context(), actorFrom(r.Context()), id, req.toInput())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, newShareResponses([]lessonplan.Share{*share})[0])
}

func (s *Server) unshare(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	err = s.svc.Unshare(r.Context(), actorFrom(r.Context()), id, r.PathValue("shareId"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ------------------------------------------------------------------- export --

func (s *Server) export(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	format := lessonplan.ExportFormat(r.URL.Query().Get("format"))
	out, err := s.svc.Export(r.Context(), actorFrom(r.Context()), id, format)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", out.ContentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+out.Filename+`"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(out.Body)
}

// ----------------------------------------------------------------------- IA --

func (s *Server) applyAI(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	var req aiRequest
	// O corpo é opcional: as ações delegadas não precisam de nada além da rota.
	if r.ContentLength > 0 {
		if err := decodeJSON(r, &req); err != nil {
			s.writeError(w, r, err)
			return
		}
	}

	action := lessonplan.AIAction(r.PathValue("action"))
	res, err := s.svc.ApplyAI(r.Context(), actorFrom(r.Context()), id, plans.AIInput{
		Action:          action,
		Section:         lessonplan.Section(req.Section),
		Instruction:     req.Instruction,
		ExpectedVersion: req.ExpectedVersion,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}

	// FR-33 — ação delegada devolve 202 e a semente do outro módulo.
	if res.Handoff != nil {
		writeJSON(w, http.StatusAccepted, aiHandoffBody{Handoff: newHandoffResponse(res.Handoff)})
		return
	}
	writeJSON(w, http.StatusOK, aiPlanBody{
		Plan: newPlanResponse(res.Plan), Summary: res.Summary,
	})
}

// ---------------------------------------------------------- módulos S4/S5 ---

func (s *Server) reportSummary(w http.ResponseWriter, r *http.Request) {
	if s.reports == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de relatórios indisponível", nil))
		return
	}
	result, err := s.reports.Summary(r.Context(), actorFrom(r.Context()), strings.TrimSpace(r.URL.Query().Get("class_id")))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// getAnalytics devolve os indicadores do recorte (F1-08): period vazio é o
// período atual, "2026-2" um período, "2026" o ano todo.
func (s *Server) getAnalytics(w http.ResponseWriter, r *http.Request) {
	if s.reports == nil || s.reports.Analytics() == nil {
		s.writeError(w, r, lessonplan.Internal("serviço de indicadores indisponível", nil))
		return
	}
	q := r.URL.Query()
	result, err := s.reports.Analytics().Compute(r.Context(), actorFrom(r.Context()), analyticsQuery(q))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// getAnalyticsReport devolve um dos seis relatórios (F1-12) já em tabela.
func (s *Server) getAnalyticsReport(w http.ResponseWriter, r *http.Request) {
	if s.reports == nil || s.reports.Analytics() == nil {
		s.writeError(w, r, lessonplan.Internal("serviço de indicadores indisponível", nil))
		return
	}
	result, err := s.reports.Analytics().Report(r.Context(), actorFrom(r.Context()), r.PathValue("kind"), analyticsQuery(r.URL.Query()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// getAnalyticsReportPDF exporta o relatório em PDF (F1-13), da mesma tabela.
func (s *Server) getAnalyticsReportPDF(w http.ResponseWriter, r *http.Request) {
	if s.reports == nil || s.reports.Analytics() == nil {
		s.writeError(w, r, lessonplan.Internal("serviço de indicadores indisponível", nil))
		return
	}
	out, err := s.reports.Analytics().ReportPDF(r.Context(), actorFrom(r.Context()), r.PathValue("kind"), analyticsQuery(r.URL.Query()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", out.ContentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+out.Filename+`"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(out.Body)
}

// getManagement devolve a inteligência de gestão (F4-05) do período.
func (s *Server) getManagement(w http.ResponseWriter, r *http.Request) {
	if s.reports == nil || s.reports.Analytics() == nil {
		s.writeError(w, r, lessonplan.Internal("serviço de indicadores indisponível", nil))
		return
	}
	result, err := s.reports.Analytics().Management(r.Context(), actorFrom(r.Context()), r.URL.Query().Get("period"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// getManagementPDF exporta o relatório executivo (F4-05).
func (s *Server) getManagementPDF(w http.ResponseWriter, r *http.Request) {
	if s.reports == nil || s.reports.Analytics() == nil {
		s.writeError(w, r, lessonplan.Internal("serviço de indicadores indisponível", nil))
		return
	}
	period := r.URL.Query().Get("period")
	if period == "" {
		// O período padrão do efeito é o ano; aqui vale o do relatório.
		m, err := s.reports.Analytics().Management(r.Context(), actorFrom(r.Context()), "")
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		period = m.Period.ID
	}
	extra := []appanalytics.ExecutiveSection{}
	if sc, ok := s.sessionSchool(r, actorFrom(r.Context()).TenantID); s.interventions != nil && (!ok || sc.HasModule(school.ModuleRadar)) {
		// Quem não vê intervenções recebe o relatório sem a seção.
		if e, err := s.interventions.Effect(r.Context(), actorFrom(r.Context()), appinterventions.EffectFilter{Period: period}); err == nil {
			extra = append(extra, e.Section())
		} else if lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
			s.writeError(w, r, err)
			return
		}
	}
	out, err := s.reports.Analytics().ExecutivePDF(r.Context(), actorFrom(r.Context()), period, extra...)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", out.ContentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+out.Filename+`"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(out.Body)
}

// getDiagnosis devolve o diagnóstico por habilidade do recorte (F2-02):
// period vazio é o ano letivo atual inteiro.
func (s *Server) getDiagnosis(w http.ResponseWriter, r *http.Request) {
	if s.reports == nil || s.reports.Analytics() == nil {
		s.writeError(w, r, lessonplan.Internal("serviço de indicadores indisponível", nil))
		return
	}
	q := r.URL.Query()
	result, err := s.reports.Analytics().Diagnose(r.Context(), actorFrom(r.Context()), appanalytics.DiagnosisQuery{
		Period: q.Get("period"), ClassID: q.Get("class_id"), Subject: q.Get("subject"),
		StudentID: q.Get("student_id"), SkillCode: q.Get("skill"),
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// getDiagnosisAttention lista os alunos em atenção por habilidade (F2-04):
// status=difficulty deixa as hipóteses de fora.
func (s *Server) getDiagnosisAttention(w http.ResponseWriter, r *http.Request) {
	if s.reports == nil || s.reports.Analytics() == nil {
		s.writeError(w, r, lessonplan.Internal("serviço de indicadores indisponível", nil))
		return
	}
	q := r.URL.Query()
	status := q.Get("status")
	if status != "" && status != "difficulty" {
		s.writeError(w, r, lessonplan.Invalid("status inválido", lessonplan.FieldError{Field: "status", Reason: "enum"}))
		return
	}
	result, err := s.reports.Analytics().Attention(r.Context(), actorFrom(r.Context()), appanalytics.AttentionQuery{
		DiagnosisQuery: appanalytics.DiagnosisQuery{Period: q.Get("period"), ClassID: q.Get("class_id"), Subject: q.Get("subject"), SkillCode: q.Get("skill")},
		OnlyDifficulty: status == "difficulty",
		Roster:         q.Get("roster") == "1",
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func analyticsQuery(q url.Values) appanalytics.Query {
	return appanalytics.Query{
		Period: q.Get("period"), ClassID: q.Get("class_id"), Subject: q.Get("subject"), Grade: q.Get("grade"),
		TeacherID: q.Get("teacher_id"), StudentID: q.Get("student_id"), AssessmentID: q.Get("assessment_id"),
		Compare: q.Get("compare"),
	}
}

// assessmentSkillResults devolve o resultado da avaliação por habilidade
// BNCC (F1-14); class_id opcional restringe a uma turma.
func (s *Server) assessmentSkillResults(w http.ResponseWriter, r *http.Request) {
	if s.reports == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de relatórios indisponível", nil))
		return
	}
	result, err := s.reports.AssessmentSkills(r.Context(), actorFrom(r.Context()), r.PathValue("id"), r.URL.Query().Get("class_id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) reportBNCCCoverage(w http.ResponseWriter, r *http.Request) {
	if s.reports == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de relatórios indisponível", nil))
		return
	}
	now := time.Now().UTC()
	year, bimester := currentBimester(now)
	if raw := strings.TrimSpace(r.URL.Query().Get("year")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			s.writeError(w, r, lessonplan.Invalid("ano inválido", lessonplan.FieldError{Field: "year", Reason: "not_a_number"}))
			return
		}
		year = n
	}
	if raw := strings.TrimSpace(r.URL.Query().Get("bimester")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			s.writeError(w, r, lessonplan.Invalid("bimestre inválido", lessonplan.FieldError{Field: "bimester", Reason: "not_a_number"}))
			return
		}
		bimester = n
	}
	result, err := s.reports.Coverage(r.Context(), actorFrom(r.Context()), strings.TrimSpace(r.URL.Query().Get("class_id")), year, bimester)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func currentBimester(now time.Time) (year, bimester int) {
	year = now.Year()
	switch now.Month() {
	case time.February, time.March, time.April:
		return year, 1
	case time.May, time.June, time.July:
		return year, 2
	case time.August, time.September, time.October:
		return year, 3
	case time.November, time.December:
		return year, 4
	default:
		return year - 1, 4
	}
}

func (s *Server) searchLibrary(w http.ResponseWriter, r *http.Request) {
	if s.library == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de biblioteca indisponível", nil))
		return
	}
	limit := 0
	if raw := r.URL.Query().Get("limit"); raw != "" {
		var err error
		limit, err = strconv.Atoi(raw)
		if err != nil {
			s.writeError(w, r, lessonplan.Invalid("limite inválido", lessonplan.FieldError{Field: "limit", Reason: "not_a_number"}))
			return
		}
	}
	items, err := s.library.Search(r.Context(), actorFrom(r.Context()), library.LibraryQuery{
		Type: r.URL.Query().Get("type"), Text: r.URL.Query().Get("q"),
		Subject: r.URL.Query().Get("subject"), Grade: r.URL.Query().Get("grade"), Limit: limit,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) listAIChatMessages(w http.ResponseWriter, r *http.Request) {
	if s.aichat == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de IA indisponível", nil))
		return
	}
	thread, err := s.aichat.ListMessages(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, thread)
}

func (s *Server) postAIChatMessage(w http.ResponseWriter, r *http.Request) {
	if s.aichat == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de IA indisponível", nil))
		return
	}
	var request struct {
		Content string `json:"content"`
		// PlanID: plano aberto no editor; o Tuco responde sabendo dele (P3.4).
		PlanID string `json:"plan_id"`
	}
	if err := decodeJSON(r, &request); err != nil {
		s.writeError(w, r, err)
		return
	}
	thread, err := s.aichat.PostMessageWith(r.Context(), actorFrom(r.Context()), request.Content,
		aichat.MessageOptions{PlanID: request.PlanID})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, thread)
}

func (s *Server) aiDailyTip(w http.ResponseWriter, r *http.Request) {
	if s.aichat == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de IA indisponível", nil))
		return
	}
	tip, err := s.aichat.DailyTip(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, tip)
}

func (s *Server) getHome(w http.ResponseWriter, r *http.Request) {
	if s.home == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de início indisponível", nil))
		return
	}
	result, err := s.home.GetHome(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) getCoordinatorHome(w http.ResponseWriter, r *http.Request) {
	if s.home == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de início indisponível", nil))
		return
	}
	result, err := s.home.GetCoordinatorHome(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) getStudentHome(w http.ResponseWriter, r *http.Request) {
	if s.home == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de início indisponível", nil))
		return
	}
	result, err := s.home.GetStudentHome(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) listNotifications(w http.ResponseWriter, r *http.Request) {
	if s.notifications == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de notificações indisponível", nil))
		return
	}
	items, err := s.notifications.List(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) markNotificationRead(w http.ResponseWriter, r *http.Request) {
	if s.notifications == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de notificações indisponível", nil))
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	if err := s.notifications.MarkRead(r.Context(), actorFrom(r.Context()), id); err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) getHandoff(w http.ResponseWriter, r *http.Request) {
	if s.svc == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de planos indisponível", nil))
		return
	}
	h, err := s.svc.GetHandoff(r.Context(), actorFrom(r.Context()), strings.TrimSpace(r.PathValue("module")))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newHandoffResponse(h))
}

// ---------------------------------------------------------------- auxiliares --

func pathInt(r *http.Request, name string) (int, error) {
	raw := r.PathValue(name)
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, lessonplan.Invalid(name+" inválido",
			lessonplan.FieldError{Field: name, Reason: "not_a_number"})
	}
	return n, nil
}

func queryInt(r *http.Request, name string) (int, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return 0, lessonplan.Invalid(name+" é obrigatório",
			lessonplan.FieldError{Field: name, Reason: "required"})
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, lessonplan.Invalid(name+" inválido",
			lessonplan.FieldError{Field: name, Reason: "not_a_number"})
	}
	return n, nil
}

// ------------------------------------------------------------- middlewares ---

// logRequests registra método, rota, status e duração.
func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		tr := &reqTrace{}
		r = r.WithContext(context.WithValue(r.Context(), reqTraceKey{}, tr))
		next.ServeHTTP(rec, r)
		if rec.status >= 400 && rec.status < 500 {
			s.countClientError(r, rec, tr)
		}
		cmds, dbDur, dbBytes := dbstats.From(r.Context()).Totals()
		s.log.InfoContext(r.Context(), "http",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", rec.status),
			slog.Duration("duration", time.Since(start)),
			// Idas ao banco da requisição: com o Atlas longe da API, é o que
			// mais pesa no tempo de resposta.
			slog.Int("db_cmds", cmds), slog.Duration("db_duration", dbDur), slog.Int64("db_kb", dbBytes/1024))
	})
}

// recoverPanic evita que um pânico num handler derrube o processo inteiro e deixe
// o professor sem API.
func (s *Server) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				s.log.ErrorContext(r.Context(), "pânico no handler",
					slog.String("path", r.URL.Path), slog.Any("panic", v))
				s.recordFailure(r, http.StatusInternalServerError, "panic", panicMessage(v), nil, trimmedStack())
				writeJSON(w, http.StatusInternalServerError, errorBody{Error: errorPayload{
					Code: string(lessonplan.CodeInternal), Message: "erro interno", Retryable: true,
					RequestID: reqid.FromContext(r.Context()),
				}})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status  int
	written bool
	// head guarda o começo do corpo das respostas 4xx, de onde sai o código
	// do erro para a contagem do backoffice (F0-07).
	head []byte
}

func (r *statusRecorder) WriteHeader(status int) {
	if !r.written {
		r.status = status
		r.written = true
	}
	r.ResponseWriter.WriteHeader(status)
}

// Unwrap deixa http.ResponseController chegar ao writer real (Flush do SSE).
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func (r *statusRecorder) Write(b []byte) (int, error) {
	r.written = true
	if r.status >= 400 && r.status < 500 && len(r.head) < maxErrorHead {
		r.head = append(r.head, b[:min(len(b), maxErrorHead-len(r.head))]...)
	}
	return r.ResponseWriter.Write(b)
}
