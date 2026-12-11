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

type litActivityDoc struct {
	ID            string     `bson:"_id"`
	TenantID      string     `bson:"tenant_id"`
	AuthorID      string     `bson:"author_id"`
	PromptID      string     `bson:"prompt_id"`
	ClassIDs      []string   `bson:"class_ids"`
	StudentIDs    []string   `bson:"student_ids"`
	Modes         []string   `bson:"modes"`
	OpensAt       *time.Time `bson:"opens_at,omitempty"`
	DueAt         *time.Time `bson:"due_at,omitempty"`
	AllowLate     bool       `bson:"allow_late"`
	MaxRewrites   int        `bson:"max_rewrites"`
	TimeLimit     int        `bson:"time_limit_minutes,omitempty"`
	Prompt        promptDoc  `bson:"prompt_snapshot"`
	RubricID      string     `bson:"rubric_id"`
	RubricVersion int        `bson:"rubric_version"`
	Status        string     `bson:"status"`
	CreatedAt     time.Time  `bson:"created_at"`
	UpdatedAt     time.Time  `bson:"updated_at"`
	PublishedAt   *time.Time `bson:"published_at,omitempty"`
}

func toLitActivityDoc(a *literacy.Activity) litActivityDoc {
	d := litActivityDoc{ID: a.ID, TenantID: a.TenantID, AuthorID: a.AuthorID, PromptID: a.PromptID, ClassIDs: nonNil(a.ClassIDs),
		StudentIDs: nonNil(a.StudentIDs), OpensAt: a.OpensAt, DueAt: a.DueAt, AllowLate: a.AllowLate, MaxRewrites: a.MaxRewrites, TimeLimit: a.TimeLimitMinutes,
		Prompt: toPromptDoc(&a.Prompt), RubricID: a.RubricID, RubricVersion: a.RubricVersion, Status: string(a.Status),
		CreatedAt: a.CreatedAt, UpdatedAt: a.UpdatedAt, PublishedAt: a.PublishedAt, Modes: []string{}}
	for _, m := range a.Modes {
		d.Modes = append(d.Modes, string(m))
	}
	return d
}

func fromLitActivityDoc(d litActivityDoc) *literacy.Activity {
	a := &literacy.Activity{ID: d.ID, TenantID: d.TenantID, AuthorID: d.AuthorID, Prompt: *fromPromptDoc(d.Prompt), RubricID: d.RubricID,
		RubricVersion: d.RubricVersion, Status: literacy.ActivityStatus(d.Status), CreatedAt: d.CreatedAt.UTC(), UpdatedAt: d.UpdatedAt.UTC(),
		PublishedAt: utcPtr(d.PublishedAt)}
	a.ActivityInput = literacy.ActivityInput{PromptID: d.PromptID, ClassIDs: d.ClassIDs, StudentIDs: d.StudentIDs, OpensAt: utcPtr(d.OpensAt),
		DueAt: utcPtr(d.DueAt), AllowLate: d.AllowLate, MaxRewrites: d.MaxRewrites, TimeLimitMinutes: d.TimeLimit}
	for _, m := range d.Modes {
		a.Modes = append(a.Modes, literacy.Mode(m))
	}
	return a
}

// InsertActivity grava uma atividade.
func (r *Repo) InsertActivity(ctx context.Context, a *literacy.Activity) error {
	if _, err := r.lit.activities.InsertOne(ctx, toLitActivityDoc(a)); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return lessonplan.Conflict("atividade já existe")
		}
		return lessonplan.Internal("falha ao gravar atividade", err)
	}
	return nil
}

// UpdateActivity substitui uma atividade.
func (r *Repo) UpdateActivity(ctx context.Context, a *literacy.Activity) error {
	res, err := r.lit.activities.ReplaceOne(ctx, bson.M{"_id": a.ID, "tenant_id": a.TenantID}, toLitActivityDoc(a))
	if err != nil {
		return lessonplan.Internal("falha ao gravar atividade", err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("atividade não encontrada")
	}
	return nil
}

// FindActivity busca uma atividade.
func (r *Repo) FindActivity(ctx context.Context, tenantID, id string) (*literacy.Activity, error) {
	var d litActivityDoc
	err := r.lit.activities.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return nil, lessonplan.NotFound("atividade não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar atividade", err)
	}
	return fromLitActivityDoc(d), nil
}

// ListActivities lista atividades, mais recentes primeiro.
func (r *Repo) ListActivities(ctx context.Context, tenantID string, f ports.ActivityFilter) ([]*literacy.Activity, error) {
	filter := bson.M{"tenant_id": tenantID}
	if f.AuthorID != "" {
		filter["author_id"] = f.AuthorID
	}
	if f.Status != "" {
		filter["status"] = string(f.Status)
	}
	if f.PromptID != "" {
		filter["prompt_id"] = f.PromptID
	}
	if len(f.AnyClassIDs) > 0 {
		filter["class_ids"] = bson.M{"$in": f.AnyClassIDs}
	}
	cur, err := r.lit.activities.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}).SetLimit(500))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar atividades", err)
	}
	var docs []litActivityDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao ler atividades", err)
	}
	out := make([]*literacy.Activity, 0, len(docs))
	for _, d := range docs {
		out = append(out, fromLitActivityDoc(d))
	}
	return out, nil
}
