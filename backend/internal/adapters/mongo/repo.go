// Package mongo implementa ports.Repository sobre MongoDB.
package mongo

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Nomes das coleções — ver data-model.md.
const (
	CollPlans    = "lesson_plans"
	CollVersions = "lesson_plan_versions"
)

// Repo é o repositório MongoDB.
type Repo struct {
	// Letramento (SPEC-023): coleções em adapters/mongo/literacy.go.
	lit               literacyColls
	flu               fluencyColls
	plans             *mongo.Collection
	versions          *mongo.Collection
	classes           *mongo.Collection
	settings          *mongo.Collection
	avatars           *mongo.Collection
	terms             *mongo.Collection
	closures          *mongo.Collection
	results           *mongo.Collection
	events            *mongo.Collection
	attendance        *mongo.Collection
	questions         *mongo.Collection
	assessments       *mongo.Collection
	materials         *mongo.Collection
	submissions       *mongo.Collection
	observations      *mongo.Collection
	interventions     *mongo.Collection
	snoozes           *mongo.Collection
	kits              *mongo.Collection
	investigations    *mongo.Collection
	suggestions       *mongo.Collection
	skillLinks        *mongo.Collection
	quizzes           *mongo.Collection
	quizImages        *mongo.Collection
	answerSheets      *mongo.Collection
	scanBatches       *mongo.Collection
	scanPages         *mongo.Collection
	liveSessions      *mongo.Collection
	livePlayers       *mongo.Collection
	liveAnswers       *mongo.Collection
	users             *mongo.Collection
	refresh           *mongo.Collection
	accessDeny        *mongo.Collection
	invites           *mongo.Collection
	schools           *mongo.Collection
	operators         *mongo.Collection
	audit             *mongo.Collection
	fxRates           *mongo.Collection
	aiRoutes          *mongo.Collection
	modelPrices       *mongo.Collection
	aiUsage           *mongo.Collection
	aiCallLog         *mongo.Collection
	aiThreads         *mongo.Collection
	handoffs          *mongo.Collection
	idempotent        *mongo.Collection
	opsErrors         *mongo.Collection
	opsClientErrors   *mongo.Collection
	schoolAudit       *mongo.Collection
	notificationReads *mongo.Collection
	notifications     *mongo.Collection
	guardianLinks     *mongo.Collection
	topups            *mongo.Collection
	packs             *mongo.Collection
	packUses          *mongo.Collection
}

// NewRepo monta o repositório a partir de um banco já conectado.
func NewRepo(db *mongo.Database) *Repo {
	return &Repo{
		plans:             db.Collection(CollPlans),
		fxRates:           db.Collection(CollFXRates),
		aiRoutes:          db.Collection(CollAIRoutes),
		modelPrices:       db.Collection(CollModelPrices),
		versions:          db.Collection(CollVersions),
		classes:           db.Collection(CollClasses),
		settings:          db.Collection(CollSettings),
		avatars:           db.Collection(CollAvatars),
		terms:             db.Collection(CollSchoolTerms),
		closures:          db.Collection(CollPeriodClosures),
		results:           db.Collection(CollPeriodResults),
		events:            db.Collection(CollCalendarEvents),
		attendance:        db.Collection(CollAttendanceSessions),
		questions:         db.Collection(CollQuestions),
		assessments:       db.Collection(CollAssessments),
		materials:         db.Collection(CollMaterials),
		submissions:       db.Collection(CollSubmissions),
		observations:      db.Collection(CollObservations),
		interventions:     db.Collection(CollInterventions),
		snoozes:           db.Collection(CollNextStepSnoozes),
		kits:              db.Collection(CollInvestigationKits),
		investigations:    db.Collection(CollInvestigations),
		suggestions:       db.Collection(CollInterventionSuggestions),
		skillLinks:        db.Collection(CollSkillLinks),
		lit:               newLiteracyColls(db),
		flu:               newFluencyColls(db),
		quizzes:           db.Collection(CollQuizzes),
		quizImages:        db.Collection(CollQuizImages),
		answerSheets:      db.Collection(CollAnswerSheets),
		scanBatches:       db.Collection(CollScanBatches),
		scanPages:         db.Collection(CollScanPages),
		liveSessions:      db.Collection(CollLiveSessions),
		livePlayers:       db.Collection(CollLivePlayers),
		liveAnswers:       db.Collection(CollLiveAnswers),
		users:             db.Collection(CollUsers),
		refresh:           db.Collection(CollRefreshSessions),
		accessDeny:        db.Collection(CollAccessDenylist),
		invites:           db.Collection(CollInvites),
		schools:           db.Collection(CollSchools),
		operators:         db.Collection(CollOperators),
		audit:             db.Collection(CollAuditLog),
		aiUsage:           db.Collection(CollAIUsage),
		aiCallLog:         db.Collection(CollAICallLog),
		aiThreads:         db.Collection(CollAIChatThreads),
		handoffs:          db.Collection(CollHandoffs),
		idempotent:        db.Collection(CollIdempotentRequests),
		opsErrors:         db.Collection(CollOpsErrorEvents),
		opsClientErrors:   db.Collection(CollOpsClientErrors),
		schoolAudit:       db.Collection(CollSchoolAudit),
		notificationReads: db.Collection(CollNotificationReads),
		notifications:     db.Collection(CollNotifications),
		guardianLinks:     db.Collection(CollGuardianLinks),
		topups:            db.Collection(CollAnthropicTopups),
		packs:             db.Collection(CollLiteracyPacks),
		packUses:          db.Collection(CollLiteracyPackUses),
	}
}

