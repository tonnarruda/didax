package fluency

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/notification"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

const (
	defaultTTL    = 90 * 24 * time.Hour
	minSNR        = 15.0
	maxAudioBytes = 8 << 20
)

// ClassAccess confere vínculo de professor e aluno com a turma.
type ClassAccess interface {
	TeacherHasClass(ctx context.Context, tenantID, teacherID, classID string) (bool, error)
	StudentInClass(ctx context.Context, tenantID, studentID, classID string) (bool, error)
	TeachersOfClass(ctx context.Context, tenantID, classID string) ([]string, error)
}

// OperatorDirectory lista quem opera a escola e deve ser avisado no dead_letter.
type OperatorDirectory interface {
	SchoolOperators(ctx context.Context, tenantID string) ([]string, error)
}

// Deps reúne as portas do serviço.
type Deps struct {
	Repo       ports.FluencyRepository
	Blobs      ports.BlobStorage
	Analyzer   ports.FluencyAnalyzer
	MaterialAI ports.FluencyMaterialAI
	Clock      sys.Clock
	IDs        sys.IDGen
	Classes    ClassAccess
}

// Service orquestra sessões, revisão e expurgo.
type Service struct {
	repo              ports.FluencyRepository
	blobs             ports.BlobStorage
	analyzer          ports.FluencyAnalyzer
	materialAI        ports.FluencyMaterialAI
	clock             sys.Clock
	ids               sys.IDGen
	classes           ClassAccess
	aiOn              bool
	ttl               time.Duration
	creditBudget      int
	classCreditBudget int
	autoDays          int
	uploadSecret      string
	sessionTTL        time.Duration
	blockCoordAudio   bool
	notes             ports.NotificationStore
	operators         OperatorDirectory
}

// UploadTicket é a URL assinada de upload com TTL.
type UploadTicket struct {
	URL       string
	Method    string
	Signature string
	ExpiresAt time.Time
	TenantID  string
}

// New monta o serviço com IA ligada.
func New(d Deps) *Service {
	return &Service{
		repo: d.Repo, blobs: d.Blobs, analyzer: d.Analyzer, materialAI: d.MaterialAI, clock: d.Clock, ids: d.IDs,
		classes: d.Classes, aiOn: true, ttl: defaultTTL,
		uploadSecret: "fluency-upload", sessionTTL: 24 * time.Hour,
	}
}

// SetAIEnabled é o kill switch: desliga a IA e mantém a coleta.
func (s *Service) SetAIEnabled(on bool) { s.aiOn = on }

// AnalysisAvailable diz se há quem analise a leitura: IA ligada e motor configurado.
func (s *Service) AnalysisAvailable() bool { return s.aiOn && s.analyzer != nil }

// SetMaterialAI liga a geração de texto e lista de palavras.
func (s *Service) SetMaterialAI(ai ports.FluencyMaterialAI) { s.materialAI = ai }

// SetTTL define o prazo de expurgo do áudio após a consolidação.
func (s *Service) SetTTL(ttl time.Duration) {
	if ttl > 0 {
		s.ttl = ttl
	}
}

// SetCreditBudget define o teto de sessões por escola/janela. 0 = sem teto.
func (s *Service) SetCreditBudget(n int) { s.creditBudget = n }

// SetClassCreditBudget define o teto de sessões por turma/janela. 0 = sem teto de turma.
func (s *Service) SetClassCreditBudget(n int) { s.classCreditBudget = n }

// SetAutoConsolidateDays liga o aceite tácito. 0 = desligado.
func (s *Service) SetAutoConsolidateDays(n int) { s.autoDays = n }

// SetUploadSecret define o segredo da URL assinada de upload.
func (s *Service) SetUploadSecret(secret string) {
	if secret != "" {
		s.uploadSecret = secret
	}
}

// SetBlockCoordinatorAudio impede a coordenação de ouvir o áudio bruto.
func (s *Service) SetBlockCoordinatorAudio(block bool) { s.blockCoordAudio = block }

// SetNotifications liga o aviso de dead_letter ao docente da turma.
func (s *Service) SetNotifications(notes ports.NotificationStore) { s.notes = notes }

// SetOperators liga o aviso de dead_letter à operação da escola.
func (s *Service) SetOperators(ops OperatorDirectory) { s.operators = ops }

// CreateTextInput cria rascunho de curadoria.
type CreateTextInput struct {
	Grade     int
	BNCCCodes []string
	Title     string
	Body      string
	Kind      fluency.MaterialKind
}

// CreateText grava um texto em rascunho.
func (s *Service) CreateText(ctx context.Context, actor lessonplan.Actor, in CreateTextInput) (*fluency.Text, error) {
	if !canCurate(actor) {
		return nil, lessonplan.Forbidden("só a curadoria cria textos oficiais")
	}
	txt, err := fluency.NewText(fluency.TextInput{
		ID: s.ids.NewID("txt"), TenantID: actor.TenantID, Grade: in.Grade, BNCCCodes: in.BNCCCodes, Title: in.Title, Body: in.Body, Kind: in.Kind,
	}, s.clock.Now())
	if err != nil {
		return nil, err
	}
	return txt, s.repo.InsertText(ctx, txt)
}

// ReviseText atualiza o rascunho. Texto publicado volta a rascunho; a versão
// anterior permanece imutável.
func (s *Service) ReviseText(ctx context.Context, actor lessonplan.Actor, textID string, in CreateTextInput) (*fluency.Text, error) {
	if !canCurate(actor) {
		return nil, lessonplan.Forbidden("só a curadoria revisa textos oficiais")
	}
	txt, err := s.repo.FindText(ctx, actor.TenantID, textID)
	if err != nil {
		return nil, err
	}
	if err := txt.Revise(in.Body, in.BNCCCodes); err != nil {
		return nil, err
	}
	if title := strings.TrimSpace(in.Title); title != "" {
		txt.Title = title
	}
	return txt, s.repo.UpdateText(ctx, txt)
}

