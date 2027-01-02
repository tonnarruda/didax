// Comando api sobe a API do módulo Plano de Aula.
package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/ai/anthropicllm"
	"github.com/tonnarruda/didax/backend/internal/adapters/ai/llm"
	"github.com/tonnarruda/didax/backend/internal/adapters/analytics"
	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/adapters/localstore"
	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/adapters/objectstore"
	"github.com/tonnarruda/didax/backend/internal/app/aibudget"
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
	appletramento "github.com/tonnarruda/didax/backend/internal/app/letramento"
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
	appscans "github.com/tonnarruda/didax/backend/internal/app/scans"
	appsettings "github.com/tonnarruda/didax/backend/internal/app/settings"
	"github.com/tonnarruda/didax/backend/internal/app/skilllinks"
	"github.com/tonnarruda/didax/backend/internal/app/terms"
	"github.com/tonnarruda/didax/backend/internal/config"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/blobcrypt"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/reqid"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func main() {
	if err := run(); err != nil {
		// Sem logger garantido neste ponto: escrevemos direto no stderr.
		fmt.Fprintln(os.Stderr, "erro fatal:", err)
		os.Exit(1)
	}
}

func run() error {
	rootCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return runWithContext(rootCtx)
}

func runWithContext(rootCtx context.Context) error {
	// .env local (raiz do repo ou backend/) — não sobrescreve o ambiente já exportado.
	_ = config.LoadDotEnv(".env", "../.env")

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// request_id em toda linha de log feita com o contexto da requisição (F0-07).
	log := slog.New(reqid.NewLogHandler(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel})))
	slog.SetDefault(log)

	clock := sys.NewClock()
	ids := sys.NewIDGen()

	repo, closeRepo, err := buildRepository(rootCtx, cfg, log)
	if err != nil {
		return err
	}
	defer closeRepo()

	// Observabilidade no backoffice, sem ferramenta externa (F0-07): falhas
	// 5xx e pânicos gravados em segundo plano, saúde do banco no healthz.
	var opsRecorder *appops.Recorder
	var opsSvc *appops.Service
	var ping func(context.Context) error
	if store, ok := repo.(ports.OpsStore); ok {
		opsRecorder = appops.NewRecorder(store, log)
		defer opsRecorder.Close() // roda antes do closeRepo: grava a fila com o banco ainda aberto
		if p, ok := repo.(interface{ Ping(context.Context) error }); ok {
			ping = p.Ping
		}
		opsSvc = appops.NewService(store, opsRecorder, ping, clock.Now(), clock.Now)
		if sl, ok := repo.(appops.SchoolLookup); ok {
			opsSvc.WithSchools(sl) // nome da escola nas ocorrências
		}
	}

	contentAI, err := buildAI(cfg, log)
	if err != nil {
		return err
	}
	// Painel do backoffice: cada chamada real ao modelo, por escola,
	// funcionalidade e modelo (BO-15).
	// Franquia mensal de IA da escola (DIDAX-COM-003 §6): cada chamada fora do
	// Letramento desconta do mês; acabou, a IA da escola para. O câmbio vem
	// do cadastro do backoffice (ligado mais abaixo).
	var budgetFXSource func(context.Context) (int64, error)
	var budgetSvc *aibudget.Service
	if st, ok := repo.(ports.AIBudgetStore); ok {
		budgetSvc = aibudget.New(st, clock, func(ctx context.Context) (int64, error) {
			if budgetFXSource == nil {
				return aibudget.DefaultBRLPerUSDCents, nil
			}
			return budgetFXSource(ctx)
		}, log)
	}
	if rec, ok := repo.(ports.AIUsageRecorder); ok {
		if c, ok := contentAI.(*ai.Engine); ok {
			if budgetSvc != nil {
				rec = budgetSvc.Recorder(rec)
			}
			c.SetUsageRecorder(rec, log)
		}
	}
	// Calibração dos prompts do Letramento: chamadas gravadas em disco.
	if c, ok := contentAI.(*ai.Engine); ok && cfg.AIDebugDir != "" {
		if err := c.SetDebugDir(cfg.AIDebugDir); err != nil {
			return err
		}
		log.Warn("ia: depuração ligada; chamadas do Letramento gravadas com texto de aluno", slog.String("pasta", cfg.AIDebugDir))
	}

	bnccCatalog, err := loadBNCC(log)
	if err != nil {
		return err
	}
	// O Tuco consulta o catálogo oficial antes de citar habilidade.
	if c, ok := contentAI.(*ai.Engine); ok && bnccCatalog.Len() > 0 {
		c.SetBNCC(bnccCatalog)
	}

	if mr, ok := repo.(*mongoadapter.Repo); ok {
		seedCtx, seedCancel := context.WithTimeout(rootCtx, 60*time.Second)
		n, seedErr := mr.SeedBNCC(seedCtx, bnccCatalog.Items())
		seedCancel()
		if seedErr != nil {
			return fmt.Errorf("seed bncc: %w", seedErr)
		}
		if n > 0 {
			log.Info("bncc seedada no mongodb",
				slog.Int("escritas", n),
				slog.Int("total", bnccCatalog.Len()))
		} else {
			log.Info("bncc já presente no mongodb", slog.Int("total", bnccCatalog.Len()))
		}
	}

	opts := plans.Options{TrashTTL: cfg.TrashTTL, Logger: log}
	if h, ok := repo.(ports.HandoffRepository); ok {
		opts.Handoffs = h
	}
	svc := plans.New(repo, contentAI, analytics.NewLogger(log), clock, ids, opts)
	classRepo, ok := repo.(ports.ClassRepository)
	if !ok {
		return fmt.Errorf("repositório sem suporte a turmas")
	}
	classesSvc := classes.New(classRepo, clock, ids, log)
	settingsRepo, ok := repo.(ports.SettingsRepository)
	if !ok {
		return fmt.Errorf("repositório sem suporte a configurações")
	}
	calendarRepo, ok := repo.(ports.CalendarRepository)
	if !ok {
		return fmt.Errorf("repositório sem suporte a calendário")
	}
	avatarRepo, ok := repo.(ports.AvatarRepository)
	if !ok {
		return fmt.Errorf("repositório sem suporte a foto de perfil")
	}
	settingsSvc := appsettings.New(settingsRepo, clock).WithAvatars(avatarRepo)
	calendarSvc := calendar.New(calendarRepo, clock, ids)
	svc.SetSchedule(calendarRepo, classRepo) // aulas agendadas do plano (P1.1)
	if bnccCatalog != nil && bnccCatalog.Len() > 0 {
		svc.SetCatalog(bnccCatalog) // códigos BNCC da IA conferidos no catálogo (P2.5)
	}
	questionRepo, ok := repo.(ports.QuestionRepository)
	if !ok {
		return fmt.Errorf("repositório sem suporte a questões")
	}
	assessmentRepo, ok := repo.(ports.AssessmentRepository)
	if !ok {
		return fmt.Errorf("repositório sem suporte a avaliações")
	}
	questionsSvc := questions.New(questionRepo, contentAI, clock, ids)
	// A prova pode ser gerada a partir de planos de aula: lidos com as regras
	// de acesso dos planos (os do professor e os compartilhados com ele).
	assessmentsSvc := assessments.New(assessmentRepo, contentAI, clock, ids, classRepo).WithPlans(svc)
	if bnccCatalog != nil && bnccCatalog.Len() > 0 {
		// Códigos BNCC de questões e avaliações conferidos no catálogo (F1-15).
		questionsSvc.SetCatalog(bnccCatalog)
		assessmentsSvc.SetCatalog(bnccCatalog)
	}
	quizRepo, ok := repo.(ports.QuizRepository)
	if !ok {
		return fmt.Errorf("repositório sem suporte a quizzes")
	}
	quizzesSvc := quizzes.New(quizRepo, questionRepo, clock, ids)
	// Geração e edição do quiz (SPEC-020 QZ-06, QZ-07). Provedor sem suporte
	// derruba a subida, em vez de deixar o botão "Gerar com IA" falhando.
	quizAI, ok := contentAI.(ports.QuizAI)
	if !ok {
		return fmt.Errorf("provedor de IA sem suporte a quiz")
	}
	quizzesSvc.WithAI(quizAI)
	if bnccCatalog != nil && bnccCatalog.Len() > 0 {
		quizzesSvc.SetCatalog(bnccCatalog)
	}
	liveRepo, ok := repo.(ports.LiveRepository)
	if !ok {
		return fmt.Errorf("repositório sem suporte a quiz ao vivo")
	}
	// Cada pergunta fecha sozinha no prazo (QZ-24); o stream do telão cobre
	// o timer perdido num reinício.
	liveSvc := applive.New(liveRepo, quizRepo, classRepo, clock, ids, applive.NewBroker()).
		WithLogger(log).
		WithScheduler(func(d time.Duration, f func()) { time.AfterFunc(d, f) })
	materialRepo, ok := repo.(ports.MaterialRepository)
	if !ok {
		return fmt.Errorf("repositório sem suporte a materiais")
	}
	correctionRepo, ok := repo.(ports.CorrectionRepository)
	if !ok {
		return fmt.Errorf("repositório sem suporte a correções")
	}
	// Prova com envio não pode mudar questão, gabarito nem pontos (A7).
	assessmentsSvc.WithSubmissions(correctionRepo)
	materialsSvc := materials.New(materialRepo, contentAI, clock, ids).WithClasses(classRepo).WithPlans(repo)
	scanStore, err := newBlobStore(cfg, "correction-scans", "data/correction-scans")
	if err != nil {
		return fmt.Errorf("storage de scans de correção: %w", err)
	}
	correctionsSvc := corrections.New(correctionRepo, contentAI, clock, ids, assessmentRepo, classRepo, scanStore)
	termRepo, ok := repo.(ports.TermRepository)
	if !ok {
		return fmt.Errorf("repositório sem suporte a ano letivo")
	}
	termsSvc := terms.New(termRepo, assessmentRepo, clock)
	svc.SetTerms(termsSvc) // plano anual usa os períodos do calendário (FR-44)
	// Toda avaliação nasce num período letivo (SPEC-017 BL-03).
	assessmentsSvc.WithPeriods(termsSvc)
	gradebookRepo, ok := repo.(ports.GradebookRepository)
	if !ok {
		return fmt.Errorf("repositório sem suporte a boletim")
	}
	gradebookSvc := gradebook.New(classesSvc, assessmentRepo, correctionRepo, termsSvc, gradebookRepo, clock)
	// Período fechado congela nota, avaliação e chamada (SPEC-017 BL-07).
	correctionsSvc.WithGradeLock(gradebookSvc)
	assessmentsSvc.WithChangeLock(gradebookSvc)
	classesSvc.WithAttendanceLock(gradebookSvc)
	if rn, ok := repo.(ports.ClassSubjectRenamer); ok {
		classesSvc.WithSubjectRenamer(rn) // histórico segue a disciplina renomeada (F1-02)
	}
	// Histórico de alterações da escola (F0-06): nota, publicação de
	// avaliação, fechamento de período e calendário.
	var historySvc *appaudit.Service
	if al, ok := repo.(ports.SchoolAuditLog); ok {
		historySvc = appaudit.New(al, clock, ids, log)
		correctionsSvc.WithAudit(historySvc)
		assessmentsSvc.WithAudit(historySvc)
		termsSvc.WithAudit(historySvc)
		gradebookSvc.WithAudit(historySvc)
		classesSvc.WithAudit(historySvc)
	}
	// Folha de respostas com QR (SPEC-021): lida por um worker na própria API.
	scansSvc, err := buildScans(rootCtx, cfg, repo, assessmentRepo, classRepo, scanStore, correctionsSvc, clock, ids, log)
	if err != nil {
		return err
	}
	reportsSvc := reports.New(correctionRepo, assessmentRepo, classRepo).WithClock(clock.Now)
	// Serviço único de indicadores (F1-08): dashboards, relatórios e PDF.
	scoreReader, ok := repo.(ports.ScoreReader)
	if !ok {
		return fmt.Errorf("repositório sem suporte a indicadores")
	}
	analyticsSvc := appanalytics.New(classRepo, assessmentRepo, scoreReader, termsSvc).
		WithClock(clock.Now).WithTeacherNames(classesSvc.TeacherNames)
	// Diagnóstico por habilidade (F2-02), lido das correções (F2-01).
	if fr, ok := repo.(ports.SkillFactReader); ok {
		analyticsSvc.WithSkillFacts(fr)
	}
	if historySvc != nil {
		analyticsSvc.WithAudit(historySvc) // relatório executivo no histórico (F4-05)
	}
	reportsSvc.WithAnalytics(analyticsSvc)
	// Radar: habilidades trabalhadas em aula, investigações e pré-requisitos.
	analyticsSvc.WithWorkedSkills(reportsSvc.WorkedSkills)
	investigationRepo, _ := repo.(ports.InvestigationRepository)
	skillLinkRepo, _ := repo.(ports.SkillLinkRepository)
	if investigationRepo != nil {
		analyticsSvc.WithInvestigations(investigationRepo)
	}
	if skillLinkRepo != nil {
		analyticsSvc.WithSkillLinks(skillLinkRepo)
	}
	if bnccCatalog != nil && bnccCatalog.Len() > 0 {
		reportsSvc.WithCatalog(bnccCatalog) // descrição oficial no resultado por habilidade (F1-14)
		analyticsSvc.WithCatalog(bnccCatalog)
	}
	librarySvc := library.New(repo, assessmentRepo, materialRepo)
	chatRepo, ok := repo.(ports.AIChatRepository)
	if !ok {
		return fmt.Errorf("repositório sem suporte a conversa de IA")
	}
	aichatSvc := aichat.New(chatRepo, calendarSvc, contentAI, clock, ids).WithPlans(svc) // P3.4
	if bnccCatalog != nil && bnccCatalog.Len() > 0 {
		aichatSvc.SetCatalog(bnccCatalog) // descrição BNCC do chat sempre a oficial
	}
	homeSvc := home.New(repo, assessmentRepo, materialRepo, classRepo, correctionRepo, calendarSvc, reportsSvc, aichatSvc, settingsSvc, clock)
	// B6: as preferências de notificação do usuário passam a valer.
	notificationsSvc := notifications.New(calendarSvc, correctionRepo, repo, clock).WithPreferences(settingsSvc)
	if budgetSvc != nil {
		notificationsSvc.WithAIBudget(budgetSvc)
		if scansSvc != nil {
			scansSvc.WithAIBudget(func(ctx context.Context, tenantID string) bool {
				_, ok, _ := budgetSvc.Allow(ctx, tenantID)
				return ok
			})
		}
	}

	userDir, ok := repo.(ports.UserDirectory)
	if !ok {
		return fmt.Errorf("repositório sem suporte a diretório de usuários")
	}
	// O nome de exibição padrão é o cadastrado no backoffice.
	settingsSvc.WithUsers(userDir)
	// Banco de questões por disciplina: o professor vê as questões da escola
	// nas disciplinas que dá, e importa no quiz pela mesma regra.
	questionsSvc.WithSubjectSharing(classRepo, userDir)
	quizzesSvc.WithQuestionAccess(questionsSvc)
	// Diretório de usuários: professores, coordenadores e a conta do aluno
	// (SPEC-025: a conta usa o ID do cadastro do aluno, sem vínculo por e-mail).
	classesSvc.WithDirectory(userDir)
	sessionStore, ok := repo.(ports.SessionStore)
	if !ok {
		return fmt.Errorf("repositório sem suporte a sessões")
	}
	inviteStore, ok := repo.(ports.InviteStore)
	if !ok {
		return fmt.Errorf("repositório sem suporte a convites")
	}
	schoolRepo, ok := repo.(ports.SchoolRepository)
	if !ok {
		return fmt.Errorf("repositório sem suporte a escolas")
	}
	svc.SetSchools(schoolRepo) // exportação do plano identifica a escola
	// Letramento por professor: a escola escolhe quem tem o módulo.
	letramentoSvc := appletramento.New(schoolRepo, userDir, classRepo, clock)
	if historySvc != nil {
		letramentoSvc.WithAudit(historySvc)
	}
	// Letramento · Produção Textual (SPEC-023). As rubricas DIDAX são semeadas
	// na subida (idempotente); falha na semeadura não derruba a API.
	var literacySvc *appliteracy.Service
	// Fotos das redações manuscritas (SPEC-023 MS-02), cifradas como as outras.
	handwritingStore, err := newBlobStore(cfg, "literacy-handwriting", "data/literacy-handwriting")
	if err != nil {
		return fmt.Errorf("storage de manuscritos do Letramento: %w", err)
	}
	literacyAI, ok := contentAI.(ports.LiteracyAI)
	if !ok {
		return fmt.Errorf("provedor de IA sem suporte ao Letramento")
	}
	var litCatalog ports.SkillCatalog
	if bnccCatalog != nil && bnccCatalog.Len() > 0 {
		litCatalog = bnccCatalog
	}
	if litRepo, ok := repo.(interface {
		ports.LiteracyRubricRepository
		ports.LiteracyPromptRepository
		ports.LiteracyActivityRepository
		ports.LiteracySubmissionRepository
		ports.LiteracyJobRepository
		ports.LiteracyResultRepository
		ports.LiteracyTopicRepository
		ports.LiteracyInterventionRepository
	}); ok {
		litNotify, _ := repo.(ports.NotificationStore)
		var litAudit ports.AuditRecorder
		if historySvc != nil {
			litAudit = historySvc
		}
		literacySvc = appliteracy.New(appliteracy.Deps{Rubrics: litRepo, Prompts: litRepo, Activities: litRepo, Classes: classRepo,
			Notifications: litNotify, Submissions: litRepo, Jobs: litRepo, Results: litRepo, Audit: litAudit, Blobs: handwritingStore, Topics: litRepo,
			Interventions: litRepo,
			AI:            literacyAI, Catalog: litCatalog, Clock: clock})
		if err := literacySvc.SeedDefaults(rootCtx); err != nil {
			log.Error("letramento: semear rubricas DIDAX", "erro", err)
		}
	}
	var fluencySvc *appfluency.Service
	var readingFiles ports.BlobStorage // áudio da Fluência, para a anonimização
	if fluRepo, ok := repo.(ports.FluencyRepository); ok {
		fluStore, err := newBlobStore(cfg, "fluency-audio", "data/fluency-audio")
		if err != nil {
			return fmt.Errorf("storage de áudio da Fluência Leitora: %w", err)
		}
		readingFiles = fluStore
		analyzer := fluencyAnalyzer(cfg, log)
		fluencySvc = appfluency.New(appfluency.Deps{
			Repo: fluRepo, Blobs: fluStore, Analyzer: analyzer,
			Clock: clock, IDs: ids, Classes: appfluency.ClassesFrom(classRepo),
		})
		if materialAI, ok := contentAI.(ports.FluencyMaterialAI); ok {
			fluencySvc.SetMaterialAI(materialAI)
		}
		fluencySvc.SetAIEnabled(cfg.FluencyAIEnabled)
		fluencySvc.SetCreditBudget(cfg.FluencyCreditBudget)
		classBudget := cfg.FluencyClassCreditBudget
		if classBudget <= 0 {
			classBudget = cfg.FluencyCreditBudget
		}
		fluencySvc.SetClassCreditBudget(classBudget)
		fluencySvc.SetAutoConsolidateDays(cfg.FluencyAutoConsolidateDays)
		fluencySvc.SetUploadSecret(cfg.FluencyUploadSecret)
		fluencySvc.SetBlockCoordinatorAudio(cfg.FluencyBlockCoordAudio)
		ttlDays := cfg.FluencyAudioTTLDays
		if ttlDays <= 0 {
			ttlDays = 90
		}
		fluencySvc.SetTTL(time.Duration(ttlDays) * 24 * time.Hour)
		if notes, ok := repo.(ports.NotificationStore); ok {
			fluencySvc.SetNotifications(notes)
		}
		fluencySvc.SetOperators(appfluency.OperatorsFrom(userDir))
	}
	// Módulos por escola (SPEC-022 MD-04): escola anterior ganha todos os
	// módulos gravados. Falha não derruba a API: lista ausente já vale "todos".
	if bf, ok := repo.(ports.SchoolModulesBackfill); ok {
		auditLog, _ := repo.(ports.AuditLog)
		migrated, err := backoffice.MigrateSchoolModules(rootCtx, bf, auditLog, clock, ids)
		switch {
		case err != nil:
			log.Error("migração de módulos por escola falhou", slog.Any("err", err), slog.Int("migradas", len(migrated)))
		case len(migrated) > 0:
			log.Info("módulos por escola migrados", slog.Int("escolas", len(migrated)), slog.Any("ids", migrated))
		}
	}
	// Engajamento, Portal dos responsáveis e Vida escolar viraram um módulo
	// só, o Gestão (dez/2026). A leitura já traduz; isto regrava o banco.
	if lg, ok := repo.(ports.SchoolModulesLegacy); ok {
		auditLog, _ := repo.(ports.AuditLog)
		migrated, err := backoffice.MigrateLegacyModules(rootCtx, lg, auditLog, clock, ids)
		switch {
		case err != nil:
			log.Error("unificação dos módulos no Gestão falhou", slog.Any("err", err), slog.Int("migradas", len(migrated)))
		case len(migrated) > 0:
			log.Info("módulos convertidos em recursos (DIDAX-COM-004)", slog.Int("escolas", len(migrated)), slog.Any("ids", migrated))
		}
	}
	// Pacotes de correções do Letramento (DIDAX-COM-002): a correção de
	// produção textual consome do pacote da escola. O resto da IA não é
	// cobrado por ação: o custo é acompanhado no backoffice.
	packStore, ok := repo.(ports.CorrectionPackStore)
	if !ok {
		return fmt.Errorf("repositório sem suporte a pacotes de correções")
	}
	packsSvc := correctionpacks.New(packStore, clock, ids)
	if literacySvc != nil {
		literacySvc.WithPacks(packsSvc)
	}
	// Correção de discursiva por questão (P3): IA por lote, cache de
	// resultado da escola e correção em segundo plano pela fila de lote.
	if batchAI, ok := contentAI.(ports.OpenBatchAI); ok {
		if c, ok := contentAI.(*ai.Engine); ok && cfg.OpenBatchModel != "" {
			c.WithOpenBatchModel(cfg.OpenBatchModel)
		}
		cache, _ := repo.(ports.OpenGradeCache)
		jobs, _ := repo.(ports.OpenGradeJobRepository)
		notes, _ := repo.(ports.NotificationStore)
		correctionsSvc.WithOpenGrading(batchAI, cache, jobs, notes)
		if cache != nil {
			assessmentsSvc.WithOpenGradeCache(cache)
		}
	}
	// Página de respostas discursivas do caderno: a IA lê a letra do aluno
	// (PRD correcao-unificada, RN-U05).
	if hw, ok := contentAI.(ports.HandwritingAI); ok && scansSvc != nil {
		scansSvc.WithHandwriting(hw)
	}
	notificationsSvc.WithPacks(packsSvc)
	// Notificações gravadas e alertas novos (F4-01).
	if st, ok := repo.(ports.NotificationStore); ok {
		notificationsSvc.WithStore(st).WithAlerts(analyticsSvc, userDir, classRepo, log)
	}

	var idsvc *appidentity.Service
	var pub ed25519.PublicKey
	if cfg.AuthMode == config.AuthJWT {
		priv, err := loadJWTPrivateKey(cfg)
		if err != nil {
			return err
		}
		pub = priv.Public().(ed25519.PublicKey)
		idsvc = appidentity.New(appidentity.Deps{
			Users:    userDir,
			Sessions: sessionStore,
			Invites:  inviteStore,
			Schools:  schoolRepo,
			Signer:   appidentity.NewSigner(priv, cfg.JWTIssuer, cfg.JWTAudience, appidentity.AccessTTLDefault, clock, ids),
			Hasher:   appidentity.NewHasher(0),
			Clock:    clock,
			IDs:      ids,
		})
		if displayNames, ok := repo.(ports.DisplayNameDirectory); ok {
			idsvc.WithDisplayNames(displayNames)
		}
		// O acesso do aluno (conta pendente e convite) é dado pela gestão
		// (SPEC-025 AA), no padrão do backoffice.
		classesSvc.WithStudentAccounts(classes.IdentityAccounts(idsvc))
		if cfg.SeedDemo {
			if err := seedDemoSchool(rootCtx, schoolRepo, clock); err != nil {
				return fmt.Errorf("seed da escola demo: %w", err)
			}
			n, seedErr := idsvc.SeedDemoUsers(rootCtx, cfg.DemoPassword)
			if seedErr != nil {
				return fmt.Errorf("seed de usuários: %w", seedErr)
			}
			if n > 0 {
				log.Info("diretório de usuários seedado", slog.Int("usuarios", n))
				if err := seedDemoClasses(rootCtx, repo, clock); err != nil {
					return fmt.Errorf("seed das turmas da demo: %w", err)
				}
			}
		} else {
			log.Info("seed de demonstração desligado (AUTH_SEED_DEMO)")
		}
		// Usuário obrigatório: cadastros antigos ganham "nome.sobrenome". Falha
		// aqui não derruba a API: quem ficou sem usuário segue entrando por e-mail.
		bf, bfErr := idsvc.BackfillUsernames(rootCtx)
		switch {
		case bfErr != nil:
			log.Error("backfill de usuários falhou", slog.Any("err", bfErr), slog.Int("preenchidos", bf.Filled))
		case bf.Filled > 0 || len(bf.Skipped) > 0:
			log.Info("backfill de usuários", slog.Int("preenchidos", bf.Filled), slog.Any("sem_usuario", bf.Skipped))
		}
	}

	// Backoffice (SPEC-016): só com JWT, porque o token de operador é assinado
	// com a mesma chave Ed25519, mas com audiência própria.
	var backofficeSvc *backoffice.Service
	if idsvc != nil {
		operators, okOps := repo.(ports.OperatorRepository)
		auditLog, okAudit := repo.(ports.AuditLog)
		if !okOps || !okAudit {
			return fmt.Errorf("repositório sem suporte a operadores/auditoria")
		}
		priv, err := loadJWTPrivateKey(cfg)
		if err != nil {
			return err
		}
		// Módulos por escola (SPEC-022 MD-40): o Mongo e o memrepo implementam.
		modulesWriter, _ := repo.(ports.SchoolModulesWriter)
		notificationStore, _ := repo.(ports.NotificationStore)
		moduleCounter, _ := repo.(ports.ModuleContentCounter)
		var schoolAudit ports.AuditRecorder
		if historySvc != nil {
			schoolAudit = historySvc // convite de professor pela escola (SPEC-025 PF)
		}
		backofficeSvc = backoffice.New(backoffice.Deps{
			SchoolAudit: schoolAudit,
			Users:       userDir, Schools: schoolRepo, Classes: classRepo, Invites: inviteStore,
			Identity: idsvc, Clock: clock, IDs: ids,
			Operators: operators, Audit: auditLog, Sessions: sessionStore,
			Usage: usageReader(repo), Expiring: expiringInvites(repo), AIContent: aiContentReader(repo),
			Modules: modulesWriter, ModuleCounts: moduleCounter, LiveSessions: liveSvc,
			Notifications:   notificationStore,
			FairUse:         fairUseSettings(repo),
			Proposals:       proposalStore(repo),
			Contracts:       contractStore(repo),
			FX:              fxRateStore(repo),
			AIRoutes:        aiRouteStore(repo),
			ModelPrices:     modelPriceStore(repo),
			Records:         recordStore(repo),
			Students:        studentRepo(repo),
			Enrollments:     enrollmentRepo(repo),
			Letramento:      letramentoSvc,
			LiteracyResults: literacyResults(repo),
			Packs:           packsSvc, Topups: anthropicTopups(repo),
			AIBudget: budgetSvc,
			Auth: &backoffice.OperatorAuth{
				Signer: appidentity.NewSigner(priv, cfg.JWTIssuer, backoffice.OperatorAudience, backoffice.OperatorTokenTTL, clock, ids),
				Public: pub,
				Hasher: appidentity.NewHasher(0),
			},
		})
	}

	if backofficeSvc != nil {
		budgetFXSource = backofficeSvc.CurrentFX
		// Cadastro de câmbio (DIDAX-BACKOFFICE-001 §3.6): na primeira subida,
		// nasce com a cotação padrão, vigente a partir de hoje.
		seedCtx, cancelSeed := context.WithTimeout(context.Background(), 10*time.Second)
		if err := backofficeSvc.EnsureFXSeed(seedCtx); err != nil {
			log.Warn("câmbio: não foi possível criar a cotação inicial", slog.String("erro", err.Error()))
		}
		// Preços dos modelos (DIDAX-RF-001): na primeira subida, nascem da
		// tabela de lista do código; dali em diante, valem os do backoffice.
		if err := backofficeSvc.EnsureModelPriceSeed(seedCtx); err != nil {
			log.Warn("ia: não foi possível criar o cadastro inicial de preços", slog.String("erro", err.Error()))
		}
		// Organizações (DIDAX-BACKOFFICE-003 D-07): toda escola sem
		// organização ganha uma com o nome dela.
		if err := backofficeSvc.EnsurePlanSeed(seedCtx); err != nil {
			log.Warn("planos comerciais: não foi possível criar os planos iniciais", slog.String("erro", err.Error()))
		}
		if err := backofficeSvc.EnsurePackOfferSeed(seedCtx); err != nil {
			log.Warn("letramento: não foi possível criar o catálogo inicial de pacotes", slog.String("erro", err.Error()))
		}
		if n, err := backofficeSvc.EnsureOrganizations(seedCtx); err != nil {
			log.Warn("organizações: backfill falhou", slog.String("erro", err.Error()))
		} else if n > 0 {
			log.Info("organizações criadas para escolas existentes", slog.Int("total", n))
		}
		cancelSeed()
		if c, ok := contentAI.(*ai.Engine); ok {
			wireAIConfig(c, backofficeSvc, repo, log)
		}
		// Aviso de mensalidade em atraso no sino da direção (SPEC-026 AV).
		notificationsSvc.WithBilling(backofficeSvc, cfg.DidaxWhatsApp)
	}

	auth, err := buildAuth(cfg, clock, log, pub, idsvc)
	if err != nil {
		return err
	}

	prod := config.IsProduction()
	// Observação pedagógica sobre o aluno (F2-05): dado sensível de menor.
	var observationsSvc *appobservations.Service
	if or, ok := repo.(ports.ObservationRepository); ok {
		observationsSvc = appobservations.New(or, classRepo, clock, ids)
		if historySvc != nil {
			observationsSvc.WithAudit(historySvc)
		}
	}
	// Direitos do titular sobre dados de alunos (F4-03).
	var privacySvc *appprivacy.Service
	if ps, ok := repo.(ports.PrivacyStore); ok {
		privacySvc = appprivacy.New(ps, assessmentRepo, scanStore, clock).WithFiles(handwritingStore, readingFiles)
		if historySvc != nil {
			privacySvc.WithAudit(historySvc)
		}
		if literacySvc != nil {
			privacySvc.WithLiteracy(literacySvc) // produções do Letramento na exportação (SPEC-023 OB-04)
		}
	}
	// Intervenção pedagógica (F2-08), que a recuperação (F2-07) abre.
	var interventionsSvc *appinterventions.Service
	var recoverySvc *apprecovery.Service
	if ir, ok := repo.(ports.InterventionRepository); ok {
		interventionsSvc = appinterventions.New(ir, classRepo, assessmentRepo, analyticsSvc, clock, ids).
			WithSubmissions(correctionRepo).WithTeacherNames(classesSvc.TeacherNames)
		if historySvc != nil {
			interventionsSvc.WithAudit(historySvc)
		}
		// Antes e depois (F2-09): as notas por habilidade das atividades.
		if fr, ok := repo.(ports.SkillFactReader); ok {
			interventionsSvc.WithFacts(fr)
		}
		interventionsSvc.WithNotifier(notificationsSvc)
		// Passos adiados pelo professor (F-03).
		if sr, ok := repo.(ports.NextStepSnoozeRepository); ok {
			interventionsSvc.WithSnoozes(sr)
		}
		if investigationRepo != nil {
			interventionsSvc.WithInvestigations(investigationRepo)
		}
		if bnccCatalog != nil && bnccCatalog.Len() > 0 {
			interventionsSvc.WithCatalog(bnccCatalog)
		}
		if sr, ok := repo.(ports.InterventionSuggestionRepository); ok {
			planAI, _ := contentAI.(ports.InterventionAI)
			interventionsSvc.WithSuggestions(sr, planAI)
		}
		recoverySvc = apprecovery.New(interventionsSvc, assessmentsSvc)
		if bnccCatalog != nil && bnccCatalog.Len() > 0 {
			recoverySvc.WithCatalog(bnccCatalog)
		}
	}
	// Radar: investigação adaptativa (R3) e pré-requisitos entre habilidades (R2).
	var investigationsSvc *appinvestigations.Service
	if investigationRepo != nil {
		investigationsSvc = appinvestigations.New(investigationRepo, classRepo, questionsSvc, clock, ids)
		if skillLinkRepo != nil {
			investigationsSvc.WithSkillLinks(skillLinkRepo)
		}
		if fr, ok := repo.(ports.SkillFactReader); ok {
			investigationsSvc.WithFacts(fr)
		}
		if bnccCatalog != nil && bnccCatalog.Len() > 0 {
			investigationsSvc.WithCatalog(bnccCatalog)
		}
		if interventionsSvc != nil {
			investigationsSvc.WithInterventions(interventionsSvc)
		}
		if idsvc != nil {
			investigationsSvc.WithStudentAccess(classesSvc.StudentsWhoEnter)
		}
		if historySvc != nil {
			investigationsSvc.WithAudit(historySvc)
		}
	}
	var skillLinksSvc *skilllinks.Service
	if skillLinkRepo != nil && bnccCatalog != nil && bnccCatalog.Len() > 0 {
		linkAI, _ := contentAI.(ports.SkillLinkAI)
		skillLinksSvc = skilllinks.New(skillLinkRepo, bnccCatalog, linkAI, clock)
		seedCtx, cancelLinks := context.WithTimeout(rootCtx, 30*time.Second)
		n, err := skillLinksSvc.Seed(seedCtx)
		cancelLinks()
		if err != nil {
			return err
		}
		if n > 0 {
			log.Info("pré-requisitos sugeridos gravados; valem só depois de revisados no backoffice", slog.Int("total", n))
		}
	}
	// Portal dos responsáveis (F4-02): vínculos e o que a escola libera.
	var guardiansSvc *appguardians.Service
	if gr, ok := repo.(ports.GuardianRepository); ok && idsvc != nil {
		guardiansSvc = appguardians.New(gr, classRepo, userDir, idsvc, clock, ids).
			WithReaders(gradebookSvc, assessmentsSvc, correctionsSvc).
			WithTerms(termsSvc)
		if historySvc != nil {
			guardiansSvc.WithAudit(historySvc)
		}
	}
	apiHandler := httpapi.NewServer(httpapi.Deps{
		Plans: svc, Classes: classesSvc, Settings: settingsSvc, Calendar: calendarSvc,
		SchoolGate: httpapi.NewSchoolGate(schoolRepo, clock), // SPEC-022 MD-10
		Questions:  questionsSvc, Assessments: assessmentsSvc,
		Materials: materialsSvc, Corrections: correctionsSvc, Letramento: letramentoSvc, Literacy: literacySvc, Fluency: fluencySvc,
		Quizzes: quizzesSvc, Live: liveSvc, Scans: scansSvc,
		Reports: reportsSvc, Library: librarySvc, AIChat: aichatSvc,
		Home: homeSvc, Notifications: notificationsSvc, Identity: idsvc,
		Backoffice: backofficeSvc, Terms: termsSvc, Gradebook: gradebookSvc,
		Packs: packsSvc, History: historySvc, Privacy: privacySvc, Observations: observationsSvc,
		Recovery: recoverySvc, Interventions: interventionsSvc, Investigations: investigationsSvc, SkillLinks: skillLinksSvc, Guardians: guardiansSvc,
		Ops: opsSvc, OpsRecorder: opsRecorder, Ping: ping,
	}, auth, log, bnccCatalog)
	apiHandler.ConfigureSecurity(!prod, prod)
	// Proteção contra geração duplicada nas rotas de IA (Idempotency-Key).
	if st, ok := repo.(ports.IdempotencyStore); ok {
		apiHandler.SetIdempotencyStore(st)
	}
	apiHandler.SetAISchoolQuota(cfg.AISchoolQuota, cfg.AISchoolQuotaWindow)
	// Limite semanal de ações de IA por turma (DIDAX-COM-002 D-21), com o
	// número editável no backoffice (Configurações › IA).
	if weekly, ok := repo.(ports.WeeklyAIActions); ok {
		var perClass func(context.Context) int
		if backofficeSvc != nil {
			perClass = backofficeSvc.AIWeeklyPerClass
		}
		apiHandler.SetWeeklyAIActions(weekly, perClass)
	}
	if budgetSvc != nil {
		apiHandler.SetAIBudget(budgetSvc)
	}
	apiHandler.SetLiveJoinRateLimit(cfg.LiveJoinPerMinute, cfg.LiveJoinMissesPerMinute)
	proxies, err := httpapi.ParseTrustedProxies(cfg.TrustedProxies)
	if err != nil {
		return fmt.Errorf("TRUSTED_PROXIES: %w", err)
	}
	apiHandler.SetTrustedProxies(proxies)
	apiHandler.SetAppBaseURL(cfg.AppBaseURL)
	apiHandler.SetSchoolURLTemplate(cfg.SchoolURLTemplate)
	apiHandler.SetAICatalog(aiCatalogInfo(cfg))

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: apiHandler.Handler(),
		// Timeouts explícitos: sem eles uma conexão lenta ocupa um handler
		// indefinidamente. O de escrita é generoso porque a geração por IA é a
		// requisição mais longa do módulo.
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      cfg.AITimeout + 30*time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go runPurgeJob(rootCtx, svc, cfg.PurgeInterval, log)
	if backofficeSvc != nil {
		go runBillableCountJob(rootCtx, backofficeSvc, log) // foto mensal dos alunos faturáveis (DIDAX-COM-005 §3.1)
	}
	go runBlobPurgeJob(rootCtx, scanStore, correctionsSvc, cfg.PurgeInterval, log)
	go runLivePurgeJob(rootCtx, liveSvc, cfg.PurgeInterval, log)
	go scansSvc.Run(rootCtx)
	go runOpenGradeWorker(rootCtx, correctionsSvc, cfg.OpenBatchPoll, log) // fila da correção por questão (P3)
	if literacySvc != nil {
		go literacySvc.Run(rootCtx, log)           // fila de correção do Letramento (SPEC-023 JB-06)
		go literacySvc.RunIdleDrafts(rootCtx, log) // entrega a redação digitada parada há 10 min (D-17)
	}
	go runHandwritingPurgeJob(rootCtx, handwritingStore, cfg.PurgeInterval, log)
	if fluencySvc != nil {
		go runFluencyPipeline(rootCtx, fluencySvc, cfg.FluencyPipelineInterval, log)
		go runFluencyJobs(rootCtx, fluencySvc, cfg.PurgeInterval, log)
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("api ouvindo",
			slog.Int("port", cfg.Port),
			slog.String("auth_mode", cfg.AuthMode),
			slog.String("ai_provider", cfg.AIProvider),
			slog.Bool("mongo", cfg.UseMongo()))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("servidor http: %w", err)
	case <-rootCtx.Done():
		log.Info("sinal recebido, encerrando")
	}

	// Shutdown com prazo: dá chance às requisições em curso de terminarem, mas
	// não espera para sempre por uma geração de IA travada.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	// Streams do quiz ao vivo não terminam sozinhos: sem fechá-los, o
	// Shutdown esperaria os 30 s inteiros. O cliente reconecta na nova versão.
	apiHandler.CloseLiveStreams()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	log.Info("encerrado")
	return nil
}