// Connect abre a conexão e verifica que o servidor responde.
//
// Falhar aqui é melhor que subir a API e descobrir o problema na primeira
// requisição do professor.
func Connect(ctx context.Context, uri, dbName string, opts ...ConnectOption) (*mongo.Client, *mongo.Database, error) {
	clientOpts := options.Client().ApplyURI(uri)
	for _, opt := range opts {
		opt(clientOpts)
	}
	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		return nil, nil, fmt.Errorf("mongo: conectar: %w", err)
	}
	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(ctx)
		return nil, nil, fmt.Errorf("mongo: ping: %w", err)
	}
	return client, client.Database(dbName), nil
}

// EnsureIndexes cria os índices de data-model.md. Idempotente.
func (r *Repo) EnsureIndexes(ctx context.Context) error {
	planIdx := []mongo.IndexModel{
		{ // 1 — listagem do professor
			Keys: bson.D{
				{Key: "tenant_id", Value: 1}, {Key: "owner_id", Value: 1},
				{Key: "status", Value: 1}, {Key: "updated_at", Value: -1},
			},
		},
		{ // 2 — listagem do coordenador/admin
			Keys: bson.D{
				{Key: "tenant_id", Value: 1}, {Key: "status", Value: 1},
				{Key: "updated_at", Value: -1},
			},
		},
		{ // 3 — compartilhados comigo
			Keys: bson.D{
				{Key: "tenant_id", Value: 1}, {Key: "shares.target", Value: 1},
				{Key: "shares.target_id", Value: 1},
			},
		},
		{ // 4 — busca
			Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "search_terms", Value: 1}},
		},
		{ // 5 — filtros de disciplina/série/ano
			Keys: bson.D{
				{Key: "tenant_id", Value: 1}, {Key: "info.subject", Value: 1},
				{Key: "info.grade", Value: 1}, {Key: "year", Value: 1},
			},
		},
		{ // 6 — filtro por turma
			Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "info.class_ids", Value: 1}},
		},
		{ // 7 — varredura de purga; esparso porque só a lixeira tem purge_after
			Keys:    bson.D{{Key: "purge_after", Value: 1}},
			Options: options.Index().SetSparse(true),
		},
	}
	if _, err := r.plans.Indexes().CreateMany(ctx, planIdx); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollPlans, err)
	}

	versionIdx := []mongo.IndexModel{
		{ // único: impede dois snapshots com o mesmo número (BR-09)
			Keys:    bson.D{{Key: "plan_id", Value: 1}, {Key: "number", Value: -1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "created_at", Value: -1}},
		},
	}
	if _, err := r.versions.Indexes().CreateMany(ctx, versionIdx); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollVersions, err)
	}

	classIdx := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "tenant_id", Value: 1}, {Key: "owner_id", Value: 1}, {Key: "name", Value: 1},
			},
		},
	}
	// Turmas do professor pelo vínculo (F1-02).
	classIdx = append(classIdx, mongo.IndexModel{Keys: bson.D{
		{Key: "tenant_id", Value: 1}, {Key: "teachers.teacher_id", Value: 1}, {Key: "name", Value: 1},
	}})
	if _, err := r.classes.Indexes().CreateMany(ctx, classIdx); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollClasses, err)
	}
	if _, err := r.migrateClassTeachers(ctx); err != nil {
		return fmt.Errorf("mongo: migração dos vínculos das turmas (F1-02): %w", err)
	}
	if _, err := r.migrateClassYear(ctx); err != nil {
		return fmt.Errorf("mongo: migração do ano letivo das turmas (F1-18): %w", err)
	}
	if _, err := r.settings.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tenant_id", Value: 1}, {Key: "user_id", Value: 1}},
		Options: options.Index().SetUnique(true),
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollSettings, err)
	}
	if _, err := r.avatars.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tenant_id", Value: 1}, {Key: "user_id", Value: 1}},
		Options: options.Index().SetUnique(true),
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollAvatars, err)
	}
	if _, err := r.terms.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tenant_id", Value: 1}, {Key: "year", Value: 1}},
		Options: options.Index().SetUnique(true),
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollSchoolTerms, err)
	}
	if err := r.ensureGradebookIndexes(ctx); err != nil {
		return fmt.Errorf("mongo: índices do boletim: %w", err)
	}
	if err := r.migrateRecordSubjects(ctx); err != nil {
		return fmt.Errorf("mongo: migração da disciplina na chamada e no fechamento (F1-02): %w", err)
	}
	if _, err := r.events.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "owner_id", Value: 1}, {Key: "starts_at", Value: 1}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollCalendarEvents, err)
	}
	// Visão do aluno: eventos das turmas (M3).
	if _, err := r.events.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "class_id", Value: 1}, {Key: "starts_at", Value: 1}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollCalendarEvents, err)
	}
	// Aulas de um plano (P1.1).
	if _, err := r.events.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "ref_type", Value: 1}, {Key: "ref_id", Value: 1}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollCalendarEvents, err)
	}
	// F1-02: chamada por disciplina; o índice único antigo (turma + data)
	// impediria a chamada da segunda disciplina no mesmo dia.
	dropIndexIfExists(ctx, r.attendance, "tenant_id_1_class_id_1_date_-1")
	if _, err := r.attendance.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tenant_id", Value: 1}, {Key: "class_id", Value: 1}, {Key: "subject", Value: 1}, {Key: "date", Value: -1}},
		Options: options.Index().SetUnique(true),
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollAttendanceSessions, err)
	}
	if _, err := r.questions.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "owner_id", Value: 1}, {Key: "updated_at", Value: -1}}},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "subject", Value: 1}, {Key: "grade", Value: 1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollQuestions, err)
	}
	if _, err := r.assessments.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "owner_id", Value: 1}, {Key: "status", Value: 1}, {Key: "updated_at", Value: -1}}},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "subject", Value: 1}, {Key: "grade", Value: 1}}},
		// Histórico de avaliações da turma (F1-05).
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "class_ids", Value: 1}, {Key: "updated_at", Value: -1}}},
		{
			Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "owner_id", Value: 1}, {Key: "idempotency_key", Value: 1}},
			Options: options.Index().SetUnique(true).SetPartialFilterExpression(bson.M{
				"idempotency_key": bson.M{"$type": "string", "$gt": ""},
			}),
		},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollAssessments, err)
	}
	if _, err := r.materials.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "owner_id", Value: 1}, {Key: "status", Value: 1}, {Key: "updated_at", Value: -1}}},
		// Materiais de um plano de aula (editor do plano).
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "source_plan_id", Value: 1}, {Key: "updated_at", Value: -1}}},
		{
			Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "owner_id", Value: 1}, {Key: "idempotency_key", Value: 1}},
			Options: options.Index().SetUnique(true).SetPartialFilterExpression(bson.M{
				"idempotency_key": bson.M{"$type": "string", "$gt": ""},
			}),
		},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollMaterials, err)
	}
	if _, err := r.submissions.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "owner_id", Value: 1}, {Key: "assessment_id", Value: 1}, {Key: "status", Value: 1}}}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollSubmissions, err)
	}
	// Indicadores (F1-08): os envios das avaliações do recorte, de todos os professores.
	if _, err := r.submissions.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "assessment_id", Value: 1}}}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollSubmissions, err)
	}
	if err := r.ensureObservationIndexes(ctx); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollObservations, err)
	}
	if err := r.ensureInterventionIndexes(ctx); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollInterventions, err)
	}
	if err := r.ensureRadarIndexes(ctx); err != nil {
		return fmt.Errorf("mongo: índices do Radar: %w", err)
	}
	if err := r.ensureNextStepIndexes(ctx); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollNextStepSnoozes, err)
	}
	if err := r.ensureSkillFactIndexes(ctx); err != nil {
		return fmt.Errorf("mongo: índices de %s (desempenho por habilidade): %w", CollSubmissions, err)
	}
	if err := r.ensureFluencyIndexes(ctx); err != nil {
		return err
	}
	if err := r.ensureLiteracyIndexes(ctx); err != nil {
		return err
	}
	if err := r.ensureQuizIndexes(ctx); err != nil {
		return err
	}
	if err := r.ensureLiveIndexes(ctx); err != nil {
		return err
	}
	if err := r.ensureScanIndexes(ctx); err != nil {
		return err
	}
	if err := r.ensureIdentityIndexes(ctx); err != nil {
		return err
	}
	if err := r.ensureBackofficeIndexes(ctx); err != nil {
		return err
	}
	if err := r.ensureUsageIndexes(ctx); err != nil {
		return err
	}
	if err := r.ensurePackIndexes(ctx); err != nil {
		return err
	}
	if err := r.ensureStudentIndexes(ctx); err != nil {
		return err
	}
	if err := r.ensureContractIndexes(ctx); err != nil {
		return err
	}
	if err := r.ensureIdempotencyIndexes(ctx); err != nil {
		return err
	}
	if err := r.ensureOpsIndexes(ctx); err != nil {
		return err
	}
	if err := r.ensureClientErrorIndexes(ctx); err != nil {
		return err
	}
	if err := r.ensureSchoolAuditIndexes(ctx); err != nil {
		return err
	}
	if err := r.ensureOpenGradeIndexes(ctx); err != nil {
		return err
	}
	if _, err := r.refresh.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "family_id", Value: 1}}},
		{Keys: bson.D{{Key: "user_id", Value: 1}}},
		{Keys: bson.D{{Key: "expires_at", Value: 1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollRefreshSessions, err)
	}
	if _, err := r.accessDeny.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "until", Value: 1}},
		Options: options.Index().SetExpireAfterSeconds(0),
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollAccessDenylist, err)
	}
	if _, err := r.aiThreads.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tenant_id", Value: 1}, {Key: "owner_id", Value: 1}},
		Options: options.Index().SetUnique(true),
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollAIChatThreads, err)
	}
	if _, err := r.handoffs.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tenant_id", Value: 1}, {Key: "owner_id", Value: 1}, {Key: "module", Value: 1}},
		Options: options.Index().SetUnique(true),
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollHandoffs, err)
	}
	if _, err := r.notificationReads.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "owner_id", Value: 1}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollNotificationReads, err)
	}
	if _, err := r.notifications.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "user_id", Value: 1}, {Key: "created_at", Value: -1}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollNotifications, err)
	}
	// Portal dos responsáveis (F4-02): o responsável lê pelos vínculos dele;
	// a escola, pelos do aluno.
	if _, err := r.guardianLinks.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "guardian_id", Value: 1}}},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "student_id", Value: 1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollGuardianLinks, err)
	}
	return nil
}

