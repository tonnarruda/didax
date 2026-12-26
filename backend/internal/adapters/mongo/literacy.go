package mongo

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Letramento (SPEC-023). Coleções do PRD §14.
const (
	CollAssessmentRubrics     = "assessment_rubrics"
	CollWritingPrompts        = "writing_prompts"
	CollLiteracyActivities    = "literacy_activities"
	CollWritingSubmissions    = "writing_submissions"
	CollWritingVersions       = "writing_versions"
	CollProcessingJobs        = "processing_jobs"
	CollAssessmentResults     = "assessment_results"
	CollEnemTopics            = "enem_topics"
	CollReadingTexts          = "reading_texts"
	CollReadingActivities     = "reading_activities"
	CollReadingAttempts       = "reading_attempts"
	CollLiteracyInterventions = "pedagogical_interventions"
	CollReadingDraws          = "reading_sample_draws"
)

// globalTenant é o tenant_id gravado nas rubricas DIDAX. No domínio elas têm
// TenantID vazio; no banco o campo fica preenchido para o vigia de tenant
// valer também aqui (nenhuma consulta sem tenant_id).
const globalTenant = "didax"

type literacyColls struct {
	rubrics       *mongo.Collection
	prompts       *mongo.Collection
	activities    *mongo.Collection
	submissions   *mongo.Collection
	versions      *mongo.Collection
	jobs          *mongo.Collection
	results       *mongo.Collection
	topics        *mongo.Collection
	rtexts        *mongo.Collection
	ractivities   *mongo.Collection
	rattempts     *mongo.Collection
	interventions *mongo.Collection
	draws         *mongo.Collection
}

func newLiteracyColls(db *mongo.Database) literacyColls {
	return literacyColls{rubrics: db.Collection(CollAssessmentRubrics), prompts: db.Collection(CollWritingPrompts),
		activities: db.Collection(CollLiteracyActivities), submissions: db.Collection(CollWritingSubmissions),
		versions: db.Collection(CollWritingVersions), jobs: db.Collection(CollProcessingJobs),
		results: db.Collection(CollAssessmentResults), topics: db.Collection(CollEnemTopics),
		rtexts: db.Collection(CollReadingTexts), ractivities: db.Collection(CollReadingActivities), rattempts: db.Collection(CollReadingAttempts),
		interventions: db.Collection(CollLiteracyInterventions), draws: db.Collection(CollReadingDraws)}
}

func (r *Repo) ensureLiteracyIndexes(ctx context.Context) error {
	if _, err := r.lit.rubrics.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "status", Value: 1}, {Key: "stage", Value: 1}}},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "rubric_id", Value: 1}, {Key: "version", Value: 1}}, Options: options.Index().SetUnique(true)},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollAssessmentRubrics, err)
	}
	if _, err := r.lit.prompts.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "author_id", Value: 1}, {Key: "updated_at", Value: -1}}},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "status", Value: 1}, {Key: "grade", Value: 1}, {Key: "genre", Value: 1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollWritingPrompts, err)
	}
	if _, err := r.lit.activities.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "author_id", Value: 1}, {Key: "created_at", Value: -1}}},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "class_ids", Value: 1}, {Key: "status", Value: 1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollLiteracyActivities, err)
	}
	if _, err := r.lit.submissions.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "activity_id", Value: 1}, {Key: "student_id", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "student_id", Value: 1}, {Key: "updated_at", Value: -1}}},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "status", Value: 1}}},
		// D-17: a rotina de rascunhos parados busca, em todas as escolas, os rascunhos antigos.
		{Keys: bson.D{{Key: "status", Value: 1}, {Key: "updated_at", Value: 1}}, Options: options.Index().SetPartialFilterExpression(bson.M{"status": "draft"})},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollWritingSubmissions, err)
	}
	if _, err := r.lit.versions.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "submission_id", Value: 1}, {Key: "number", Value: 1}}, Options: options.Index().SetUnique(true)},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollWritingVersions, err)
	}
	if _, err := r.lit.jobs.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "idempotency_key", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "status", Value: 1}, {Key: "not_before", Value: 1}, {Key: "created_at", Value: 1}}},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "submission_id", Value: 1}, {Key: "created_at", Value: -1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollProcessingJobs, err)
	}
	if _, err := r.lit.results.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "version_id", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "activity_id", Value: 1}, {Key: "review_status", Value: 1}}},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "student_id", Value: 1}, {Key: "created_at", Value: -1}}},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "submission_id", Value: 1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollAssessmentResults, err)
	}
	if _, err := r.lit.topics.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "grades", Value: 1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollEnemTopics, err)
	}
	if _, err := r.lit.rtexts.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "grade", Value: 1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollReadingTexts, err)
	}
	if _, err := r.lit.ractivities.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "author_id", Value: 1}, {Key: "created_at", Value: -1}}},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "class_ids", Value: 1}, {Key: "status", Value: 1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollReadingActivities, err)
	}
	if _, err := r.lit.rattempts.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "activity_id", Value: 1}, {Key: "student_id", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "student_id", Value: 1}, {Key: "created_at", Value: -1}}},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "processing_status", Value: 1}, {Key: "submitted_at", Value: 1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollReadingAttempts, err)
	}
	if _, err := r.lit.draws.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "number", Value: 1}}, Options: options.Index().SetUnique(true)}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollReadingDraws, err)
	}
	if _, err := r.lit.interventions.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "student_id", Value: 1}, {Key: "created_at", Value: -1}}},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "class_id", Value: 1}, {Key: "created_at", Value: -1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollLiteracyInterventions, err)
	}
	return nil
}

