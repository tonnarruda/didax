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

type topicDoc struct {
	ID              string          `bson:"_id"`
	TenantID        string          `bson:"tenant_id"`
	Theme           string          `bson:"theme"`
	Context         string          `bson:"context"`
	Area            string          `bson:"area"`
	Grades          []string        `bson:"grades"`
	MotivatingTexts []motivatingDoc `bson:"motivating_texts"`
	Source          string          `bson:"source"`
	Year            int             `bson:"year"`
	Difficulty      string          `bson:"difficulty"`
	SkillCodes      []string        `bson:"skill_codes"`
	Provisional     bool            `bson:"provisional,omitempty"`
	CreatedBy       string          `bson:"created_by"`
	CreatedAt       time.Time       `bson:"created_at"`
}

func toTopicDoc(t *literacy.Topic) topicDoc {
	d := topicDoc{ID: t.ID, TenantID: storedTenant(t.TenantID), Theme: t.Theme, Context: t.Context, Area: t.Area, Source: t.Source,
		Year: t.Year, Difficulty: t.Difficulty, SkillCodes: nonNil(t.SkillCodes), Provisional: t.Provisional, CreatedBy: t.CreatedBy,
		CreatedAt: t.CreatedAt, Grades: []string{}, MotivatingTexts: []motivatingDoc{}}
	for _, g := range t.Grades {
		d.Grades = append(d.Grades, string(g))
	}
	for _, m := range t.MotivatingTexts {
		d.MotivatingTexts = append(d.MotivatingTexts, motivatingDoc(m))
	}
	return d
}

func fromTopicDoc(d topicDoc) *literacy.Topic {
	t := &literacy.Topic{ID: d.ID, TenantID: domainTenant(d.TenantID), Theme: d.Theme, Context: d.Context, Area: d.Area, Source: d.Source,
		Year: d.Year, Difficulty: d.Difficulty, SkillCodes: d.SkillCodes, Provisional: d.Provisional, CreatedBy: d.CreatedBy, CreatedAt: d.CreatedAt.UTC()}
	for _, g := range d.Grades {
		t.Grades = append(t.Grades, literacy.Grade(g))
	}
	for _, m := range d.MotivatingTexts {
		t.MotivatingTexts = append(t.MotivatingTexts, literacy.MotivatingText(m))
	}
	return t
}

// InsertTopic grava um tema.
func (r *Repo) InsertTopic(ctx context.Context, t *literacy.Topic) error {
	if _, err := r.lit.topics.InsertOne(ctx, toTopicDoc(t)); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return lessonplan.Conflict("tema já existe")
		}
		return lessonplan.Internal("falha ao gravar tema", err)
	}
	return nil
}

// FindTopic acha um tema da escola ou DIDAX.
func (r *Repo) FindTopic(ctx context.Context, tenantID, id string) (*literacy.Topic, error) {
	var d topicDoc
	err := r.lit.topics.FindOne(ctx, bson.M{"_id": id, "tenant_id": visibleTenants(tenantID)}).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return nil, lessonplan.NotFound("tema não encontrado")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar tema", err)
	}
	return fromTopicDoc(d), nil
}

// ListTopics lista os temas visíveis para a escola.
func (r *Repo) ListTopics(ctx context.Context, tenantID string, f ports.TopicFilter) ([]*literacy.Topic, error) {
	filter := bson.M{"tenant_id": visibleTenants(tenantID)}
	if f.Grade != "" {
		filter["grades"] = string(f.Grade)
	}
	if f.Area != "" {
		filter["area"] = f.Area
	}
	cur, err := r.lit.topics.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "theme", Value: 1}}).SetLimit(500))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar temas", err)
	}
	var docs []topicDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao ler temas", err)
	}
	out := make([]*literacy.Topic, 0, len(docs))
	for _, d := range docs {
		if t := fromTopicDoc(d); t.Matches(f.Query) {
			out = append(out, t)
		}
	}
	return out, nil
}

// SeedTopics grava os temas DIDAX que faltam (idempotente).
func (r *Repo) SeedTopics(ctx context.Context, ts []*literacy.Topic) error {
	for _, t := range ts {
		d := toTopicDoc(t)
		if _, err := r.lit.topics.UpdateOne(ctx, bson.M{"_id": d.ID, "tenant_id": globalTenant}, bson.M{"$setOnInsert": d},
			options.Update().SetUpsert(true)); err != nil && !mongo.IsDuplicateKeyError(err) {
			return lessonplan.Internal("falha ao semear temas", err)
		}
	}
	return nil
}