// ------------------------------------------------------------------- planos --

// Insert grava um plano novo.
func (r *Repo) Insert(ctx context.Context, p *lessonplan.Plan) error {
	if _, err := r.plans.InsertOne(ctx, toPlanDoc(p)); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return lessonplan.Conflict("plano já existe")
		}
		return lessonplan.Internal("falha ao gravar o plano", err)
	}
	return nil
}

// Update grava sob lock otimista na revisão — FR-18, plan.md D4.
func (r *Repo) Update(ctx context.Context, p *lessonplan.Plan, expectedRevision int) error {
	// ReplaceOne, não $set: o documento é o agregado inteiro e os campos de
	// primeiro nível têm omitempty. Com $set, um campo que volta a vazio
	// (awaiting_review=false, shares=[], trashed_at=nil) some do update e o
	// Mongo mantinha o valor antigo — bug C2 do review E2E.
	doc := toPlanDoc(p)
	res, err := r.plans.ReplaceOne(ctx,
		bson.M{"_id": p.ID, "tenant_id": p.TenantID, "revision": expectedRevision},
		doc,
	)
	if err != nil {
		return lessonplan.Internal("falha ao atualizar o plano", err)
	}
	if res.MatchedCount == 1 {
		return nil
	}

	// Nada casou: ou o plano não existe, ou a revisão avançou. Distinguir os dois
	// importa porque o cliente reage de forma diferente a 404 e a 409.
	var current planDoc
	findErr := r.plans.FindOne(ctx, bson.M{"_id": p.ID, "tenant_id": p.TenantID}).Decode(&current)
	if errors.Is(findErr, mongo.ErrNoDocuments) {
		return lessonplan.NotFound("plano não encontrado")
	}
	if findErr != nil {
		return lessonplan.Internal("falha ao verificar a revisão do plano", findErr)
	}
	return lessonplan.VersionConflict(expectedRevision, current.Revision)
}