func storedTenant(t string) string {
	if t == "" {
		return globalTenant
	}
	return t
}

func domainTenant(t string) string {
	if t == globalTenant {
		return ""
	}
	return t
}

// visibleTenants: a escola vê as próprias rubricas e as DIDAX.
func visibleTenants(tenantID string) bson.M {
	return bson.M{"$in": []string{tenantID, globalTenant}}
}

type levelDoc struct {
	Code       string `bson:"code"`
	Label      string `bson:"label"`
	Descriptor string `bson:"descriptor"`
	Points     int    `bson:"points"`
}

type criterionDoc struct {
	Key         string     `bson:"key"`
	Name        string     `bson:"name"`
	Description string     `bson:"description"`
	Weight      int        `bson:"weight"`
	Levels      []levelDoc `bson:"levels"`
}

type rubricDoc struct {
	ID          string         `bson:"_id"`
	RubricID    string         `bson:"rubric_id"`
	Version     int            `bson:"version"`
	TenantID    string         `bson:"tenant_id"`
	Name        string         `bson:"name"`
	Stage       string         `bson:"stage"`
	Grades      []string       `bson:"grades"`
	Genres      []string       `bson:"genres"`
	Criteria    []criterionDoc `bson:"criteria"`
	Status      string         `bson:"status"`
	Provisional bool           `bson:"provisional,omitempty"`
	Kind        string         `bson:"kind,omitempty"`
	MatrixYear  int            `bson:"matrix_year,omitempty"`
	CopiedFrom  string         `bson:"copied_from,omitempty"`
	CreatedBy   string         `bson:"created_by"`
	CreatedAt   time.Time      `bson:"created_at"`
}

func toRubricDoc(x *literacy.Rubric) rubricDoc {
	d := rubricDoc{ID: x.ID, RubricID: x.RubricID, Version: x.Version, TenantID: storedTenant(x.TenantID), Name: x.Name,
		Stage: string(x.Stage), Status: string(x.Status), Provisional: x.Provisional, CopiedFrom: x.CopiedFrom,
		Kind: string(x.Kind), MatrixYear: x.MatrixYear,
		CreatedBy: x.CreatedBy, CreatedAt: x.CreatedAt, Grades: []string{}, Genres: []string{}}
	for _, g := range x.Grades {
		d.Grades = append(d.Grades, string(g))
	}
	for _, g := range x.Genres {
		d.Genres = append(d.Genres, string(g))
	}
	for _, c := range x.Criteria {
		cd := criterionDoc{Key: c.Key, Name: c.Name, Description: c.Description, Weight: c.Weight}
		for _, l := range c.Levels {
			cd.Levels = append(cd.Levels, levelDoc(l))
		}
		d.Criteria = append(d.Criteria, cd)
	}
	return d
}

func fromRubricDoc(d rubricDoc) *literacy.Rubric {
	x := &literacy.Rubric{ID: d.ID, RubricID: d.RubricID, Version: d.Version, TenantID: domainTenant(d.TenantID), Name: d.Name,
		Stage: literacy.Stage(d.Stage), Status: literacy.RubricStatus(d.Status), Provisional: d.Provisional,
		Kind: literacy.RubricKind(d.Kind), MatrixYear: d.MatrixYear,
		CopiedFrom: d.CopiedFrom, CreatedBy: d.CreatedBy, CreatedAt: d.CreatedAt.UTC()}
	for _, g := range d.Grades {
		x.Grades = append(x.Grades, literacy.Grade(g))
	}
	for _, g := range d.Genres {
		x.Genres = append(x.Genres, literacy.Genre(g))
	}
	for _, c := range d.Criteria {
		cr := literacy.Criterion{Key: c.Key, Name: c.Name, Description: c.Description, Weight: c.Weight}
		for _, l := range c.Levels {
			cr.Levels = append(cr.Levels, literacy.Level(l))
		}
		x.Criteria = append(x.Criteria, cr)
	}
	return x
}

