package mongo

import (
	"context"
	"sort"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

type litEvidenceDoc struct {
	Quote   string `bson:"quote"`
	Comment string `bson:"comment"`
}

type litCriterionResultDoc struct {
	Key           string           `bson:"key"`
	Name          string           `bson:"name"`
	LevelCode     string           `bson:"level_code"`
	LevelLabel    string           `bson:"level_label"`
	Points        int              `bson:"points"`
	Evidence      []litEvidenceDoc `bson:"evidence"`
	Justification string           `bson:"justification"`
	Feedback      string           `bson:"feedback"`
	Confidence    float64          `bson:"confidence"`
	Insufficient  bool             `bson:"insufficient_information"`
}

type litEvaluationDoc struct {
	Criteria        []litCriterionResultDoc `bson:"criteria"`
	Strengths       []string                `bson:"strengths"`
	Difficulties    []string                `bson:"difficulties"`
	NextSteps       []string                `bson:"next_steps"`
	RewriteGuidance string                  `bson:"rewrite_guidance"`
	OffTopic        bool                    `bson:"off_topic"`
	OffGenre        bool                    `bson:"off_genre"`
}

type litRevisionDoc struct {
	At              time.Time `bson:"at"`
	By              string    `bson:"by"`
	Reason          string    `bson:"reason"`
	ChangedCriteria []string  `bson:"changed_criteria"`
	ScoreBefore     float64   `bson:"score_before"`
	ScoreAfter      float64   `bson:"score_after"`
}

type litModelMetaDoc struct {
	Provider   string `bson:"provider"`
	Model      string `bson:"model"`
	PromptName string `bson:"prompt_name"`
	PromptHash string `bson:"prompt_hash"`
	TraceID    string `bson:"trace_id"`
}

type litResultDoc struct {
	ID               string           `bson:"_id"`
	TenantID         string           `bson:"tenant_id"`
	ActivityID       string           `bson:"activity_id"`
	SubmissionID     string           `bson:"submission_id"`
	VersionID        string           `bson:"version_id"`
	VersionNumber    int              `bson:"version_number"`
	StudentID        string           `bson:"student_id"`
	RubricID         string           `bson:"rubric_id"`
	RubricVersion    int              `bson:"rubric_version"`
	AI               litEvaluationDoc `bson:"ai_output"`
	Final            litEvaluationDoc `bson:"final"`
	Score            float64          `bson:"overall_score"`
	Mastery          string           `bson:"mastery_level"`
	EnemTotal        *int             `bson:"enem_total,omitempty"`
	NeedsAttention   bool             `bson:"needs_attention"`
	AttentionReasons []string         `bson:"attention_reasons"`
	TeacherComment   string           `bson:"teacher_comment"`
	Manual           bool             `bson:"manual,omitempty"`
	ReviewStatus     string           `bson:"review_status"`
	ReviewedBy       string           `bson:"reviewed_by"`
	PublishedAt      *time.Time       `bson:"published_at,omitempty"`
	Revisions        []litRevisionDoc `bson:"revisions"`
	Model            litModelMetaDoc  `bson:"model_metadata"`
	CreatedAt        time.Time        `bson:"created_at"`
	UpdatedAt        time.Time        `bson:"updated_at"`
}

func toLitEvalDoc(e literacy.Evaluation) litEvaluationDoc {
	d := litEvaluationDoc{Strengths: nonNil(e.Strengths), Difficulties: nonNil(e.Difficulties), NextSteps: nonNil(e.NextSteps),
		RewriteGuidance: e.RewriteGuidance, OffTopic: e.OffTopic, OffGenre: e.OffGenre, Criteria: []litCriterionResultDoc{}}
	for _, c := range e.Criteria {
		cd := litCriterionResultDoc{Key: c.Key, Name: c.Name, LevelCode: c.LevelCode, LevelLabel: c.LevelLabel, Points: c.Points, Justification: c.Justification,
			Feedback: c.Feedback, Confidence: c.Confidence, Insufficient: c.Insufficient, Evidence: []litEvidenceDoc{}}
		for _, ev := range c.Evidence {
			cd.Evidence = append(cd.Evidence, litEvidenceDoc(ev))
		}
		d.Criteria = append(d.Criteria, cd)
	}
	return d
}

func fromLitEvalDoc(d litEvaluationDoc) literacy.Evaluation {
	e := literacy.Evaluation{Strengths: d.Strengths, Difficulties: d.Difficulties, NextSteps: d.NextSteps, RewriteGuidance: d.RewriteGuidance,
		OffTopic: d.OffTopic, OffGenre: d.OffGenre}
	for _, c := range d.Criteria {
		cr := literacy.CriterionResult{Key: c.Key, Name: c.Name, LevelCode: c.LevelCode, LevelLabel: c.LevelLabel, Points: c.Points, Justification: c.Justification,
			Feedback: c.Feedback, Confidence: c.Confidence, Insufficient: c.Insufficient}
		for _, ev := range c.Evidence {
			cr.Evidence = append(cr.Evidence, literacy.Evidence(ev))
		}
		e.Criteria = append(e.Criteria, cr)
	}
	return e
}

func toLitResultDoc(a *literacy.AssessmentResult) litResultDoc {
	d := litResultDoc{ID: a.ID, TenantID: a.TenantID, ActivityID: a.ActivityID, SubmissionID: a.SubmissionID, VersionID: a.VersionID,
		VersionNumber: a.VersionNumber, StudentID: a.StudentID, RubricID: a.RubricID, RubricVersion: a.RubricVersion, AI: toLitEvalDoc(a.AI),
		Final: toLitEvalDoc(a.Final), Score: a.Score, Mastery: a.Mastery, EnemTotal: a.EnemTotal, NeedsAttention: a.NeedsAttention, AttentionReasons: nonNil(a.AttentionReasons),
		TeacherComment: a.TeacherComment, Manual: a.Manual, ReviewStatus: string(a.ReviewStatus), ReviewedBy: a.ReviewedBy, PublishedAt: a.PublishedAt,
		Model: litModelMetaDoc(a.Model), CreatedAt: a.CreatedAt, UpdatedAt: a.UpdatedAt, Revisions: []litRevisionDoc{}}
	for _, r := range a.Revisions {
		d.Revisions = append(d.Revisions, litRevisionDoc{At: r.At, By: r.By, Reason: r.Reason, ChangedCriteria: nonNil(r.ChangedCriteria),
			ScoreBefore: r.ScoreBefore, ScoreAfter: r.ScoreAfter})
	}
	return d
}

func fromLitResultDoc(d litResultDoc) *literacy.AssessmentResult {
	a := &literacy.AssessmentResult{ID: d.ID, TenantID: d.TenantID, ActivityID: d.ActivityID, SubmissionID: d.SubmissionID, VersionID: d.VersionID,
		VersionNumber: d.VersionNumber, StudentID: d.StudentID, RubricID: d.RubricID, RubricVersion: d.RubricVersion, AI: fromLitEvalDoc(d.AI),
		Final: fromLitEvalDoc(d.Final), Score: d.Score, Mastery: d.Mastery, EnemTotal: d.EnemTotal, NeedsAttention: d.NeedsAttention, AttentionReasons: d.AttentionReasons,
		TeacherComment: d.TeacherComment, Manual: d.Manual, ReviewStatus: literacy.ReviewStatus(d.ReviewStatus), ReviewedBy: d.ReviewedBy,
		PublishedAt: utcPtr(d.PublishedAt), Model: literacy.ModelMetadata(d.Model), CreatedAt: d.CreatedAt.UTC(), UpdatedAt: d.UpdatedAt.UTC()}
	for _, r := range d.Revisions {
		a.Revisions = append(a.Revisions, literacy.Revision{At: r.At.UTC(), By: r.By, Reason: r.Reason, ChangedCriteria: r.ChangedCriteria,
			ScoreBefore: r.ScoreBefore, ScoreAfter: r.ScoreAfter})
	}
	return a
}

// InsertLiteracyResult grava uma correção; uma por versão.
func (r *Repo) InsertLiteracyResult(ctx context.Context, a *literacy.AssessmentResult) error {
	if _, err := r.lit.results.InsertOne(ctx, toLitResultDoc(a)); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return lessonplan.Conflict("a versão já tem correção")
		}
		return lessonplan.Internal("falha ao gravar correção", err)
	}
	return nil
}