// Limites da subida no MongoDB. A conexão é uma ida e volta; os índices são
// dezenas, uma por coleção, e do Render ao Atlas M0 a rede às vezes demora:
// dividindo os mesmos 15 s, a criação dos índices estourava o prazo no meio
// e a API não subia (deploy de 11/12/2026, notification_reads).
const (
	mongoConnectTimeout = 15 * time.Second
	mongoIndexesTimeout = 60 * time.Second
	mongoCleanupTimeout = 15 * time.Second
)

// buildRepository conecta ao MongoDB. Sem URI a API não sobe.
func buildRepository(ctx context.Context, cfg config.Config, log *slog.Logger) (ports.Repository, func(), error) {
	if !cfg.UseMongo() {
		return nil, nil, fmt.Errorf("MONGO_URI é obrigatório")
	}

	connectCtx, cancel := context.WithTimeout(ctx, mongoConnectTimeout)
	defer cancel()

	// F0-04: comando numa coleção de escola sem tenant_id vira log de erro. Os
	// testes de integração reprovam a mesma violação antes do deploy.
	guard := mongoadapter.WithTenantGuard(func(v mongoadapter.Violation) {
		log.Error("isolamento entre escolas: comando sem tenant_id",
			slog.String("collection", v.Collection), slog.String("command", v.Command), slog.String("detail", v.Detail))
	})
	client, db, err := mongoadapter.Connect(connectCtx, cfg.MongoURI, cfg.MongoDB, guard, mongoadapter.WithRemoteTuning(10), mongoadapter.WithDBStats())
	if err != nil {
		return nil, nil, err
	}

	repo := mongoadapter.NewRepo(db)
	indexCtx, indexCancel := context.WithTimeout(ctx, mongoIndexesTimeout)
	defer indexCancel()
	if err := repo.EnsureIndexes(indexCtx); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, nil, err
	}
	log.Info("mongodb conectado", slog.String("database", cfg.MongoDB))
	// Configurações antigas guardavam uma cópia do nome cadastrado como nome
	// de exibição; sem a cópia, o app segue o cadastro. Falha não impede o boot.
	cleanupCtx, cleanupCancel := context.WithTimeout(ctx, mongoCleanupTimeout)
	defer cleanupCancel()
	if n, err := repo.ClearCopiedDisplayNames(cleanupCtx); err != nil {
		log.Warn("limpeza de nomes de exibição copiados falhou", slog.String("error", err.Error()))
	} else if n > 0 {
		log.Info("nomes de exibição copiados do cadastro limpos", slog.Int("total", n))
	}

	closeFn := func() {
		closeCtx, closeCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer closeCancel()
		if err := client.Disconnect(closeCtx); err != nil {
			log.Error("falha ao desconectar do mongodb", slog.String("error", err.Error()))
		}
	}
	return repo, closeFn, nil
}