// FindByID devolve o plano do tenant — BR-08.
func (r *Repo) FindByID(ctx context.Context, tenantID, id string) (*lessonplan.Plan, error) {
	var doc planDoc
	err := r.plans.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("plano não encontrado")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar o plano", err)
	}
	return doc.toDomain(), nil
}

// Delete apaga o documento do plano.
func (r *Repo) Delete(ctx context.Context, tenantID, id string) error {
	res, err := r.plans.DeleteOne(ctx, bson.M{"_id": id, "tenant_id": tenantID})
	if err != nil {
		return lessonplan.Internal("falha ao apagar o plano", err)
	}
	if res.DeletedCount == 0 {
		return lessonplan.NotFound("plano não encontrado")
	}
	return nil
}

// CountOwned conta os planos do professor, lixeira incluída — FR-26.
func (r *Repo) CountOwned(ctx context.Context, tenantID, ownerID string) (int64, error) {
	n, err := r.plans.CountDocuments(ctx, bson.M{"tenant_id": tenantID, "owner_id": ownerID})
	if err != nil {
		return 0, lessonplan.Internal("falha ao contar os planos do professor", err)
	}
	return n, nil
}

// FindPurgeable devolve os planos com prazo de lixeira expirado — FR-25.
func (r *Repo) FindPurgeable(ctx context.Context, now time.Time, limit int) ([]*lessonplan.Plan, error) {
	ctx = CrossTenant(ctx, "job de purga da lixeira, todas as escolas")
	filter := bson.M{
		"status":      string(lessonplan.StatusTrashed),
		"purge_after": bson.M{"$lte": now},
	}
	opts := options.Find().SetSort(bson.D{{Key: "purge_after", Value: 1}})
	if limit > 0 {
		opts.SetLimit(int64(limit))
	}
	cur, err := r.plans.Find(ctx, filter, opts)
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar planos purgáveis", err)
	}
	return decodePlans(ctx, cur)
}