// UpdateLiteracyResult substitui uma correção.
func (r *Repo) UpdateLiteracyResult(ctx context.Context, a *literacy.AssessmentResult) error {
	res, err := r.lit.results.ReplaceOne(ctx, bson.M{"_id": a.ID, "tenant_id": a.TenantID}, toLitResultDoc(a))
	if err != nil {
		return lessonplan.Internal("falha ao gravar correção", err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("correção não encontrada")
	}
	return nil
}

func (r *Repo) findLitResult(ctx context.Context, filter bson.M) (*literacy.AssessmentResult, error) {
	var d litResultDoc
	err := r.lit.results.FindOne(ctx, filter).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return nil, lessonplan.NotFound("correção não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar correção", err)
	}
	return fromLitResultDoc(d), nil
}

// FindLiteracyResult busca uma correção.
func (r *Repo) FindLiteracyResult(ctx context.Context, tenantID, id string) (*literacy.AssessmentResult, error) {
	return r.findLitResult(ctx, bson.M{"_id": id, "tenant_id": tenantID})
}

// FindLiteracyResultByVersion acha a correção de uma versão.
func (r *Repo) FindLiteracyResultByVersion(ctx context.Context, tenantID, versionID string) (*literacy.AssessmentResult, error) {
	return r.findLitResult(ctx, bson.M{"tenant_id": tenantID, "version_id": versionID})
}

// ListLiteracyResults lista correções: atenção primeiro, depois as mais antigas.
func (r *Repo) ListLiteracyResults(ctx context.Context, tenantID string, f ports.ResultFilter) ([]*literacy.AssessmentResult, error) {
	filter := bson.M{"tenant_id": tenantID}
	if len(f.ActivityIDs) > 0 {
		filter["activity_id"] = bson.M{"$in": f.ActivityIDs}
	}
	if f.SubmissionID != "" {
		filter["submission_id"] = f.SubmissionID
	}
	if f.StudentID != "" {
		filter["student_id"] = f.StudentID
	}
	if f.Status != "" {
		filter["review_status"] = string(f.Status)
	}
	cur, err := r.lit.results.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "needs_attention", Value: -1}, {Key: "created_at", Value: 1}}).SetLimit(2000))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar correções", err)
	}
	var docs []litResultDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao ler correções", err)
	}
	out := make([]*literacy.AssessmentResult, 0, len(docs))
	for _, d := range docs {
		out = append(out, fromLitResultDoc(d))
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].NeedsAttention && !out[j].NeedsAttention })
	return out, nil
}