type contentAI interface {
	ports.PlanAI
	ports.QuestionAI
	ports.MaterialAI
	ports.CorrectionAI
	ports.ChatAI
}

func buildAI(cfg config.Config, log *slog.Logger) (contentAI, error) {
	if cfg.AIProvider != config.AIClaude {
		return nil, fmt.Errorf("apenas AI_PROVIDER=claude é suportado (recebido %q)", cfg.AIProvider)
	}
	reg := aiProviders(cfg)
	log.Info("ia: motor",
		slog.Any("provedores", reg.IDs()),
		slog.String("provedor_padrao", anthropicllm.ID),
		slog.String("default_model", cfg.AIModel),
		slog.String("default_effort", cfg.AIEffort),
		slog.Int("default_max_tokens", cfg.AIMaxTokens),
		slog.Any("models_por_prompt", ai.TaskModels(cfg.AIModel)),
	)
	return ai.NewEngine(ai.EngineOptions{
		Providers: reg, DefaultProvider: anthropicllm.ID,
		Model: cfg.AIModel, Timeout: cfg.AITimeout, Effort: cfg.AIEffort, MaxTokens: cfg.AIMaxTokens,
	}), nil
}

// aiProviders monta os provedores de IA com credencial configurada
// (DIDAX-RF-001). Somar um provedor: implementar llm.Provider num pacote
// próprio, ler a chave dele no config e registrá-lo aqui. A credencial nunca
// sai do ambiente do servidor.
func aiProviders(cfg config.Config) *llm.Registry {
	reg := llm.NewRegistry()
	if cfg.AnthropicAPIKey != "" {
		reg.Add(anthropicllm.New(anthropicllm.Options{APIKey: cfg.AnthropicAPIKey, Timeout: cfg.AITimeout}))
	}
	return reg
}