// List aplica visibilidade, filtros e paginação — FR-19 a FR-21.
func (r *Repo) List(ctx context.Context, actor lessonplan.Actor, q lessonplan.Query) (*lessonplan.Page, error) {
	base := r.listFilter(actor, q)

	total, err := r.plans.CountDocuments(ctx, base)
	if err != nil {
		return nil, lessonplan.Internal("falha ao contar os planos", err)
	}

	filter := base
	if q.Cursor != nil {
		// Empate por _id para que a ordenação seja total: dois planos salvos no
		// mesmo milissegundo não se perdem entre páginas.
		filter = bson.M{"$and": []bson.M{base, {"$or": []bson.M{
			{"updated_at": bson.M{"$lt": q.Cursor.UpdatedAt}},
			{"updated_at": q.Cursor.UpdatedAt, "_id": bson.M{"$lt": q.Cursor.ID}},
		}}}}
	}

	opts := options.Find().
		SetSort(bson.D{{Key: "updated_at", Value: -1}, {Key: "_id", Value: -1}}).
		SetLimit(int64(q.Limit) + 1) // +1 revela se existe página seguinte

	cur, err := r.plans.Find(ctx, filter, opts)
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar os planos", err)
	}
	items, err := decodePlans(ctx, cur)
	if err != nil {
		return nil, err
	}

	page := &lessonplan.Page{Total: total}
	if len(items) > q.Limit {
		last := items[q.Limit-1]
		page.NextCursor = lessonplan.Cursor{UpdatedAt: last.UpdatedAt, ID: last.ID}.Encode()
		items = items[:q.Limit]
	}
	page.Items = items
	return page, nil
}

