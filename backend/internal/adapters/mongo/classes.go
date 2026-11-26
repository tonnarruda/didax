package mongo

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// CollClasses é a coleção de turmas.
const CollClasses = "classes"

type classDoc struct {
	ID        string       `bson:"_id"`
	TenantID  string       `bson:"tenant_id"`
	OwnerID   string       `bson:"owner_id"`
	Name      string       `bson:"name"`
	Grade     string       `bson:"grade"`
	Subject   string       `bson:"subject"`
	Students  []studentDoc `bson:"students"`
	Weekdays  []int        `bson:"weekdays,omitempty"`
	StartTime string       `bson:"start_time,omitempty"`
	CreatedAt time.Time    `bson:"created_at"`
	UpdatedAt time.Time    `bson:"updated_at"`
}

type studentDoc struct {
	ID        string    `bson:"id"`
	Name      string    `bson:"name"`
	Email     string    `bson:"email"`
	CreatedAt time.Time `bson:"created_at"`
}

func toClassDoc(c *classroom.Class) classDoc {
	students := make([]studentDoc, 0, len(c.Students))
	for _, s := range c.Students {
		students = append(students, studentDoc{
			ID: s.ID, Name: s.Name, Email: s.Email, CreatedAt: s.CreatedAt,
		})
	}
	return classDoc{
		ID: c.ID, TenantID: c.TenantID, OwnerID: c.OwnerID,
		Name: c.Name, Grade: c.Grade, Subject: c.Subject,
		Students: students, Weekdays: c.Weekdays, StartTime: c.StartTime,
		CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	}
}

func fromClassDoc(d classDoc) *classroom.Class {
	students := make([]classroom.Student, 0, len(d.Students))
	for _, s := range d.Students {
		students = append(students, classroom.Student{
			ID: s.ID, Name: s.Name, Email: s.Email, CreatedAt: s.CreatedAt,
		})
	}
	return &classroom.Class{
		ID: d.ID, TenantID: d.TenantID, OwnerID: d.OwnerID,
		Name: d.Name, Grade: d.Grade, Subject: d.Subject,
		Students: students, Weekdays: d.Weekdays, StartTime: d.StartTime,
		CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
}

// InsertClass grava uma turma nova.
func (r *Repo) InsertClass(ctx context.Context, c *classroom.Class) error {
	_, err := r.classes.InsertOne(ctx, toClassDoc(c))
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("turma já existe")
	}
	return err
}

// UpdateClass substitui a turma.
func (r *Repo) UpdateClass(ctx context.Context, c *classroom.Class) error {
	res, err := r.classes.ReplaceOne(ctx, bson.M{"_id": c.ID, "tenant_id": c.TenantID}, toClassDoc(c))
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("turma não encontrada")
	}
	return nil
}

// FindClassByID devolve a turma do tenant.
func (r *Repo) FindClassByID(ctx context.Context, tenantID, id string) (*classroom.Class, error) {
	var d classDoc
	err := r.classes.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("turma não encontrada")
	}
	if err != nil {
		return nil, err
	}
	return fromClassDoc(d), nil
}

// ListClasses lista as turmas (ownerID vazio = tenant inteiro).
func (r *Repo) ListClasses(ctx context.Context, tenantID, ownerID string) ([]*classroom.Class, error) {
	q := bson.M{"tenant_id": tenantID}
	if ownerID != "" {
		q["owner_id"] = ownerID
	}
	cur, err := r.classes.Find(ctx,
		q,
		options.Find().SetSort(bson.D{{Key: "name", Value: 1}}),
	)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	out := make([]*classroom.Class, 0)
	for cur.Next(ctx) {
		var d classDoc
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		out = append(out, fromClassDoc(d))
	}
	return out, cur.Err()
}

// DeleteClass remove a turma.
func (r *Repo) DeleteClass(ctx context.Context, tenantID, id string) error {
	res, err := r.classes.DeleteOne(ctx, bson.M{"_id": id, "tenant_id": tenantID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return lessonplan.NotFound("turma não encontrada")
	}
	return nil
}