func loadBNCC(log *slog.Logger) (*bncc.Catalog, error) {
	cat, path, err := bncc.LoadFirst(bncc.DefaultPaths...)
	if err != nil {
		return nil, err
	}
	log.Info("bncc carregada", slog.String("path", path))
	return cat, nil
}

func aiContentReader(repo ports.Repository) ports.AIContentReader {
	r, _ := repo.(ports.AIContentReader)
	return r
}

func usageReader(repo ports.Repository) ports.AIUsageReader {
	r, _ := repo.(ports.AIUsageReader)
	return r
}

func expiringInvites(repo ports.Repository) ports.ExpiringInvites {
	r, _ := repo.(ports.ExpiringInvites)
	return r
}

// seedDemoSchool cadastra a escola dos usuários de demonstração (sch_a).
// anthropicTopups devolve o registro de aportes da Anthropic, se o repositório tiver (SPEC-018 CR-14).
func anthropicTopups(repo any) ports.AnthropicTopups {
	if t, ok := repo.(ports.AnthropicTopups); ok {
		return t
	}
	return nil
}

func seedDemoSchool(ctx context.Context, schools ports.SchoolRepository, clock sys.Clock) error {
	if _, err := schools.FindSchool(ctx, demoSchoolID); err == nil {
		return nil
	} else if lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		return err
	}
	sc, err := school.New(demoSchoolID, "Escola Demo", clock.Now())
	if err != nil {
		return err
	}
	// A demo mostra o produto inteiro; escola nova do backoffice nasce no
	// Essencial (SPEC-022 MD-05).
	sc.Modules = school.AllModules()
	if err := schools.InsertSchool(ctx, sc); err != nil && lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		return err
	}
	return nil
}

