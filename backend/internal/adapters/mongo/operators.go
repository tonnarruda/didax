package mongo

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

const (
	CollOperators = "operators"
	CollAuditLog  = "audit_log"
	maxAuditList  = 500
)

type operatorDoc struct {
	ID           string     `bson:"_id"`
	Email        string     `bson:"email"`
	Name         string     `bson:"name"`
	PasswordHash string     `bson:"password_hash"`
	Status       string     `bson:"status"`
	Role         string     `bson:"role,omitempty"`
	CreatedAt    time.Time  `bson:"created_at"`
	LastLoginAt  *time.Time `bson:"last_login_at,omitempty"`
}

type auditDoc struct {
	ID            string    `bson:"_id"`
	At            time.Time `bson:"at"`
	OperatorID    string    `bson:"operator_id"`
	OperatorEmail string    `bson:"operator_email"`
	Action        string    `bson:"action"`
	SchoolID      string    `bson:"school_id,omitempty"`
	Target        string    `bson:"target,omitempty"`
	Detail        string    `bson:"detail,omitempty"`
	Origin        string    `bson:"origin,omitempty"`
	Result        string    `bson:"result,omitempty"`
}

func (r *Repo) ensureBackofficeIndexes(ctx context.Context) error {
	if _, err := r.operators.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true),
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollOperators, err)
	}
	if _, err := r.audit.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "at", Value: -1}}},
		{Keys: bson.D{{Key: "school_id", Value: 1}, {Key: "at", Value: -1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollAuditLog, err)
	}
	return nil
}

func toOperatorDoc(o *operator.Operator) operatorDoc {
	return operatorDoc{
		ID: o.ID, Email: operator.NormalizeEmail(o.Email), Name: o.Name, PasswordHash: o.PasswordHash,
		Status: string(o.Status), Role: string(o.Role), CreatedAt: o.CreatedAt, LastLoginAt: o.LastLoginAt,
	}
}

func (d operatorDoc) toDomain() *operator.Operator {
	return &operator.Operator{
		ID: d.ID, Email: d.Email, Name: d.Name, PasswordHash: d.PasswordHash,
		Status: operator.Status(d.Status), Role: operator.Role(d.Role), CreatedAt: d.CreatedAt.UTC(), LastLoginAt: d.LastLoginAt,
	}
}

// InsertOperator grava um operador; e-mail único.
func (r *Repo) InsertOperator(ctx context.Context, o *operator.Operator) error {
	_, err := r.operators.InsertOne(ctx, toOperatorDoc(o))
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("operador já existe")
	}
	return err
}

// UpdateOperator substitui o operador.
func (r *Repo) UpdateOperator(ctx context.Context, o *operator.Operator) error {
	res, err := r.operators.ReplaceOne(ctx, bson.M{"_id": o.ID}, toOperatorDoc(o))
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("operador não encontrado")
	}
	return nil
}

func (r *Repo) findOperator(ctx context.Context, filter bson.M) (*operator.Operator, error) {
	var d operatorDoc
	err := r.operators.FindOne(ctx, filter).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("operador não encontrado")
	}
	if err != nil {
		return nil, err
	}
	return d.toDomain(), nil
}

// FindOperatorByEmail busca pelo e-mail normalizado.
func (r *Repo) FindOperatorByEmail(ctx context.Context, email string) (*operator.Operator, error) {
	e := operator.NormalizeEmail(email)
	if e == "" {
		return nil, lessonplan.NotFound("operador não encontrado")
	}
	return r.findOperator(ctx, bson.M{"email": e})
}

// ListOperators devolve todos os operadores, por nome.
func (r *Repo) ListOperators(ctx context.Context) ([]*operator.Operator, error) {
	cur, err := r.operators.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "name", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := make([]*operator.Operator, 0)
	for cur.Next(ctx) {
		var d operatorDoc
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		out = append(out, d.toDomain())
	}
	return out, cur.Err()
}

// FindOperatorByID busca pelo ID.
func (r *Repo) FindOperatorByID(ctx context.Context, id string) (*operator.Operator, error) {
	return r.findOperator(ctx, bson.M{"_id": id})
}

// AppendAudit inclui uma entrada no log.
func (r *Repo) AppendAudit(ctx context.Context, e operator.AuditEntry) error {
	_, err := r.audit.InsertOne(ctx, auditDoc{
		ID: e.ID, At: e.At, OperatorID: e.OperatorID, OperatorEmail: e.OperatorEmail,
		Action: e.Action, SchoolID: e.SchoolID, Target: e.Target, Detail: e.Detail,
		Origin: e.Origin, Result: e.Result,
	})
	return err
}

// ListAudit devolve as entradas mais recentes primeiro.
func (r *Repo) ListAudit(ctx context.Context, f ports.AuditFilter) ([]operator.AuditEntry, error) {
	q := bson.M{}
	if f.SchoolID != "" {
		q["school_id"] = f.SchoolID
	}
	if f.OperatorID != "" {
		q["operator_id"] = f.OperatorID
	}
	if f.Action != "" {
		q["action"] = f.Action
	} else if f.ActionPrefix != "" {
		q["action"] = bson.M{"$regex": "^" + regexp.QuoteMeta(f.ActionPrefix)}
	}
	if f.Target != "" {
		q["target"] = f.Target
	}
	if !f.From.IsZero() || !f.To.IsZero() {
		at := bson.M{}
		if !f.From.IsZero() {
			at["$gte"] = f.From
		}
		if !f.To.IsZero() {
			at["$lte"] = f.To
		}
		q["at"] = at
	}
	limit := f.Limit
	if limit <= 0 || limit > maxAuditList {
		limit = maxAuditList
	}
	cur, err := r.audit.Find(ctx, q, options.Find().SetSort(bson.D{{Key: "at", Value: -1}}).SetLimit(int64(limit)))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := make([]operator.AuditEntry, 0)
	for cur.Next(ctx) {
		var d auditDoc
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		out = append(out, operator.AuditEntry{
			ID: d.ID, At: d.At.UTC(), OperatorID: d.OperatorID, OperatorEmail: d.OperatorEmail,
			Action: d.Action, SchoolID: d.SchoolID, Target: d.Target, Detail: d.Detail,
			Origin: d.Origin, Result: d.Result,
		})
	}
	return out, cur.Err()
}