// PublishText congela uma versão imutável.
func (s *Service) PublishText(ctx context.Context, actor lessonplan.Actor, textID, versionID string) (*fluency.TextVersion, error) {
	if !canCurate(actor) {
		return nil, lessonplan.Forbidden("só a curadoria publica textos oficiais")
	}
	txt, err := s.repo.FindText(ctx, actor.TenantID, textID)
	if err != nil {
		return nil, err
	}
	if versionID == "" {
		versionID = s.ids.NewID("txv")
	}
	ver, err := txt.Publish(versionID, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.repo.InsertTextVersion(ctx, ver); err != nil {
		return nil, err
	}
	return ver, s.repo.UpdateText(ctx, txt)
}

// ListTexts lista o banco da escola. Professor e coordenação veem só publicados.
func (s *Service) ListTexts(ctx context.Context, actor lessonplan.Actor, grade int) ([]*fluency.Text, error) {
	if actor.TenantID == "" {
		return nil, lessonplan.Forbidden("sem escola")
	}
	if actor.Role == lessonplan.RoleStudent {
		return nil, lessonplan.Forbidden("o aluno não lista o banco de textos")
	}
	list, err := s.repo.ListTexts(ctx, actor.TenantID, grade)
	if err != nil {
		return nil, err
	}
	if canCurate(actor) {
		return list, nil
	}
	out := make([]*fluency.Text, 0, len(list))
	for _, txt := range list {
		if txt.Status == fluency.TextPublished {
			out = append(out, txt)
		}
	}
	return out, nil
}

// LowConfidence devolve o limiar de confiança vigente da escola.
func (s *Service) LowConfidence(ctx context.Context, tenantID string) float64 {
	return s.currentThresholds(ctx, tenantID).Values.LowConfidence
}

// GetThresholds devolve a tabela publicada da escola ou os valores v1.
func (s *Service) GetThresholds(ctx context.Context, actor lessonplan.Actor) (*fluency.ThresholdVersion, error) {
	if !canCurate(actor) {
		return nil, lessonplan.Forbidden("só a curadoria lê a tabela de limiares")
	}
	return s.currentThresholds(ctx, actor.TenantID), nil
}

// PublishThresholds congela uma nova versão imutável da tabela de limiares.
func (s *Service) PublishThresholds(ctx context.Context, actor lessonplan.Actor, values fluency.Thresholds) (*fluency.ThresholdVersion, error) {
	if !canCurate(actor) {
		return nil, lessonplan.Forbidden("só a curadoria publica a tabela de limiares")
	}
	next := 1
	if latest, err := s.repo.FindLatestFluencyThreshold(ctx, actor.TenantID); err == nil {
		next = latest.Version + 1
	}
	ver, err := fluency.NewThresholdVersion(s.ids.NewID("thr"), actor.TenantID, next, values, s.clock.Now())
	if err != nil {
		return nil, err
	}
	return ver, s.repo.InsertFluencyThreshold(ctx, ver)
}

func (s *Service) currentThresholds(ctx context.Context, tenantID string) *fluency.ThresholdVersion {
	if latest, err := s.repo.FindLatestFluencyThreshold(ctx, tenantID); err == nil {
		if latest.Values.MinSNRDB <= 0 {
			latest.Values.MinSNRDB = 15
		}
		return latest
	}
	return &fluency.ThresholdVersion{TenantID: tenantID, Values: fluency.DefaultThresholds()}
}

// CreateSessionInput cria a sessão de leitura.
type CreateSessionInput struct {
	ClassID            string
	StudentRef         string
	WindowID           string
	TextVersionID      string
	AssessmentType     fluency.MaterialKind
	Words              []string
	Text               string
	Grade              int
	AccessibilityFlags []string
	ShowTimer          *bool
	StartsAt           time.Time
	DueAt              time.Time
	IdempotencyKey     string
}

// CreateSession reserva crédito e grava a sessão. A mesma chave devolve a original.
func (s *Service) CreateSession(ctx context.Context, actor lessonplan.Actor, in CreateSessionInput) (*fluency.Session, error) {
	if strings.TrimSpace(in.IdempotencyKey) == "" {
		return nil, lessonplan.Invalid("Idempotency-Key é obrigatória", lessonplan.FieldError{Field: "idempotency_key", Reason: "required"})
	}
	if existing, err := s.repo.FindFluencySessionByIdempotency(ctx, actor.TenantID, in.IdempotencyKey); err == nil {
		return existing, nil
	}
	if err := s.authorizeSessionWrite(ctx, actor, in.ClassID, in.StudentRef); err != nil {
		return nil, err
	}
	material, err := s.resolveSessionMaterial(ctx, actor.TenantID, in)
	if err != nil {
		return nil, err
	}
	if err := s.checkCreditCeiling(ctx, actor.TenantID, in.ClassID, in.WindowID); err != nil {
		return nil, err
	}
	sess, err := fluency.NewSession(fluency.SessionInput{
		ID: s.ids.NewID("sess"), TenantID: actor.TenantID, SchoolID: actor.TenantID,
		ClassID: in.ClassID, StudentRef: in.StudentRef, WindowID: in.WindowID,
		TextVersionID: material.TextVersionID, AssessmentType: material.Kind,
		MaterialTitle: material.Title, MaterialBody: material.Body, Words: material.Words,
		Grade: in.Grade, AccessibilityFlags: in.AccessibilityFlags,
		ShowTimer: in.ShowTimer, StartsAt: in.StartsAt, DueAt: in.DueAt,
		IdempotencyKey: in.IdempotencyKey,
	}, s.clock.Now())
	if err != nil {
		return nil, err
	}
	sess.CreditReserved = true
	sess.CreditLedgerRef = s.ids.NewID("crd")
	return sess, s.repo.InsertFluencySession(ctx, sess)
}

// PutAudio grava o binário cifrado da sessão.
func (s *Service) PutAudio(ctx context.Context, actor lessonplan.Actor, sessionID string, audio []byte, contentType string) error {
	sess, err := s.loadWritable(ctx, actor, sessionID)
	if err != nil {
		return err
	}
	if sess.State != fluency.StateCreated && sess.State != fluency.StateInvalidAudio {
		return lessonplan.Conflict("a sessão não aceita novo áudio neste estado")
	}
	if err := sess.AllowReading(s.clock.Now()); err != nil {
		return err
	}
	if sess.State == fluency.StateInvalidAudio {
		if err := s.checkCreditCeiling(ctx, sess.TenantID, sess.ClassID, sess.WindowID); err != nil {
			return err
		}
		if err := sess.RetryAfterInvalidAudio(s.clock.Now()); err != nil {
			return err
		}
		sess.CreditReserved = true
		if sess.CreditLedgerRef == "" {
			sess.CreditLedgerRef = s.ids.NewID("crd")
		}
	}
	if len(audio) == 0 || len(audio) > maxAudioBytes {
		return lessonplan.Invalid("áudio vazio ou acima do limite", lessonplan.FieldError{Field: "audio", Reason: "invalid"})
	}
	key := "fluency/" + sess.TenantID + "/" + sess.ID
	if err := s.blobs.Put(ctx, key, audio, contentType); err != nil {
		return err
	}
	sess.AudioMeta = fluency.AudioMeta{ObjectKey: key, ContentType: contentType}
	sess.UpdatedAt = s.clock.Now()
	return s.repo.UpdateFluencySession(ctx, sess)
}

// CompleteUpload valida o áudio, publica FluencySessionCreated e deixa a sessão em audio_validated.
func (s *Service) CompleteUpload(ctx context.Context, actor lessonplan.Actor, sessionID, checksum string) (*fluency.Session, error) {
	sess, err := s.loadWritable(ctx, actor, sessionID)
	if err != nil {
		return nil, err
	}
	if sess.AudioMeta.ObjectKey == "" {
		return nil, lessonplan.Conflict("áudio ainda não enviado")
	}
	audio, ct, err := s.blobs.Get(ctx, sess.AudioMeta.ObjectKey)
	if err != nil {
		return nil, err
	}
	if _, _, err := s.sessionMaterial(ctx, sess); err != nil {
		return nil, err
	}
	sum := SHA256Hex(audio)
	if checksum != "" && checksum != sum {
		if err := sess.MarkInvalidAudio("checksum_mismatch", s.clock.Now()); err != nil {
			return nil, err
		}
		s.refund(sess)
		return sess, s.repo.UpdateFluencySession(ctx, sess)
	}
	sess.AudioMeta.Checksum = sum
	th := s.currentThresholds(ctx, sess.TenantID)
	quality := fluency.AssessAudioMinSNR(audio, ct, th.Values.MinSNRDB)
	if fluency.DetectOverlappingSpeech(audio, ct) {
		quality.Flags = append(quality.Flags, "overlapping_speech")
	}
	sess.AudioMeta.SNRDB = quality.SNRDB
	if !quality.Valid {
		if err := sess.MarkInvalidAudio(firstFlag(quality), s.clock.Now()); err != nil {
			return nil, err
		}
		s.refund(sess)
		return sess, s.repo.UpdateFluencySession(ctx, sess)
	}
	if err := sess.MarkAudioValidated(s.clock.Now()); err != nil {
		return nil, err
	}
	_ = s.repo.InsertFluencyAudit(ctx, fluency.AuditLog{
		ID: s.ids.NewID("aud"), TenantID: sess.TenantID, SessionID: sess.ID, ActorID: actor.UserID, ActorRole: string(actor.Role),
		Action: "FluencySessionCreated", Timestamp: s.clock.Now(),
	})
	return sess, s.repo.UpdateFluencySession(ctx, sess)
}

// ApplyCompleted consome FluencyAnalysisCompleted de forma idempotente.
func (s *Service) ApplyCompleted(ctx context.Context, tenantID, sessionID string, draft fluency.Analysis) error {
	sess, err := s.repo.FindFluencySession(ctx, tenantID, sessionID)
	if err != nil {
		return err
	}
	if sess.State == fluency.StateCreated || sess.State == fluency.StateAudioValidated {
		if sess.State == fluency.StateCreated {
			_ = sess.MarkAudioValidated(s.clock.Now())
		}
		_ = sess.StartProcessing(s.clock.Now())
	}
	if err := sess.ApplyAIDraft(draft, s.clock.Now()); err != nil {
		return err
	}
	return s.repo.UpdateFluencySession(ctx, sess)
}

// ReviewView devolve o material de revisão. Aluno não acessa.
func (s *Service) ReviewView(ctx context.Context, actor lessonplan.Actor, sessionID string) (*fluency.Session, error) {
	if actor.Role == lessonplan.RoleStudent {
		return nil, lessonplan.Forbidden("o aluno não acessa histórico, faixa nem áudio")
	}
	sess, err := s.repo.FindFluencySession(ctx, actor.TenantID, sessionID)
	if err != nil {
		return nil, err
	}
	if err := s.authorizeReview(ctx, actor, sess); err != nil {
		return nil, err
	}
	return sess, nil
}

// Review grava o ajuste docente e recalcula métricas.
func (s *Service) Review(ctx context.Context, actor lessonplan.Actor, sessionID string, rev fluency.TeacherReview) (*fluency.Session, error) {
	if actor.Role == lessonplan.RoleStudent {
		return nil, lessonplan.Forbidden("o aluno não revisa a sessão")
	}
	sess, err := s.repo.FindFluencySession(ctx, actor.TenantID, sessionID)
	if err != nil {
		return nil, err
	}
	if err := s.authorizeReview(ctx, actor, sess); err != nil {
		return nil, err
	}
	before := sess.Current
	body, err := s.sessionBody(ctx, sess)
	if err != nil {
		return nil, err
	}
	th := s.currentThresholds(ctx, sess.TenantID)
	if err := sess.ApplyTeacherReviewWith(rev, body, th.Values, s.clock.Now()); err != nil {
		return nil, err
	}
	_ = s.repo.InsertFluencyAudit(ctx, fluency.AuditLog{
		ID: s.ids.NewID("aud"), TenantID: sess.TenantID, SessionID: sess.ID, ActorID: actor.UserID, ActorRole: string(actor.Role),
		Action: "teacher_adjusted", Before: before, After: sess.Current, Timestamp: s.clock.Now(),
	})
	return sess, s.repo.UpdateFluencySession(ctx, sess)
}

// Consolidate grava o snapshot e agenda o expurgo.
func (s *Service) Consolidate(ctx context.Context, actor lessonplan.Actor, sessionID string) (*fluency.Session, error) {
	if actor.Role == lessonplan.RoleStudent {
		return nil, lessonplan.Forbidden("o aluno não consolida a sessão")
	}
	sess, err := s.repo.FindFluencySession(ctx, actor.TenantID, sessionID)
	if err != nil {
		return nil, err
	}
	if err := s.authorizeReview(ctx, actor, sess); err != nil {
		return nil, err
	}
	if err := sess.Consolidate(s.clock.Now(), false); err != nil {
		return nil, err
	}
	sess.PurgeAt = s.clock.Now().Add(s.ttl)
	_ = s.repo.InsertFluencyAudit(ctx, fluency.AuditLog{
		ID: s.ids.NewID("aud"), TenantID: sess.TenantID, SessionID: sess.ID, ActorID: actor.UserID, ActorRole: string(actor.Role),
		Action: "consolidated", After: sess.FinalSnapshot, Timestamp: s.clock.Now(),
	})
	return sess, s.repo.UpdateFluencySession(ctx, sess)
}

// GetSession devolve a sessão para quem pode vê-la.
func (s *Service) GetSession(ctx context.Context, actor lessonplan.Actor, sessionID string) (*fluency.Session, error) {
	sess, err := s.repo.FindFluencySession(ctx, actor.TenantID, sessionID)
	if err != nil {
		return nil, err
	}
	if actor.Role == lessonplan.RoleStudent {
		if actor.UserID != sess.StudentRef {
			return nil, lessonplan.Forbidden("sessão de outro aluno")
		}
		if sess.State != fluency.StateCreated && sess.State != fluency.StateInvalidAudio {
			return nil, lessonplan.Forbidden("o aluno não acessa histórico, faixa nem áudio")
		}
		return sess, nil
	}
	return sess, s.authorizeReview(ctx, actor, sess)
}

// ListSessions lista as sessões visíveis ao ator. O aluno vê as próprias leituras, sem as canceladas.
func (s *Service) ListSessions(ctx context.Context, actor lessonplan.Actor, classID string) ([]*fluency.Session, error) {
	f := ports.FluencySessionFilter{ClassID: classID}
	if actor.Role == lessonplan.RoleStudent {
		f.StudentRef = actor.UserID
		all, err := s.repo.ListFluencySessions(ctx, actor.TenantID, f)
		if err != nil {
			return nil, err
		}
		var visible []*fluency.Session
		for _, sess := range all {
			if sess.State == fluency.StateCancelled || sess.State == fluency.StateExpired {
				continue
			}
			visible = append(visible, sess)
		}
		return visible, nil
	}
	list, err := s.repo.ListFluencySessions(ctx, actor.TenantID, f)
	if err != nil {
		return nil, err
	}
	return s.onlyLinkedClasses(ctx, actor, list)
}

// ListReviewQueue lista sessões pendentes, críticas primeiro.
func (s *Service) ListReviewQueue(ctx context.Context, actor lessonplan.Actor, classID string) ([]*fluency.Session, error) {
	if actor.Role == lessonplan.RoleStudent {
		return nil, lessonplan.Forbidden("o aluno não vê a fila de revisão")
	}
	list, err := s.repo.ListFluencySessions(ctx, actor.TenantID, ports.FluencySessionFilter{
		ClassID: classID, State: fluency.StatePendingTeacherReview,
	})
	if err != nil {
		return nil, err
	}
	list, err = s.onlyLinkedClasses(ctx, actor, list)
	if err != nil {
		return nil, err
	}
	sortReviewQueue(list)
	return list, nil
}

func (s *Service) onlyLinkedClasses(ctx context.Context, actor lessonplan.Actor, list []*fluency.Session) ([]*fluency.Session, error) {
	if actor.Role != lessonplan.RoleProfessor {
		return list, nil
	}
	out := make([]*fluency.Session, 0, len(list))
	for _, sess := range list {
		ok, err := s.classes.TeacherHasClass(ctx, actor.TenantID, actor.UserID, sess.ClassID)
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, sess)
		}
	}
	return out, nil
}