const demoSchoolID = "sch_a"

// seedDemoClasses monta as turmas da escola demo no modelo da SPEC-025: turma
// da escola com várias disciplinas, alunos cadastrados uma vez e matriculados.
// Roda só junto do seed de usuários (diretório vazio).
func seedDemoClasses(ctx context.Context, repo any, clock sys.Clock) error {
	classes, ok1 := repo.(ports.ClassRepository)
	students, ok2 := repo.(ports.StudentRepository)
	enrollments, ok3 := repo.(ports.EnrollmentRepository)
	if !ok1 || !ok2 || !ok3 {
		return nil
	}
	now := clock.Now()
	year := classroom.YearOf(now)
	type demoClass struct {
		id, name, grade string
		subjects        []string
		students        [][2]string // id, nome
	}
	demo := []demoClass{
		{"cls_demo_6a", "6º ano A", "6º ano", []string{"Matemática", "Língua Portuguesa", "Ciências"}, [][2]string{
			{"stu_e582edf5eced3b15", "Ana Beatriz"}, {"stu_demo_bruno", "Bruno Carvalho"}, {"stu_demo_camila", "Camila Duarte"},
			{"stu_demo_diego", "Diego Fernandes"}, {"stu_demo_elisa", "Elisa Gomes"}, {"stu_demo_felipe", "Felipe Moreira"},
		}},
		{"cls_demo_7b", "7º ano B", "7º ano", []string{"Matemática", "Geografia"}, [][2]string{
			{"stu_demo_gabriela", "Gabriela Nunes"}, {"stu_demo_heitor", "Heitor Oliveira"}, {"stu_demo_isabela", "Isabela Pereira"},
			{"stu_demo_joao", "João Ribeiro"},
		}},
	}
	for _, d := range demo {
		if _, err := classes.FindClassByID(ctx, demoSchoolID, d.id); err == nil {
			continue
		}
		c, err := classroom.New(d.id, demoSchoolID, "", d.name, d.grade, "", now)
		if err != nil {
			return err
		}
		for _, subj := range d.subjects {
			if err := c.Assign("usr_ana", subj, now); err != nil {
				return err
			}
		}
		if err := classes.InsertClass(ctx, c); err != nil {
			return err
		}
		for _, st := range d.students {
			s := &student.Student{ID: st[0], TenantID: demoSchoolID, Name: st[1], Status: student.StatusActive,
				CreatedBy: "seed", CreatedAt: now, UpdatedAt: now}
			if st[0] == "stu_e582edf5eced3b15" {
				s.UserID, s.Email = st[0], "ana.beatriz@aluno.didax"
			}
			if err := students.InsertStudent(ctx, s); err != nil && lessonplan.CodeOf(err) != lessonplan.CodeConflict {
				return err
			}
			e := &student.Enrollment{ID: "enr_" + d.id + "_" + st[0], TenantID: demoSchoolID, StudentID: st[0], ClassID: d.id,
				SchoolYear: year, Status: student.EnrollmentActive, StartedAt: now, CreatedBy: "seed"}
			if err := enrollments.InsertEnrollment(ctx, e); err != nil && lessonplan.CodeOf(err) != lessonplan.CodeConflict {
				return err
			}
		}
	}
	return nil
}