// listFilter monta o filtro de visibilidade e os filtros da consulta.
func (r *Repo) listFilter(actor lessonplan.Actor, q lessonplan.Query) bson.M {
	and := []bson.M{{"tenant_id": actor.TenantID}}

	// Visibilidade — PM-02 a PM-04. Espelha Plan.Can(actor, CapView), que é a
	// regra que o memrepo aplica: as duas implementações precisam concordar.
	switch actor.Role {
	case lessonplan.RoleCoordinator, lessonplan.RoleAdmin, lessonplan.RoleDirector:
		// Enxergam todo o tenant; a coordenação com turmas atribuídas, só os
		// planos dos professores delas (F1-01b), como em Plan.Can.
		if actor.Scope != nil {
			owners := make([]string, 0, len(actor.Scope.Teachers))
			for id := range actor.Scope.Teachers {
				owners = append(owners, id)
			}
			and = append(and, bson.M{"owner_id": bson.M{"$in": owners}})
		}
		// Rascunho só aparece para coordenação e direção depois de enviado
		// para aprovação (Plan.HiddenFromSchoolView); o administrador vê tudo.
		if actor.Role != lessonplan.RoleAdmin {
			and = append(and, bson.M{"$or": []bson.M{
				{"status": bson.M{"$ne": string(lessonplan.StatusDraft)}},
				{"awaiting_review": true},
			}})
		}
	case lessonplan.RoleProfessor:
		// O papel de professor visto pela equipe Didax vale por todos eles.
		if !actor.RoleView() {
			and = append(and, bson.M{"$or": visibilityClauses(actor)})
		}
	case lessonplan.RoleStudent:
		// Aluno: só plano publicado de turma em que está matriculado.
		classIDs := actor.ClassIDs
		if classIDs == nil {
			classIDs = []string{} // $in exige array; nil viraria null
		}
		and = append(and,
			bson.M{"status": string(lessonplan.StatusPublished)},
			bson.M{"info.class_ids": bson.M{"$in": classIDs}},
		)
	default:
		// Papel desconhecido não herda visão de tenant: filtro que nada casa.
		and = append(and, bson.M{"_id": bson.M{"$exists": false}})
	}

	if len(q.Statuses) > 0 {
		statuses := make([]string, 0, len(q.Statuses))
		for _, s := range q.Statuses {
			statuses = append(statuses, string(s))
		}
		and = append(and, bson.M{"status": bson.M{"$in": statuses}})
	}
	if q.Subject != "" {
		and = append(and, bson.M{"info.subject": caseInsensitive(q.Subject)})
	}
	if q.Grade != "" {
		and = append(and, bson.M{"info.grade": caseInsensitive(q.Grade)})
	}
	if q.ClassID != "" {
		and = append(and, bson.M{"info.class_ids": q.ClassID})
	}
	if q.Year != 0 {
		and = append(and, bson.M{"year": q.Year})
	}
	if q.Origin != "" {
		and = append(and, bson.M{"origin": string(q.Origin)})
	}
	switch q.Kind {
	case lessonplan.KindAnnual:
		and = append(and, bson.M{"kind": string(lessonplan.KindAnnual)})
	case lessonplan.KindLesson:
		// Planos anteriores ao FR-38 não têm o campo e são aulas.
		and = append(and, bson.M{"kind": bson.M{"$ne": string(lessonplan.KindAnnual)}})
	}
	if q.AwaitingReview {
		and = append(and, bson.M{"awaiting_review": true})
	}
	if q.Returned {
		and = append(and, bson.M{"owner_id": actor.UserID, "awaiting_review": bson.M{"$ne": true}, "review_comment": bson.M{"$nin": bson.A{nil, ""}}})
	}
	if q.FavoriteOnly {
		and = append(and, bson.M{"favorite": true})
	}
	if q.SharedOnly {
		// "Compartilhados comigo" exclui os próprios planos.
		and = append(and,
			bson.M{"owner_id": bson.M{"$ne": actor.UserID}},
			bson.M{"$or": shareClauses(actor)},
		)
	}
	if tokens := q.SearchTokens(); len(tokens) > 0 {
		and = append(and, bson.M{"search_terms": bson.M{"$all": tokens}})
	}

	return bson.M{"$and": and}
}

// visibilityClauses são as cláusulas que tornam um plano visível a um professor:
// ser dono, ou receber compartilhamento.
func visibilityClauses(actor lessonplan.Actor) []bson.M {
	return append([]bson.M{{"owner_id": actor.UserID}}, shareClauses(actor)...)
}