// InsertRubric grava uma versão nova.
func (r *Repo) InsertRubric(ctx context.Context, x *literacy.Rubric) error {
	if _, err := r.lit.rubrics.InsertOne(ctx, toRubricDoc(x)); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return lessonplan.Conflict("versão de rubrica já existe")
		}
		return lessonplan.Internal("falha ao gravar rubrica", err)
	}
	return nil
}

// RetireRubric aposenta uma versão da escola (as DIDAX não se aposentam por aqui).
func (r *Repo) RetireRubric(ctx context.Context, tenantID, id string) error {
	res, err := r.lit.rubrics.UpdateOne(ctx, bson.M{"_id": id, "tenant_id": storedTenant(tenantID)},
		bson.M{"$set": bson.M{"status": string(literacy.RubricRetired)}})
	if err != nil {
		return lessonplan.Internal("falha ao aposentar rubrica", err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("rubrica não encontrada")
	}
	return nil
}

func (r *Repo) findRubric(ctx context.Context, filter bson.M, notFound string) (*literacy.Rubric, error) {
	var d rubricDoc
	err := r.lit.rubrics.FindOne(ctx, filter).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return nil, lessonplan.NotFound(notFound)
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar rubrica", err)
	}
	return fromRubricDoc(d), nil
}

// FindRubric acha uma versão visível para a escola.
func (r *Repo) FindRubric(ctx context.Context, tenantID, id string) (*literacy.Rubric, error) {
	return r.findRubric(ctx, bson.M{"_id": id, "tenant_id": visibleTenants(tenantID)}, "rubrica não encontrada")
}

// FindRubricVersion acha a versão exata.
func (r *Repo) FindRubricVersion(ctx context.Context, tenantID, rubricID string, version int) (*literacy.Rubric, error) {
	return r.findRubric(ctx, bson.M{"rubric_id": rubricID, "version": version, "tenant_id": visibleTenants(tenantID)}, "versão de rubrica não encontrada")
}

// ListActiveRubrics lista as versões ativas visíveis para a escola.
func (r *Repo) ListActiveRubrics(ctx context.Context, tenantID string, f ports.RubricFilter) ([]*literacy.Rubric, error) {
	filter := bson.M{"tenant_id": visibleTenants(tenantID), "status": string(literacy.RubricActive)}
	if f.Stage != "" {
		filter["stage"] = string(f.Stage)
	}
	cur, err := r.lit.rubrics.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "name", Value: 1}}))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar rubricas", err)
	}
	var docs []rubricDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao ler rubricas", err)
	}
	out := make([]*literacy.Rubric, 0, len(docs))
	for _, d := range docs {
		x := fromRubricDoc(d)
		if f.Grade != "" && !x.FitsGrade(f.Grade) {
			continue
		}
		if f.Genre != "" && !x.FitsGenre(f.Genre) {
			continue
		}
		out = append(out, x)
	}
	return out, nil
}

// SeedRubrics grava as rubricas DIDAX que faltam, pelo id (idempotente).
func (r *Repo) SeedRubrics(ctx context.Context, xs []*literacy.Rubric) error {
	for _, x := range xs {
		d := toRubricDoc(x)
		_, err := r.lit.rubrics.UpdateOne(ctx, bson.M{"_id": d.ID, "tenant_id": globalTenant},
			bson.M{"$setOnInsert": d}, options.Update().SetUpsert(true))
		if err != nil && !mongo.IsDuplicateKeyError(err) {
			return lessonplan.Internal("falha ao semear rubricas", err)
		}
		// Os gêneros que a rubrica DIDAX serve podem mudar sem nova versão
		// (são o filtro de escolha, não os critérios): $setOnInsert não
		// atualizava a rubrica já gravada (QA IA-PROFESSOR A-39).
		if _, err := r.lit.rubrics.UpdateOne(ctx, bson.M{"_id": d.ID, "tenant_id": globalTenant, "created_by": "didax"},
			bson.M{"$set": bson.M{"genres": d.Genres}}); err != nil {
			return lessonplan.Internal("falha ao atualizar gêneros das rubricas", err)
		}
	}
	return nil
}
