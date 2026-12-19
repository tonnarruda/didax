package mongo

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/observation"
)

// CollObservations guarda as observações pedagógicas sobre alunos (F2-05).
// Dado sensível de menor: a anonimização (F4-03) apaga.
const CollObservations = "student_observations"

type observationDoc struct {
	ID         string    `bson:"_id"`
	TenantID   string    `bson:"tenant_id"`
	ClassID    string    `bson:"class_id"`
	StudentID  string    `bson:"student_id"`
	AuthorID   string    `bson:"author_id"`
	AuthorName string    `bson:"author_name"`
	Text       string    `bson:"text"`
	SkillCode  string    `bson:"skill_code,omitempty"`
	CreatedAt  time.Time `bson:"created_at"`
	UpdatedAt  time.Time `bson:"updated_at"`
}

func toObservationDoc(o *observation.Observation) observationDoc {
	return observationDoc{o.ID, o.TenantID, o.ClassID, o.StudentID, o.AuthorID, o.AuthorName, o.Text, o.SkillCode, o.CreatedAt, o.UpdatedAt}
}

func fromObservationDoc(d observationDoc) *observation.Observation {
	return &observation.Observation{ID: d.ID, TenantID: d.TenantID, ClassID: d.ClassID, StudentID: d.StudentID, AuthorID: d.AuthorID,
		AuthorName: d.AuthorName, Text: d.Text, SkillCode: d.SkillCode, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt}
}

func (r *Repo) ensureObservationIndexes(ctx context.Context) error {
	_, err := r.observations.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "class_id", Value: 1}, {Key: "student_id", Value: 1}, {Key: "created_at", Value: -1}}},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "student_id", Value: 1}}},
	})
	return err
}

func (r *Repo) InsertObservation(ctx context.Context, o *observation.Observation) error {
	if _, err := r.observations.InsertOne(ctx, toObservationDoc(o)); err != nil {
		return lessonplan.Internal("falha ao gravar a observação", err)
	}
	return nil
}

func (r *Repo) UpdateObservation(ctx context.Context, o *observation.Observation) error {
	res, err := r.observations.ReplaceOne(ctx, bson.M{"_id": o.ID, "tenant_id": o.TenantID}, toObservationDoc(o))
	if err != nil {
		return lessonplan.Internal("falha ao atualizar a observação", err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("observação não encontrada")
	}
	return nil
}

func (r *Repo) DeleteObservation(ctx context.Context, tenantID, id string) error {
	res, err := r.observations.DeleteOne(ctx, bson.M{"_id": id, "tenant_id": tenantID})
	if err != nil {
		return lessonplan.Internal("falha ao apagar a observação", err)
	}
	if res.DeletedCount == 0 {
		return lessonplan.NotFound("observação não encontrada")
	}
	return nil
}

func (r *Repo) FindObservationByID(ctx context.Context, tenantID, id string) (*observation.Observation, error) {
	var d observationDoc
	err := r.observations.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("observação não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar a observação", err)
	}
	return fromObservationDoc(d), nil
}

func (r *Repo) ListObservations(ctx context.Context, tenantID, classID, studentID string) ([]*observation.Observation, error) {
	cur, err := r.observations.Find(ctx, bson.M{"tenant_id": tenantID, "class_id": classID, "student_id": studentID},
		options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}, {Key: "_id", Value: -1}}))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar as observações", err)
	}
	var docs []observationDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao listar as observações", err)
	}
	out := make([]*observation.Observation, 0, len(docs))
	for _, d := range docs {
		out = append(out, fromObservationDoc(d))
	}
	return out, nil
}