func shareClauses(actor lessonplan.Actor) []bson.M {
	clauses := []bson.M{
		{"shares": bson.M{"$elemMatch": bson.M{
			"target":    string(lessonplan.ShareTargetUser),
			"target_id": actor.UserID,
		}}},
		{"shares": bson.M{"$elemMatch": bson.M{
			"target":    string(lessonplan.ShareTargetSchool),
			"target_id": actor.TenantID,
		}}},
	}
	if len(actor.ClassIDs) > 0 {
		clauses = append(clauses, bson.M{"shares": bson.M{"$elemMatch": bson.M{
			"target":    string(lessonplan.ShareTargetClass),
			"target_id": bson.M{"$in": actor.ClassIDs},
		}}})
	}
	return clauses
}

// caseInsensitive compara texto ignorando maiúsculas, com collation via regex
// ancorada — disciplina e série são digitadas pelo professor, e "matemática"
// precisa casar "Matemática".
func caseInsensitive(v string) bson.M {
	return bson.M{"$regex": "^" + regexQuote(v) + "$", "$options": "i"}
}

// regexQuote escapa os metacaracteres de regex, para que um filtro digitado não
// seja interpretado como padrão.
func regexQuote(s string) string {
	const special = `\.+*?()|[]{}^$`
	out := make([]rune, 0, len(s)*2)
	for _, r := range s {
		for _, sp := range special {
			if r == sp {
				out = append(out, '\\')
				break
			}
		}
		out = append(out, r)
	}
	return string(out)
}

func decodePlans(ctx context.Context, cur *mongo.Cursor) ([]*lessonplan.Plan, error) {
	defer func() { _ = cur.Close(ctx) }()
	var out []*lessonplan.Plan
	for cur.Next(ctx) {
		var doc planDoc
		if err := cur.Decode(&doc); err != nil {
			return nil, lessonplan.Internal("falha ao decodificar plano", err)
		}
		out = append(out, doc.toDomain())
	}
	if err := cur.Err(); err != nil {
		return nil, lessonplan.Internal("falha ao percorrer os planos", err)
	}
	return out, nil
}

// DeleteVersions apaga o histórico de um plano — FR-37.
func (r *Repo) DeleteVersions(ctx context.Context, tenantID, planID string) (int64, error) {
	res, err := r.versions.DeleteMany(ctx, bson.M{"plan_id": planID, "tenant_id": tenantID})
	if err != nil {
		return 0, lessonplan.Internal("falha ao apagar o histórico do plano", err)
	}
	return res.DeletedCount, nil
}

// ------------------------------------------------------------------ versões --

func versionID(planID string, number int) string {
	return planID + ":" + strconv.Itoa(number)
}

// InsertVersion grava um snapshot. Idempotente por (plano, número).
func (r *Repo) InsertVersion(ctx context.Context, v *lessonplan.Version) error {
	if _, err := r.versions.InsertOne(ctx, toVersionDoc(v)); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return ports.ErrVersionExists
		}
		return lessonplan.Internal("falha ao gravar a versão", err)
	}
	return nil
}

// ListVersions devolve o histórico, do mais recente para o mais antigo — FR-15.
func (r *Repo) ListVersions(ctx context.Context, tenantID, planID string) ([]*lessonplan.Version, error) {
	cur, err := r.versions.Find(ctx,
		bson.M{"plan_id": planID, "tenant_id": tenantID},
		options.Find().SetSort(bson.D{{Key: "number", Value: -1}}),
	)
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar as versões", err)
	}
	defer func() { _ = cur.Close(ctx) }()

	var out []*lessonplan.Version
	for cur.Next(ctx) {
		var doc versionDoc
		if err := cur.Decode(&doc); err != nil {
			return nil, lessonplan.Internal("falha ao decodificar versão", err)
		}
		out = append(out, doc.toDomain())
	}
	if err := cur.Err(); err != nil {
		return nil, lessonplan.Internal("falha ao percorrer as versões", err)
	}
	return out, nil
}

// FindVersion devolve um snapshot por número — FR-15.
func (r *Repo) FindVersion(ctx context.Context, tenantID, planID string, number int) (*lessonplan.Version, error) {
	var doc versionDoc
	err := r.versions.FindOne(ctx, bson.M{
		"_id": versionID(planID, number), "tenant_id": tenantID,
	}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("versão não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar a versão", err)
	}
	return doc.toDomain(), nil
}