func buildAuth(cfg config.Config, clock sys.Clock, log *slog.Logger, pub ed25519.PublicKey, denylist httpapi.AccessDenylist) (httpapi.Authenticator, error) {
	switch cfg.AuthMode {
	case config.AuthJWT:
		return httpapi.NewJWTAuth(pub, cfg.JWTIssuer, cfg.JWTAudience, clock, denylist), nil
	case config.AuthDev:
		log.Warn("AUTH_MODE=dev: a identidade vem de cabeçalhos sem verificação — nunca use em produção")
		return httpapi.NewDevAuth(), nil
	}
	return nil, fmt.Errorf("modo de autenticação desconhecido: %q", cfg.AuthMode)
}

func loadJWTPrivateKey(cfg config.Config) (ed25519.PrivateKey, error) {
	pem := cfg.JWTPrivateKeyPEM
	if cfg.JWTPrivateKeyFile != "" {
		b, err := os.ReadFile(cfg.JWTPrivateKeyFile)
		if err != nil {
			return nil, fmt.Errorf("JWT_PRIVATE_KEY_FILE: %w", err)
		}
		pem = string(b)
	}
	priv, err := edjwt.ParsePrivatePEM(pem)
	if err != nil {
		return nil, fmt.Errorf("chave JWT Ed25519: %w", err)
	}
	return priv, nil
}

