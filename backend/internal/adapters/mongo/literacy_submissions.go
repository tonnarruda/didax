package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

type writingSubmissionDoc struct {
	ID                      string     `bson:"_id"`
	TenantID                string     `bson:"tenant_id"`
	ActivityID              string     `bson:"activity_id"`
	StudentID               string     `bson:"student_id"`
	StudentName             string     `bson:"student_name"`
	ClassID                 string     `bson:"class_id"`
	InputType               string     `bson:"input_type"`
	Status                  string     `bson:"status"`
	DraftContent            string     `bson:"draft_content"`
	DraftVersion            int        `bson:"draft_version"`
	Rewriting               bool       `bson:"rewriting,omitempty"`
	FileKeys                []string   `bson:"file_keys"`
	FileTypes               []string   `bson:"file_types"`
	UploadedBy              string     `bson:"uploaded_by,omitempty"`
	Transcription           string     `bson:"transcription,omitempty"`
	TranscriptionConfidence float64    `bson:"transcription_confidence,omitempty"`
	TranscriptionModel      string     `bson:"transcription_model,omitempty"`
	NeedsReview             bool       `bson:"needs_review,omitempty"`
	CurrentVersionID        string     `bson:"current_version_id"`
	VersionCount            int        `bson:"version_count"`
	RewriteCount            int        `bson:"rewrite_count"`
	Late                    bool       `bson:"late"`
	FailureReason           string     `bson:"failure_reason,omitempty"`
	CreatedAt               time.Time  `bson:"created_at"`
	UpdatedAt               time.Time  `bson:"updated_at"`
	SubmittedAt             *time.Time `bson:"submitted_at,omitempty"`
	StartedAt               *time.Time `bson:"started_at,omitempty"`
	LeftPage                bool       `bson:"left_page,omitempty"`
	NoText                  bool       `bson:"no_text,omitempty"`
	LastSeenAt              *time.Time `bson:"last_seen_at,omitempty"`
}

type writingVersionDoc struct {
	ID           string    `bson:"_id"`
	TenantID     string    `bson:"tenant_id"`
	SubmissionID string    `bson:"submission_id"`
	Number       int       `bson:"number"`
	Content      string    `bson:"content"`
	WordCount    int       `bson:"word_count"`
	Source       string    `bson:"source"`
	CreatedAt    time.Time `bson:"created_at"`
}

func toWritingSubmissionDoc(x *literacy.Submission) writingSubmissionDoc {
	return writingSubmissionDoc{ID: x.ID, TenantID: x.TenantID, ActivityID: x.ActivityID, StudentID: x.StudentID, StudentName: x.StudentName,
		ClassID: x.ClassID, InputType: string(x.InputType), Status: string(x.Status), DraftContent: x.DraftContent, DraftVersion: x.DraftVersion,
		Rewriting: x.Rewriting, FileKeys: nonNil(x.FileKeys), FileTypes: nonNil(x.FileTypes), UploadedBy: x.UploadedBy,
		Transcription: x.Transcription, TranscriptionConfidence: x.TranscriptionConfidence, TranscriptionModel: x.TranscriptionModel,
		NeedsReview: x.NeedsReview, CurrentVersionID: x.CurrentVersionID, VersionCount: x.VersionCount, RewriteCount: x.RewriteCount,
		Late: x.Late, FailureReason: x.FailureReason, CreatedAt: x.CreatedAt, UpdatedAt: x.UpdatedAt, SubmittedAt: x.SubmittedAt, StartedAt: x.StartedAt,
		LeftPage: x.LeftPage, NoText: x.NoText, LastSeenAt: x.LastSeenAt}
}

func fromWritingSubmissionDoc(d writingSubmissionDoc) *literacy.Submission {
	return &literacy.Submission{ID: d.ID, TenantID: d.TenantID, ActivityID: d.ActivityID, StudentID: d.StudentID, StudentName: d.StudentName,
		ClassID: d.ClassID, InputType: literacy.InputType(d.InputType), Status: literacy.SubmissionStatus(d.Status), DraftContent: d.DraftContent,
		DraftVersion: d.DraftVersion, Rewriting: d.Rewriting, FileKeys: d.FileKeys, FileTypes: d.FileTypes, UploadedBy: d.UploadedBy,
		Transcription: d.Transcription, TranscriptionConfidence: d.TranscriptionConfidence, TranscriptionModel: d.TranscriptionModel,
		NeedsReview: d.NeedsReview, CurrentVersionID: d.CurrentVersionID, VersionCount: d.VersionCount, RewriteCount: d.RewriteCount,
		Late: d.Late, FailureReason: d.FailureReason, CreatedAt: d.CreatedAt.UTC(), UpdatedAt: d.UpdatedAt.UTC(), SubmittedAt: utcPtr(d.SubmittedAt), StartedAt: utcPtr(d.StartedAt),
		LeftPage: d.LeftPage, NoText: d.NoText, LastSeenAt: utcPtr(d.LastSeenAt)}
}

// InsertWritingSubmission grava uma produção; uma por aluno e atividade.
func (r *Repo) InsertWritingSubmission(ctx context.Context, x *literacy.Submission) error {
	if _, err := r.lit.submissions.InsertOne(ctx, toWritingSubmissionDoc(x)); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return lessonplan.Conflict("o aluno já tem produção nesta atividade")
		}
		return lessonplan.Internal("falha ao gravar produção", err)
	}
	return nil
}