// PurgeDue apaga o áudio vencido e mantém o snapshot.
func (s *Service) PurgeDue(ctx context.Context) error {
	list, err := s.repo.ListFluencySessionsDuePurge(ctx, s.clock.Now())
	if err != nil {
		return err
	}
	for _, sess := range list {
		if sess.AudioMeta.ObjectKey != "" {
			_ = s.blobs.Delete(ctx, sess.AudioMeta.ObjectKey)
		}
		if err := sess.PurgeAudio(s.clock.Now()); err != nil {
			return err
		}
		if err := s.repo.UpdateFluencySession(ctx, sess); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) loadWritable(ctx context.Context, actor lessonplan.Actor, id string) (*fluency.Session, error) {
	sess, err := s.repo.FindFluencySession(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	return sess, s.authorizeSessionWrite(ctx, actor, sess.ClassID, sess.StudentRef)
}

func (s *Service) authorizeSessionWrite(ctx context.Context, actor lessonplan.Actor, classID, studentRef string) error {
	if actor.Role == lessonplan.RoleStudent {
		if actor.UserID != studentRef {
			return lessonplan.Forbidden("o aluno só grava a própria sessão")
		}
		ok, err := s.classes.StudentInClass(ctx, actor.TenantID, actor.UserID, classID)
		if err != nil {
			return err
		}
		if !ok {
			return lessonplan.Forbidden("aluno fora da turma")
		}
		return nil
	}
	return s.authorizeReview(ctx, actor, &fluency.Session{ClassID: classID, TenantID: actor.TenantID})
}

func (s *Service) authorizeReview(ctx context.Context, actor lessonplan.Actor, sess *fluency.Session) error {
	switch actor.Role {
	case lessonplan.RoleAdmin, lessonplan.RoleDirector, lessonplan.RoleCoordinator:
		return nil
	case lessonplan.RoleProfessor:
		ok, err := s.classes.TeacherHasClass(ctx, actor.TenantID, actor.UserID, sess.ClassID)
		if err != nil {
			return err
		}
		if !ok {
			return lessonplan.Forbidden("professor de outra turma")
		}
		return nil
	}
	return lessonplan.Forbidden("sem permissão")
}

func (s *Service) runPipeline(ctx context.Context, sess *fluency.Session, audio []byte, body string) (*fluency.Session, error) {
	if err := sess.StartProcessing(s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateFluencySession(ctx, sess); err != nil {
		return nil, err
	}
	analysis, quality, err := s.analyzer.Analyze(ctx, audio, body, sess.Grade, fluency.NormalizeKind(sess.AssessmentType))
	if err != nil {
		sess.MarkFailedRetryable(s.clock.Now())
		_ = s.repo.UpdateFluencySession(ctx, sess)
		return nil, err
	}
	if !quality.Valid {
		if err := sess.MarkInvalidAudio(firstFlag(quality), s.clock.Now()); err != nil {
			return nil, err
		}
		s.refund(sess)
		return sess, s.repo.UpdateFluencySession(ctx, sess)
	}
	if analysis.IdempotencyKey == "" {
		analysis.IdempotencyKey = sess.ID + ":pipeline_v1"
	}
	if analysis.EventID == "" {
		analysis.EventID = s.ids.NewID("evt")
	}
	analysis.SessionID = sess.ID
	analysis.TenantID = sess.TenantID
	analysis.SchoolID = sess.SchoolID
	analysis.TextVersionID = sess.TextVersionID
	if analysis.RubricVersion == "" {
		analysis.RubricVersion = "prosody_v1"
	}
	if analysis.ModelPipelineVersion == "" {
		analysis.ModelPipelineVersion = "asr_align_v1.3.0"
	}
	analysis.AudioQuality = quality
	if sess.AudioMeta.SNRDB > 0 {
		analysis.AudioQuality.SNRDB = sess.AudioMeta.SNRDB
	}
	bodyOnly := body
	if fluency.NormalizeKind(sess.AssessmentType) != fluency.MaterialWords {
		_, bodyOnly = splitTitleBody(body)
		if bodyOnly == "" {
			bodyOnly = body
		}
	}
	ct := sess.AudioMeta.ContentType
	if ct == "" {
		ct = "audio/wav"
	}
	analysis.Prosody = fluency.EstimateProsody(audio, ct)
	th := s.currentThresholds(ctx, sess.TenantID)
	bodyTokens := bodyTokensOf(analysis.Tokens)
	elapsed := analysis.Metrics.ElapsedS
	if dur := fluency.AudioDurationS(audio, ct); dur > 0 || elapsed <= 0 {
		elapsed = fluency.ReadingElapsed(sess.AssessmentType, bodyTokens, dur)
	}
	bodyTokens = fluency.ReadingTokens(sess.AssessmentType, bodyTokens)
	analysis.Metrics = fluency.ComputeMetrics(bodyTokens, elapsed, th.Values.RulesFor(sess.Grade))
	sess.AudioMeta.DurationS = fluency.AudioDurationS(audio, ct)
	priority := analysis.Classification.NeedsPriorityReview || containsFlag(analysis.Flags, "overlapping_speech") || hasRegionalVariation(analysis.Tokens)
	analysis.Classification = fluency.Classify(fluency.ClassifyInput{
		Grade: sess.Grade, AccuracyPct: analysis.Metrics.AccuracyPct, PCPM: analysis.Metrics.PCPM,
		Prosody: analysis.Prosody.SuggestedLevel, CompleteSentences: fluency.CountCompleteSentences(bodyOnly, bodyTokens),
		TextSentences: fluency.CountSentences(bodyOnly),
		OmissionRate:  analysis.Metrics.OmissionRate, SyllabificationRate: analysis.Metrics.SyllabificationRate,
		AIConfidence: analysis.Prosody.Confidence, NeedsPriorityReview: priority,
		WordList: fluency.NormalizeKind(sess.AssessmentType) == fluency.MaterialWords,
	}, th.Values)
	if err := s.repo.UpdateFluencySession(ctx, sess); err != nil {
		return nil, err
	}
	if err := s.ApplyCompleted(ctx, sess.TenantID, sess.ID, analysis); err != nil {
		return nil, err
	}
	return s.repo.FindFluencySession(ctx, sess.TenantID, sess.ID)
}

// Reprocess retoma manualmente uma sessão em dead_letter.
func (s *Service) Reprocess(ctx context.Context, actor lessonplan.Actor, sessionID string) (*fluency.Session, error) {
	if actor.Role == lessonplan.RoleStudent {
		return nil, lessonplan.Forbidden("o aluno não reprocessa a sessão")
	}
	sess, err := s.repo.FindFluencySession(ctx, actor.TenantID, sessionID)
	if err != nil {
		return nil, err
	}
	if err := s.authorizeReview(ctx, actor, sess); err != nil {
		return nil, err
	}
	if !s.AnalysisAvailable() {
		return nil, lessonplan.Conflict("a análise de leitura está indisponível no momento")
	}
	if sess.AudioMeta.ObjectKey == "" {
		return nil, lessonplan.Conflict("áudio indisponível para reprocessar")
	}
	if err := s.checkCreditCeiling(ctx, sess.TenantID, sess.ClassID, sess.WindowID); err != nil {
		return nil, err
	}
	if err := sess.ResumeDeadLetter(s.clock.Now()); err != nil {
		return nil, err
	}
	sess.CreditReserved = true
	if sess.CreditLedgerRef == "" {
		sess.CreditLedgerRef = s.ids.NewID("crd")
	}
	audio, _, err := s.blobs.Get(ctx, sess.AudioMeta.ObjectKey)
	if err != nil {
		return nil, err
	}
	body, _, err := s.sessionMaterial(ctx, sess)
	if err != nil {
		return nil, err
	}
	return s.runPipeline(ctx, sess, audio, body)
}

// ProcessQueued dispara o pipeline das sessões em audio_validated.
func (s *Service) ProcessQueued(ctx context.Context) error {
	if !s.AnalysisAvailable() {
		return nil
	}
	list, err := s.repo.ListFluencySessionsByState(ctx, fluency.StateAudioValidated)
	if err != nil {
		return err
	}
	for _, sess := range list {
		if sess.AudioMeta.ObjectKey == "" {
			continue
		}
		audio, _, err := s.blobs.Get(ctx, sess.AudioMeta.ObjectKey)
		if err != nil {
			return err
		}
		body, _, err := s.sessionMaterial(ctx, sess)
		if err != nil {
			return err
		}
		if _, err := s.runPipeline(ctx, sess, audio, body); err != nil {
			continue
		}
	}
	return nil
}

// RetryFailed retoma sessões em failed_retryable com backoff.
func (s *Service) RetryFailed(ctx context.Context) error {
	if !s.AnalysisAvailable() {
		return nil
	}
	list, err := s.repo.ListFluencySessionsByState(ctx, fluency.StateFailedRetryable)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	for _, sess := range list {
		if sess.ExhaustedRetries() {
			sess.MarkDeadLetter(now)
			_ = s.repo.InsertFluencyAudit(ctx, fluency.AuditLog{
				ID: s.ids.NewID("aud"), TenantID: sess.TenantID, SessionID: sess.ID, ActorID: "system", ActorRole: "ops",
				Action: "dead_letter", Timestamp: now,
			})
			s.notifyDeadLetter(ctx, sess)
			if err := s.repo.UpdateFluencySession(ctx, sess); err != nil {
				return err
			}
			continue
		}
		if !sess.ReadyToRetry(now) {
			continue
		}
		if err := sess.ResumeAfterFailure(now); err != nil {
			return err
		}
		audio, _, err := s.blobs.Get(ctx, sess.AudioMeta.ObjectKey)
		if err != nil {
			return err
		}
		body, _, err := s.sessionMaterial(ctx, sess)
		if err != nil {
			return err
		}
		if _, err := s.runPipeline(ctx, sess, audio, body); err != nil {
			continue
		}
	}
	return nil
}

// GetTextVersion devolve a versão imutável para leitura.
func (s *Service) GetTextVersion(ctx context.Context, actor lessonplan.Actor, versionID string) (*fluency.TextVersion, error) {
	if actor.Role == lessonplan.RoleStudent {
		list, err := s.repo.ListFluencySessions(ctx, actor.TenantID, ports.FluencySessionFilter{StudentRef: actor.UserID})
		if err != nil {
			return nil, err
		}
		allowed := false
		for _, sess := range list {
			if sess.TextVersionID == versionID && (sess.State == fluency.StateCreated || sess.State == fluency.StateInvalidAudio) {
				allowed = true
				break
			}
		}
		if !allowed {
			return nil, lessonplan.Forbidden("o aluno só lê o texto da própria sessão")
		}
	}
	return s.repo.FindTextVersion(ctx, actor.TenantID, versionID)
}

// Playback devolve o áudio para revisão docente. Aluno não acessa.
func (s *Service) Playback(ctx context.Context, actor lessonplan.Actor, sessionID string) ([]byte, string, error) {
	sess, err := s.ReviewView(ctx, actor, sessionID)
	if err != nil {
		return nil, "", err
	}
	if sess.AudioMeta.ObjectKey == "" {
		return nil, "", lessonplan.NotFound("áudio já expurgado")
	}
	if s.blockCoordAudio && (actor.Role == lessonplan.RoleCoordinator || actor.Role == lessonplan.RoleDirector) {
		return nil, "", lessonplan.Forbidden("a política da escola bloqueia o áudio bruto para a gestão")
	}
	return s.blobs.Get(ctx, sess.AudioMeta.ObjectKey)
}

// Dashboard agrega cobertura e faixas, sem ranking de alunos.
func (s *Service) Dashboard(ctx context.Context, actor lessonplan.Actor, classID string) (map[string]any, error) {
	if actor.Role == lessonplan.RoleStudent {
		return nil, lessonplan.Forbidden("o aluno não vê o painel")
	}
	list, err := s.ListSessions(ctx, actor, classID)
	if err != nil {
		return nil, err
	}
	tiers := map[string]int{}
	consolidated := 0
	reserved := 0
	for _, sess := range list {
		if sess.CreditReserved {
			reserved++
		}
		if sess.State == fluency.StateConsolidated || sess.State == fluency.StateAudioPurged {
			consolidated++
			tier := ""
			if sess.FinalSnapshot != nil {
				tier = string(sess.FinalSnapshot.Classification.DecidedTier())
			}
			tiers[tier]++
		}
	}
	alert := budgetAlert(reserved, s.creditBudget)
	if classAlert := s.classBudgetAlert(list); classAlert == "budget_blocked" || (classAlert == "budget_warning" && alert == "") {
		alert = classAlert
	}
	byWindow := map[string]map[string]any{}
	for _, sess := range list {
		w := sess.WindowID
		if w == "" {
			w = "sem_janela"
		}
		row, ok := byWindow[w]
		if !ok {
			row = map[string]any{"window_id": w, "sessions": 0, "consolidated": 0, "tiers": map[string]int{}}
			byWindow[w] = row
		}
		row["sessions"] = row["sessions"].(int) + 1
		if sess.State == fluency.StateConsolidated || sess.State == fluency.StateAudioPurged {
			row["consolidated"] = row["consolidated"].(int) + 1
			tier := ""
			if sess.FinalSnapshot != nil {
				tier = string(sess.FinalSnapshot.Classification.DecidedTier())
			}
			tm := row["tiers"].(map[string]int)
			tm[tier]++
		}
	}
	evolution := make([]map[string]any, 0, len(byWindow))
	for _, row := range byWindow {
		evolution = append(evolution, row)
	}
	return map[string]any{
		"sessions": len(list), "consolidated": consolidated, "tiers": tiers,
		"credits_reserved": reserved, "credit_budget": s.creditBudget, "cost_alert": alert,
		"evolution": evolution,
	}, nil
}

// ProgressReading é um ponto da ficha de leitura do aluno.
type ProgressReading struct {
	ID                  string    `json:"id"`
	CreatedAt           time.Time `json:"created_at"`
	WindowID            string    `json:"window_id"`
	AssessmentType      string    `json:"assessment_type"`
	State               string    `json:"state"`
	Consolidated        bool      `json:"consolidated"`
	Tier                string    `json:"tier,omitempty"`
	AccuracyPct         float64   `json:"accuracy_pct"`
	PPM                 float64   `json:"ppm"`
	PCPM                float64   `json:"pcpm"`
	SyllabificationRate float64   `json:"syllabification_rate"`
	OmissionRate        float64   `json:"omission_rate"`
	RepetitionRate      float64   `json:"repetition_rate"`
	SelfCorrectionRate  float64   `json:"self_correction_rate"`
	HesitationRate      float64   `json:"hesitation_rate"`
	ProsodyLevel        int       `json:"prosody_level,omitempty"`
}

// StudentProgressView é a ficha de leitura de um aluno numa turma.
type StudentProgressView struct {
	StudentRef string            `json:"student_ref"`
	ClassID    string            `json:"class_id"`
	Readings   []ProgressReading `json:"readings"`
}

// StudentProgress devolve as leituras do aluno na turma, sem ranking.
func (s *Service) StudentProgress(ctx context.Context, actor lessonplan.Actor, studentRef, classID string) (*StudentProgressView, error) {
	if actor.Role == lessonplan.RoleStudent {
		return nil, lessonplan.Forbidden("o aluno não vê a ficha de leitura")
	}
	studentRef = strings.TrimSpace(studentRef)
	classID = strings.TrimSpace(classID)
	if studentRef == "" || classID == "" {
		return nil, lessonplan.Invalid("informe o aluno e a turma")
	}
	if err := s.authorizeReview(ctx, actor, &fluency.Session{ClassID: classID, TenantID: actor.TenantID}); err != nil {
		return nil, err
	}
	list, err := s.repo.ListFluencySessions(ctx, actor.TenantID, ports.FluencySessionFilter{
		ClassID: classID, StudentRef: studentRef,
	})
	if err != nil {
		return nil, err
	}
	out := make([]ProgressReading, 0, len(list))
	for _, sess := range list {
		if sess.State == fluency.StateCancelled {
			continue
		}
		out = append(out, progressReading(sess))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID < out[j].ID
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return &StudentProgressView{StudentRef: studentRef, ClassID: classID, Readings: out}, nil
}

func progressReading(sess *fluency.Session) ProgressReading {
	row := ProgressReading{
		ID: sess.ID, CreatedAt: sess.CreatedAt, WindowID: sess.WindowID,
		AssessmentType: string(fluency.NormalizeKind(sess.AssessmentType)),
		State:          string(sess.State),
		Consolidated:   sess.State == fluency.StateConsolidated || sess.State == fluency.StateAudioPurged,
	}
	src := sess.Current
	if row.Consolidated && sess.FinalSnapshot != nil {
		src = sess.FinalSnapshot
	}
	if src == nil {
		return row
	}
	row.Tier = string(src.Classification.DecidedTier())
	row.AccuracyPct = src.Metrics.AccuracyPct
	row.PPM = src.Metrics.PPM
	row.PCPM = src.Metrics.PCPM
	row.SyllabificationRate = src.Metrics.SyllabificationRate
	row.OmissionRate = src.Metrics.OmissionRate
	row.RepetitionRate = src.Metrics.RepetitionRate
	row.SelfCorrectionRate = src.Metrics.SelfCorrectionRate
	row.HesitationRate = src.Metrics.HesitationRate
	row.ProsodyLevel = src.Prosody.SuggestedLevel
	return row
}

// AutoConsolidateDue aplica o aceite tácito quando configurado.
func (s *Service) AutoConsolidateDue(ctx context.Context) error {
	if s.autoDays <= 0 {
		return nil
	}
	list, err := s.repo.ListFluencySessionsByState(ctx, fluency.StatePendingTeacherReview)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	for _, sess := range list {
		if sess.Current == nil || sess.Current.Classification.NeedsPriorityReview {
			continue
		}
		th := s.currentThresholds(ctx, sess.TenantID)
		if sess.Current.Prosody.Confidence < th.Values.LowConfidence {
			continue
		}
		if now.Sub(sess.UpdatedAt) < time.Duration(s.autoDays)*24*time.Hour {
			continue
		}
		if err := sess.Consolidate(now, true); err != nil {
			continue
		}
		sess.PurgeAt = now.Add(s.ttl)
		if err := s.repo.UpdateFluencySession(ctx, sess); err != nil {
			return err
		}
	}
	return nil
}

// Cancel descarta rascunho incompleto.
func (s *Service) Cancel(ctx context.Context, actor lessonplan.Actor, sessionID string) (*fluency.Session, error) {
	sess, err := s.loadWritable(ctx, actor, sessionID)
	if err != nil {
		return nil, err
	}
	if err := sess.Cancel(s.clock.Now()); err != nil {
		return nil, err
	}
	return sess, s.repo.UpdateFluencySession(ctx, sess)
}

// ExpireStale marca sessões created antigas como expired e estorna o crédito.
func (s *Service) ExpireStale(ctx context.Context) error {
	list, err := s.repo.ListFluencySessionsByState(ctx, fluency.StateCreated)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	for _, sess := range list {
		if now.Sub(sess.CreatedAt) < s.sessionTTL {
			continue
		}
		sess.State = fluency.StateExpired
		sess.CreditReserved = false
		sess.UpdatedAt = now
		if err := s.repo.UpdateFluencySession(ctx, sess); err != nil {
			return err
		}
	}
	return nil
}

// IssueUploadURL gera URL assinada de upload com TTL.
func (s *Service) IssueUploadURL(ctx context.Context, actor lessonplan.Actor, sessionID string) (UploadTicket, error) {
	sess, err := s.loadWritable(ctx, actor, sessionID)
	if err != nil {
		return UploadTicket{}, err
	}
	if err := sess.AllowReading(s.clock.Now()); err != nil {
		return UploadTicket{}, err
	}
	exp := s.clock.Now().Add(15 * time.Minute)
	sig := SignUpload(s.uploadSecret, sess.TenantID, sess.ID, exp)
	return UploadTicket{
		URL: "/v1/fluency/sessions/" + sess.ID + "/audio", Method: "PUT",
		Signature: sig, ExpiresAt: exp, TenantID: sess.TenantID,
	}, nil
}

// VerifyUploadTicket confere a URL assinada.
func (s *Service) VerifyUploadTicket(tenantID, sessionID, sig string, exp time.Time) bool {
	return VerifyUpload(s.uploadSecret, tenantID, sessionID, sig, exp, s.clock.Now())
}

func (s *Service) checkCreditCeiling(ctx context.Context, tenantID, classID, windowID string) error {
	if s.creditBudget <= 0 && s.classCreditBudget <= 0 {
		return nil
	}
	list, err := s.repo.ListFluencySessions(ctx, tenantID, ports.FluencySessionFilter{WindowID: windowID})
	if err != nil {
		return err
	}
	school, class := 0, 0
	for _, sess := range list {
		if !sess.CreditReserved {
			continue
		}
		school++
		if sess.ClassID == classID {
			class++
		}
	}
	if s.classCreditBudget > 0 && class >= s.classCreditBudget {
		return lessonplan.Conflict("teto de créditos de IA da turma na janela atingido")
	}
	if s.creditBudget > 0 && school >= s.creditBudget {
		return lessonplan.Conflict("teto de créditos de IA da janela atingido")
	}
	return nil
}

func (s *Service) classBudgetAlert(list []*fluency.Session) string {
	if s.classCreditBudget <= 0 {
		return ""
	}
	byClass := map[string]int{}
	for _, sess := range list {
		if sess.CreditReserved {
			byClass[sess.ClassID]++
		}
	}
	alert := ""
	for _, n := range byClass {
		got := budgetAlert(n, s.classCreditBudget)
		if got == "budget_blocked" {
			return got
		}
		if got == "budget_warning" {
			alert = got
		}
	}
	return alert
}

func budgetAlert(reserved, budget int) string {
	if budget <= 0 {
		return ""
	}
	pct := float64(reserved) / float64(budget)
	if pct >= 1 {
		return "budget_blocked"
	}
	if pct >= 0.8 {
		return "budget_warning"
	}
	return ""
}

func (s *Service) refund(sess *fluency.Session) {
	sess.CreditReserved = false
	sess.CreditSettled = false
}

func canCurate(actor lessonplan.Actor) bool {
	return actor.Role == lessonplan.RoleAdmin || actor.Role == lessonplan.RoleDirector
}

func (s *Service) notifyDeadLetter(ctx context.Context, sess *fluency.Session) {
	if s.notes == nil {
		return
	}
	recipients := map[string]bool{}
	if s.classes != nil {
		teachers, err := s.classes.TeachersOfClass(ctx, sess.TenantID, sess.ClassID)
		if err == nil {
			for _, id := range teachers {
				recipients[id] = true
			}
		}
	}
	if s.operators != nil {
		ops, err := s.operators.SchoolOperators(ctx, sess.TenantID)
		if err == nil {
			for _, id := range ops {
				recipients[id] = true
			}
		}
	}
	now := s.clock.Now()
	for userID := range recipients {
		if userID == "" {
			continue
		}
		_, _ = s.notes.AddNotification(ctx, &notification.Notification{
			TenantID: sess.TenantID, UserID: userID, Key: "fluency-dead-letter:" + sess.ID,
			Kind: notification.KindFluencyDeadLetter, Title: "Leitura precisa reprocessar",
			Body:   "A análise da sessão esgotou as tentativas e aguarda reprocessamento.",
			Reason: "A sessão foi para dead_letter.", Link: "/fluencia/sessoes/" + sess.ID,
			CreatedAt: now, UpdatedAt: now,
		})
	}
}

func bodyTokensOf(tokens []fluency.Token) []fluency.Token {
	var out []fluency.Token
	for _, tok := range tokens {
		if tok.SectionType == "title" {
			continue
		}
		out = append(out, tok)
	}
	if len(out) == 0 {
		return tokens
	}
	return out
}

func hasRegionalVariation(tokens []fluency.Token) bool {
	for _, tok := range tokens {
		for _, f := range tok.Flags {
			if f == "regional_variation" {
				return true
			}
		}
	}
	return false
}

func firstFlag(q fluency.AudioQuality) string {
	if len(q.Flags) > 0 {
		return q.Flags[0]
	}
	return "invalid_audio"
}

func expectedReading(ver *fluency.TextVersion) string {
	return joinTitleBody(fluency.NormalizeKind(ver.Kind), ver.Title, ver.Body)
}

// joinTitleBody monta "título\ncorpo" para o analisador. Sem título, a primeira
// linha vai vazia: senão o primeiro parágrafo do corpo passaria por título e
// ficaria fora das métricas.
func joinTitleBody(kind fluency.MaterialKind, title, body string) string {
	if kind == fluency.MaterialWords {
		return body
	}
	return strings.TrimSpace(title) + "\n" + body
}

type sessionMaterial struct {
	TextVersionID string
	Kind          fluency.MaterialKind
	Title         string
	Body          string
	Words         []string
}

func (s *Service) resolveSessionMaterial(ctx context.Context, tenantID string, in CreateSessionInput) (sessionMaterial, error) {
	typedWords := fluency.NormalizeKind(in.AssessmentType) == fluency.MaterialWords && strings.TrimSpace(in.TextVersionID) == ""
	if typedWords || (strings.TrimSpace(in.TextVersionID) == "" && len(in.Words) > 0) {
		words, err := fluency.ParseWordList(strings.Join(in.Words, "\n"))
		if err != nil {
			return sessionMaterial{}, err
		}
		return sessionMaterial{Kind: fluency.MaterialWords, Body: strings.Join(words, "\n"), Words: words}, nil
	}
	typedText := strings.TrimSpace(in.TextVersionID) == "" && (strings.TrimSpace(in.Text) != "" || in.AssessmentType == fluency.MaterialText)
	if typedText {
		body := strings.TrimSpace(in.Text)
		if body == "" {
			return sessionMaterial{}, lessonplan.Invalid("o texto não pode ser vazio", lessonplan.FieldError{Field: "text", Reason: "required"})
		}
		return sessionMaterial{Kind: fluency.MaterialText, Body: body}, nil
	}
	ver, err := s.repo.FindTextVersion(ctx, tenantID, in.TextVersionID)
	if err != nil {
		return sessionMaterial{}, err
	}
	kind := fluency.NormalizeKind(ver.Kind)
	out := sessionMaterial{TextVersionID: ver.TextVersionID, Kind: kind, Title: ver.Title, Body: ver.Body}
	if kind == fluency.MaterialWords {
		words, err := fluency.ParseWordList(ver.Body)
		if err != nil {
			return sessionMaterial{}, err
		}
		out.Body = strings.Join(words, "\n")
		out.Words = words
	}
	return out, nil
}

func (s *Service) sessionMaterial(ctx context.Context, sess *fluency.Session) (string, fluency.MaterialKind, error) {
	kind := fluency.NormalizeKind(sess.AssessmentType)
	if strings.TrimSpace(sess.MaterialBody) != "" {
		return joinTitleBody(kind, sess.MaterialTitle, sess.MaterialBody), kind, nil
	}
	ver, err := s.repo.FindTextVersion(ctx, sess.TenantID, sess.TextVersionID)
	if err != nil {
		return "", kind, err
	}
	return expectedReading(ver), fluency.NormalizeKind(ver.Kind), nil
}

func (s *Service) sessionBody(ctx context.Context, sess *fluency.Session) (string, error) {
	if strings.TrimSpace(sess.MaterialBody) != "" {
		return sess.MaterialBody, nil
	}
	ver, err := s.repo.FindTextVersion(ctx, sess.TenantID, sess.TextVersionID)
	if err != nil {
		return "", err
	}
	return ver.Body, nil
}

func sortReviewQueue(list []*fluency.Session) {
	for i := 0; i < len(list); i++ {
		for j := i + 1; j < len(list); j++ {
			pi := list[i].Current != nil && list[i].Current.Classification.NeedsPriorityReview
			pj := list[j].Current != nil && list[j].Current.Classification.NeedsPriorityReview
			if !pi && pj {
				list[i], list[j] = list[j], list[i]
			}
		}
	}
}