// runBillableCountJob tira a foto mensal dos alunos faturáveis: uma rodada
// na subida e outra a cada hora; o serviço grava uma foto por escola por mês
// (no primeiro passe do mês) e ignora as que já existem.
func runBillableCountJob(ctx context.Context, svc *backoffice.Service, log *slog.Logger) {
	run := func() {
		runCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
		defer cancel()
		n, err := svc.TakeBillableCounts(runCtx)
		if err != nil {
			log.Error("contagem de alunos faturáveis falhou", slog.String("error", err.Error()))
			return
		}
		if n > 0 {
			log.Info("alunos faturáveis contados", slog.Int("escolas", n))
		}
	}
	run()
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			run()
		}
	}
}

// runPurgeJob apaga periodicamente os planos com prazo de lixeira expirado —
// FR-25. A lógica está no serviço; aqui só há a cadência.
func runPurgeJob(ctx context.Context, svc *plans.Service, interval time.Duration, log *slog.Logger) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// Prazo por rodada: uma varredura lenta não deve atravessar a próxima.
			runCtx, cancel := context.WithTimeout(ctx, interval)
			n, err := svc.PurgeTrash(runCtx, 500)
			cancel()
			if err != nil {
				log.Error("job de purga da lixeira falhou", slog.String("error", err.Error()))
				continue
			}
			if n > 0 {
				log.Info("planos purgados da lixeira", slog.Int("count", n))
			}
		}
	}
}

// fluencyAnalyzer escolhe quem analisa a leitura. O simulador inventa o
// resultado, então só vale com ENV de desenvolvimento. Fora dele, sem motor,
// devolve nil: o áudio fica guardado e a leitura espera, sem nota.
func fluencyAnalyzer(cfg config.Config, log *slog.Logger) ports.FluencyAnalyzer {
	if cfg.ReadingEngineURL != "" && cfg.ReadingEngineKey != "" {
		return appfluency.NewEngineAnalyzer(cfg.ReadingEngineURL, cfg.ReadingEngineKey, nil)
	}
	if config.IsDevelopment() {
		log.Warn("Fluência Leitora com simulador: os resultados não vêm do áudio")
		return appfluency.NewFakeAnalyzer()
	}
	log.Error("Fluência Leitora sem motor: defina READING_ENGINE_URL e READING_ENGINE_KEY; as leituras ficam na fila, sem análise")
	return nil
}

func runFluencyPipeline(ctx context.Context, svc *appfluency.Service, interval time.Duration, log *slog.Logger) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
			if err := svc.ProcessQueued(runCtx); err != nil {
				log.Error("fila da Fluência Leitora falhou", slog.String("error", err.Error()))
			}
			if err := svc.RetryFailed(runCtx); err != nil {
				log.Error("retry da Fluência Leitora falhou", slog.String("error", err.Error()))
			}
			cancel()
		}
	}
}

func runFluencyJobs(ctx context.Context, svc *appfluency.Service, interval time.Duration, log *slog.Logger) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runCtx, cancel := context.WithTimeout(ctx, interval)
			if err := svc.PurgeDue(runCtx); err != nil {
				log.Error("expurgo de áudio da Fluência Leitora falhou", slog.String("error", err.Error()))
			}
			if err := svc.AutoConsolidateDue(runCtx); err != nil {
				log.Error("aceite tácito da Fluência Leitora falhou", slog.String("error", err.Error()))
			}
			if err := svc.ExpireStale(runCtx); err != nil {
				log.Error("expiração de sessões da Fluência Leitora falhou", slog.String("error", err.Error()))
			}
			cancel()
		}
	}
}

// runLivePurgeJob aplica a retenção dos jogadores anônimos do quiz ao vivo
// (SPEC-020 QZ-42).
func runLivePurgeJob(ctx context.Context, svc *applive.Service, interval time.Duration, log *slog.Logger) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runCtx, cancel := context.WithTimeout(ctx, interval)
			n, err := svc.PurgeAnonymous(runCtx)
			cancel()
			if err != nil {
				log.Error("retenção do quiz ao vivo falhou", slog.String("error", err.Error()))
				continue
			}
			if n > 0 {
				log.Info("jogadores anônimos do quiz ao vivo anonimizados", slog.Int("count", n))
			}
		}
	}
}

// runOpenGradeWorker confere a fila de lote da correção em segundo plano
// (P3, RN-P3-29): aplica o resultado, devolve o que falhou e avisa o professor.
func runOpenGradeWorker(ctx context.Context, svc *corrections.Service, interval time.Duration, log *slog.Logger) {
	if interval <= 0 {
		interval = time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
			svc.ProcessOpenGradeJobs(runCtx, log)
			cancel()
		}
	}
}

func buildScans(ctx context.Context, cfg config.Config, repo ports.Repository, assessments ports.AssessmentRepository, classes ports.ClassRepository,
	store ports.BlobStorage, committer appscans.Committer, clock sys.Clock, ids sys.IDGen, log *slog.Logger) (*appscans.Service, error) {
	sheets, ok := repo.(ports.AnswerSheetRepository)
	if !ok {
		return nil, fmt.Errorf("repositório sem suporte a folhas de resposta")
	}
	scanRepo, ok := repo.(ports.ScanRepository)
	if !ok {
		return nil, fmt.Errorf("repositório sem suporte a leitura de folhas")
	}
	key, err := sheetKey(ctx, cfg, repo)
	if err != nil {
		return nil, err
	}
	svc := appscans.New(sheets, scanRepo, assessments, classes, store, committer, clock, ids, key).WithLogger(log).
		WithGradesFinal(cfg.SheetGradesFinal)
	if schools, ok := repo.(ports.SchoolRepository); ok {
		svc.WithSchools(schools) // nome da escola no cabeçalho da folha
	}
	return svc, nil
}

// sheetKey escolhe a chave do QR das folhas (SPEC-021 SC-03): SHEET_TOKEN_KEY
// quando definida; senão, a guardada no banco, gerada na primeira subida.
// Trocar a chave invalida as folhas já impressas.
func sheetKey(ctx context.Context, cfg config.Config, repo ports.Repository) ([]byte, error) {
	if cfg.SheetTokenKey != "" {
		k, err := hex.DecodeString(cfg.SheetTokenKey)
		if err != nil {
			return nil, fmt.Errorf("SHEET_TOKEN_KEY: %w", err)
		}
		return k, nil
	}
	store, ok := repo.(ports.SheetKeyStore)
	if !ok {
		return nil, fmt.Errorf("repositório sem suporte à chave das folhas")
	}
	candidate := make([]byte, 32)
	if _, err := rand.Read(candidate); err != nil {
		return nil, err
	}
	return store.LoadOrCreateSheetKey(ctx, candidate)
}