// UpdateWritingSubmission substitui uma produção.
func (r *Repo) UpdateWritingSubmission(ctx context.Context, x *literacy.Submission) error {
	res, err := r.lit.submissions.ReplaceOne(ctx, bson.M{"_id": x.ID, "tenant_id": x.TenantID}, toWritingSubmissionDoc(x))
	if err != nil {
		return lessonplan.Internal("falha ao gravar produção", err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("produção não encontrada")
	}
	return nil
}

func (r *Repo) findWritingSubmission(ctx context.Context, filter bson.M) (*literacy.Submission, error) {
	var d writingSubmissionDoc
	err := r.lit.submissions.FindOne(ctx, filter).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return nil, lessonplan.NotFound("produção não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar produção", err)
	}
	return fromWritingSubmissionDoc(d), nil
}

// FindWritingSubmission busca uma produção.
func (r *Repo) FindWritingSubmission(ctx context.Context, tenantID, id string) (*literacy.Submission, error) {
	return r.findWritingSubmission(ctx, bson.M{"_id": id, "tenant_id": tenantID})
}

// FindStudentWritingSubmission acha a produção do aluno na atividade.
func (r *Repo) FindStudentWritingSubmission(ctx context.Context, tenantID, activityID, studentID string) (*literacy.Submission, error) {
	return r.findWritingSubmission(ctx, bson.M{"tenant_id": tenantID, "activity_id": activityID, "student_id": studentID})
}

// ListWritingSubmissions lista produções, por nome do aluno.
func (r *Repo) ListWritingSubmissions(ctx context.Context, tenantID string, f ports.SubmissionFilter) ([]*literacy.Submission, error) {
	filter := bson.M{"tenant_id": tenantID}
	if f.ActivityID != "" {
		filter["activity_id"] = f.ActivityID
	}
	if f.StudentID != "" {
		filter["student_id"] = f.StudentID
	}
	if len(f.Statuses) > 0 {
		st := make([]string, len(f.Statuses))
		for i, x := range f.Statuses {
			st[i] = string(x)
		}
		filter["status"] = bson.M{"$in": st}
	}
	cur, err := r.lit.submissions.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "student_name", Value: 1}}).SetLimit(2000))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar produções", err)
	}
	var docs []writingSubmissionDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao ler produções", err)
	}
	out := make([]*literacy.Submission, 0, len(docs))
	for _, d := range docs {
		out = append(out, fromWritingSubmissionDoc(d))
	}
	return out, nil
}

// InsertWritingVersion grava uma versão (imutável).
func (r *Repo) InsertWritingVersion(ctx context.Context, v *literacy.Version) error {
	d := writingVersionDoc{ID: v.ID, TenantID: v.TenantID, SubmissionID: v.SubmissionID, Number: v.Number, Content: v.Content,
		WordCount: v.WordCount, Source: string(v.Source), CreatedAt: v.CreatedAt}
	if _, err := r.lit.versions.InsertOne(ctx, d); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return lessonplan.Conflict("versão já existe")
		}
		return lessonplan.Internal("falha ao gravar versão", err)
	}
	return nil
}

func fromWritingVersionDoc(d writingVersionDoc) *literacy.Version {
	return &literacy.Version{ID: d.ID, TenantID: d.TenantID, SubmissionID: d.SubmissionID, Number: d.Number, Content: d.Content,
		WordCount: d.WordCount, Source: literacy.VersionSource(d.Source), CreatedAt: d.CreatedAt.UTC()}
}

// FindWritingVersion busca uma versão.
func (r *Repo) FindWritingVersion(ctx context.Context, tenantID, id string) (*literacy.Version, error) {
	var d writingVersionDoc
	err := r.lit.versions.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return nil, lessonplan.NotFound("versão não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar versão", err)
	}
	return fromWritingVersionDoc(d), nil
}

// ListWritingVersions lista as versões em ordem.
func (r *Repo) ListWritingVersions(ctx context.Context, tenantID, submissionID string) ([]*literacy.Version, error) {
	cur, err := r.lit.versions.Find(ctx, bson.M{"tenant_id": tenantID, "submission_id": submissionID}, options.Find().SetSort(bson.D{{Key: "number", Value: 1}}))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar versões", err)
	}
	var docs []writingVersionDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao ler versões", err)
	}
	out := make([]*literacy.Version, 0, len(docs))
	for _, d := range docs {
		out = append(out, fromWritingVersionDoc(d))
	}
	return out, nil
}

// ListIdleDrafts lista, em todas as escolas, rascunhos digitados sem sinal do
// aluno desde antes de `before` (D-17: entregues por inatividade).
func (r *Repo) ListIdleDrafts(ctx context.Context, before time.Time) ([]*literacy.Submission, error) {
	ctx = CrossTenant(ctx, "D-17: entrega por inatividade das redações digitadas, em todas as escolas")
	filter := bson.M{
		"status":     string(literacy.SubmissionDraft),
		"updated_at": bson.M{"$lt": before},
		"$and": bson.A{
			bson.M{"$or": bson.A{bson.M{"last_seen_at": bson.M{"$exists": false}}, bson.M{"last_seen_at": bson.M{"$lt": before}}}},
			bson.M{"$or": bson.A{bson.M{"rewriting": true}, bson.M{"draft_version": bson.M{"$gt": 0}, "input_type": bson.M{"$ne": string(literacy.InputHandwritten)}}}},
		},
	}
	cur, err := r.lit.submissions.Find(ctx, filter)
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar rascunhos parados", err)
	}
	var docs []writingSubmissionDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao listar rascunhos parados", err)
	}
	out := make([]*literacy.Submission, 0, len(docs))
	for _, d := range docs {
		out = append(out, fromWritingSubmissionDoc(d))
	}
	return out, nil
}
