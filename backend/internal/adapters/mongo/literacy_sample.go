package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

type sampleCheckDoc struct {
	DrawID string    `bson:"draw_id"`
	At     time.Time `bson:"at"`
	By     string    `bson:"by"`
	OK     bool      `bson:"ok"`
	Note   string    `bson:"note,omitempty"`
}

type sampleEntryDoc struct {
	AttemptID   string    `bson:"attempt_id"`
	PublishedAt time.Time `bson:"published_at"`
}

type sampleClassDoc struct {
	ClassID  string           `bson:"class_id"`
	Universe []sampleEntryDoc `bson:"universe"`
	Chosen   []string         `bson:"chosen"`
}

// readingDrawDoc é um sorteio. Só traz códigos: nenhum dado do aluno.
type readingDrawDoc struct {
	ID       string           `bson:"_id"`
	TenantID string           `bson:"tenant_id"`
	Number   int              `bson:"number"`
	At       time.Time        `bson:"at"`
	By       string           `bson:"by"`
	Seed     string           `bson:"seed"`
	Percent  int              `bson:"percent"`
	Classes  []sampleClassDoc `bson:"classes"`
}

// ListPublishedReadings lista as leituras aprovadas para o sorteio.
func (r *Repo) ListPublishedReadings(ctx context.Context, tenantID string) ([]literacy.PublishedReading, error) {
	cur, err := r.lit.rattempts.Find(ctx, bson.M{"tenant_id": tenantID, "processing_status": string(literacy.ReadingPublished), "published_at": bson.M{"$ne": nil}},
		options.Find().SetProjection(bson.M{"class_id": 1, "published_at": 1, "submitted_at": 1, "parts.audio_key": 1, "sample_checks": 1}))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar leituras aprovadas", err)
	}
	var docs []readingAttemptDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao ler leituras aprovadas", err)
	}
	out := make([]literacy.PublishedReading, 0, len(docs))
	for _, d := range docs {
		out = append(out, fromReadingAttemptDoc(d).Published())
	}
	return out, nil
}

// InsertReadingDraw grava um sorteio.
func (r *Repo) InsertReadingDraw(ctx context.Context, d *literacy.ReadingDraw) error {
	doc := readingDrawDoc{ID: d.ID, TenantID: d.TenantID, Number: d.Number, At: d.At, By: d.By, Seed: d.Seed, Percent: d.Percent}
	for _, c := range d.Classes {
		cd := sampleClassDoc{ClassID: c.ClassID, Chosen: c.Chosen}
		for _, e := range c.Universe {
			cd.Universe = append(cd.Universe, sampleEntryDoc(e))
		}
		doc.Classes = append(doc.Classes, cd)
	}
	if _, err := r.lit.draws.InsertOne(ctx, doc); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return lessonplan.Conflict("outro sorteio acabou de ser feito; atualize a página")
		}
		return lessonplan.Internal("falha ao gravar o sorteio", err)
	}
	return nil
}

// ListReadingDraws lista os sorteios da escola.
func (r *Repo) ListReadingDraws(ctx context.Context, tenantID string) ([]*literacy.ReadingDraw, error) {
	cur, err := r.lit.draws.Find(ctx, bson.M{"tenant_id": tenantID}, options.Find().SetSort(bson.D{{Key: "number", Value: 1}}))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar sorteios", err)
	}
	var docs []readingDrawDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao ler sorteios", err)
	}
	out := make([]*literacy.ReadingDraw, 0, len(docs))
	for _, d := range docs {
		x := &literacy.ReadingDraw{ID: d.ID, TenantID: d.TenantID, Number: d.Number, At: d.At.UTC(), By: d.By, Seed: d.Seed, Percent: d.Percent}
		for _, c := range d.Classes {
			sc := literacy.SampleClass{ClassID: c.ClassID, Chosen: c.Chosen}
			for _, e := range c.Universe {
				sc.Universe = append(sc.Universe, literacy.SampleEntry{AttemptID: e.AttemptID, PublishedAt: e.PublishedAt.UTC()})
			}
			x.Classes = append(x.Classes, sc)
		}
		out = append(out, x)
	}
	return out, nil
}