// purgeableStore é o armazenamento de blobs com retenção: disco local ou R2.
type purgeableStore interface {
	ports.BlobStorage
	PurgeOlderThan(context.Context, time.Duration) ([]string, error)
	PurgeBefore(context.Context, time.Time) ([]string, error)
}

// newBlobStore escolhe o R2 quando configurado (SPEC-021 F0); senão, o disco
// local, que o Render apaga a cada deploy.
func newBlobStore(cfg config.Config, prefix, localDir string) (purgeableStore, error) {
	if !cfg.UseObjectStorage() {
		return localstore.NewLocalStorage(localDir)
	}
	key, err := blobcrypt.ParseKeyHex(cfg.BlobEncryptionKey)
	if err != nil {
		return nil, err
	}
	endpoint := cfg.R2Endpoint
	if endpoint == "" {
		endpoint = objectstore.R2Endpoint(cfg.R2AccountID)
	}
	return objectstore.New(objectstore.Config{
		Endpoint: endpoint, Region: "auto", Bucket: cfg.R2Bucket,
		AccessKey: cfg.R2AccessKeyID, SecretKey: cfg.R2SecretAccessKey,
		Prefix: prefix, Key: key,
	})
}

// runBlobPurgeJob aplica a retenção de scans (anos letivos anteriores).
func runBlobPurgeJob(ctx context.Context, scans purgeableStore, correctionsSvc *corrections.Service, interval time.Duration, log *slog.Logger) {
	if scans == nil {
		return
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runCtx, cancel := context.WithTimeout(ctx, interval)
			cutoff := time.Date(time.Now().UTC().Year(), 1, 1, 0, 0, 0, 0, time.UTC)
			keys, err := scans.PurgeBefore(runCtx, cutoff)
			if err != nil {
				log.Error("purga de scans de correção falhou", slog.String("error", err.Error()))
			} else if len(keys) > 0 {
				log.Info("scans de correção purgados", slog.Int("count", len(keys)))
				if correctionsSvc != nil {
					if _, err := correctionsSvc.ClearAttachmentsByKeys(runCtx, keys); err != nil {
						log.Error("limpeza de metadado de scan falhou", slog.String("error", err.Error()))
					}
				}
			}
			cancel()
		}
	}
}

// fairUseSettings é o limite do alerta de uso justo (SPEC-022 UJ-02); nil
// num repositório sem suporte, e vale o padrão.
func proposalStore(repo ports.Repository) ports.ProposalStore {
	p, _ := repo.(ports.ProposalStore)
	return p
}

// aiRouteStore e modelPriceStore: configuração de IA do backoffice (DIDAX-RF-001).
func aiRouteStore(repo ports.Repository) ports.AIRouteStore {
	s, _ := repo.(ports.AIRouteStore)
	return s
}

func modelPriceStore(repo ports.Repository) ports.ModelPriceStore {
	s, _ := repo.(ports.ModelPriceStore)
	return s
}

// aiConfigTTL é quanto o motor guarda rotas e preços em memória: uma troca no
// backoffice vale em até esse tempo, sem deploy.
const aiConfigTTL = 30 * time.Second

// wireAIConfig liga o motor às rotas e aos preços do backoffice e informa ao
// backoffice as tarefas e os provedores configurados.
func wireAIConfig(e *ai.Engine, bo *backoffice.Service, repo ports.Repository, log *slog.Logger) {
	tasks := make([]string, 0)
	for _, t := range ai.TaskModelList("") {
		tasks = append(tasks, t.Task)
	}
	bo.SetAIOptions(tasks, e.ProviderIDs())
	if store := aiRouteStore(repo); store != nil {
		e.SetRoutes(ai.NewCachedRoutes(func(ctx context.Context) (map[string]ai.Route, error) {
			t, err := store.LatestAIRoutes(ctx)
			if err != nil || t == nil {
				return map[string]ai.Route{}, err
			}
			out := make(map[string]ai.Route, len(t.Routes))
			for task, a := range t.Routes {
				out[task] = ai.Route{Provider: a.Provider, Model: a.Model}
			}
			return out, nil
		}, aiConfigTTL, log))
	}
	if store := modelPriceStore(repo); store != nil {
		e.SetPricer(ai.NewCachedPricer(store.ListModelPrices, aiConfigTTL, log))
	}
}

// studentRepo e enrollmentRepo: licenciamento por aluno (RF-005).
func studentRepo(repo ports.Repository) ports.StudentRepository {
	r, _ := repo.(ports.StudentRepository)
	return r
}

func enrollmentRepo(repo ports.Repository) ports.EnrollmentRepository {
	r, _ := repo.(ports.EnrollmentRepository)
	return r
}

// recordStore: cadastros do backoffice 2.0 (DIDAX-BACKOFFICE-003 D-23).
func recordStore(repo ports.Repository) ports.RecordStore {
	r, _ := repo.(ports.RecordStore)
	return r
}

// fxRateStore: cadastro de câmbio do backoffice (§3.6).
func fxRateStore(repo ports.Repository) ports.FXRateStore {
	f, _ := repo.(ports.FXRateStore)
	return f
}

// contractStore: contratos e cobranças das escolas (SPEC-024).
func contractStore(repo ports.Repository) ports.ContractStore {
	c, _ := repo.(ports.ContractStore)
	return c
}

func fairUseSettings(repo ports.Repository) ports.FairUseSettings {
	f, _ := repo.(ports.FairUseSettings)
	return f
}

// runHandwritingPurgeJob apaga as fotos das redações manuscritas no fim do ano
// letivo seguinte ao do envio (SPEC-023 OB-04): em 2027, saem as de antes de
// 2026. Textos, versões e correções ficam: são o histórico do aluno. A
// política final depende do aval jurídico (D3 do tasks.md).
func runHandwritingPurgeJob(ctx context.Context, store purgeableStore, interval time.Duration, log *slog.Logger) {
	if store == nil {
		return
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runCtx, cancel := context.WithTimeout(ctx, interval)
			cutoff := time.Date(time.Now().UTC().Year()-1, 1, 1, 0, 0, 0, 0, time.UTC)
			keys, err := store.PurgeBefore(runCtx, cutoff)
			if err != nil {
				log.Error("purga de manuscritos do Letramento falhou", slog.String("error", err.Error()))
			} else if len(keys) > 0 {
				log.Info("manuscritos do Letramento purgados", slog.Int("count", len(keys)))
			}
			cancel()
		}
	}
}

// literacyResults devolve o repositório de correções do Letramento, se o
// adaptador tiver (concordância professor × IA no backoffice, SPEC-023 OB-03).
func literacyResults(repo any) ports.LiteracyResultRepository {
	r, _ := repo.(ports.LiteracyResultRepository)
	return r
}

// aiCatalogInfo descreve a IA para o backoffice (DIDAX-BACKOFFICE-001 §3.5).
// Só a Anthropic está integrada; os outros entram no catálogo como previstos.
// A chave nunca é copiada: só se está preenchida.
func aiCatalogInfo(cfg config.Config) httpapi.AICatalogInfo {
	tasks := make([]httpapi.AITaskModelInfo, 0)
	for _, t := range ai.TaskModelList(cfg.AIModel) {
		tasks = append(tasks, httpapi.AITaskModelInfo{Task: t.Task, Model: t.Model, Default: t.Default})
	}
	return httpapi.AICatalogInfo{
		DefaultProvider: anthropicllm.ID,
		DefaultModel:    cfg.AIModel,
		Tasks:           tasks,
		Providers: []httpapi.AIProviderInfo{
			{ID: "anthropic", Name: "Anthropic", Integrated: true, Active: cfg.AIProvider == config.AIClaude,
				CredentialEnv: "ANTHROPIC_API_KEY", CredentialConfigured: cfg.AnthropicAPIKey != ""},
			{ID: "openai", Name: "OpenAI"},
			{ID: "google", Name: "Google"},
		},
	}
}
