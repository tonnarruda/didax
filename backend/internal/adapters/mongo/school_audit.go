package mongo

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// CollSchoolAudit guarda o histórico de alterações da escola (F0-06). Tem
// tenant_id: o vigia de isolamento confere toda leitura. Sem prazo de
// retenção: é registro de nota e de fechamento.
const CollSchoolAudit = "school_audit"

type schoolAuditChangeDoc struct {
	Field  string `bson:"field"`
	Before string `bson:"before,omitempty"`
	After  string `bson:"after,omitempty"`
}

type schoolAuditDoc struct {
	ID          string                 `bson:"_id"`
	TenantID    string                 `bson:"tenant_id"`
	At          time.Time              `bson:"at"`
	ActorID     string                 `bson:"actor_id"`
	ActorName   string                 `bson:"actor_name"`
	ActorRole   string                 `bson:"actor_role"`
	Action      string                 `bson:"action"`
	ClassIDs    []string               `bson:"class_ids"`
	Target      string                 `bson:"target"`
	TargetLabel string                 `bson:"target_label,omitempty"`
	Changes     []schoolAuditChangeDoc `bson:"changes,omitempty"`
	Reason      string                 `bson:"reason,omitempty"`
	Origin      string                 `bson:"origin"`
	RequestID   string                 `bson:"request_id,omitempty"`
}

func (r *Repo) ensureSchoolAuditIndexes(ctx context.Context) error {
	_, err := r.schoolAudit.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "at", Value: -1}}},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "class_ids", Value: 1}, {Key: "at", Value: -1}}},
	})
	if err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollSchoolAudit, err)
	}
	return nil
}

// AppendSchoolAudit inclui uma alteração.
func (r *Repo) AppendSchoolAudit(ctx context.Context, e audit.Entry) error {
	classIDs := e.ClassIDs
	if classIDs == nil {
		classIDs = []string{}
	}
	d := schoolAuditDoc{ID: e.ID, TenantID: e.TenantID, At: e.At.UTC(), ActorID: e.ActorID, ActorName: e.ActorName, ActorRole: e.ActorRole,
		Action: e.Action, ClassIDs: classIDs, Target: e.Target, TargetLabel: e.TargetLabel, Reason: e.Reason, Origin: e.Origin, RequestID: e.RequestID}
	for _, c := range e.Changes {
		d.Changes = append(d.Changes, schoolAuditChangeDoc{Field: c.Field, Before: c.Before, After: c.After})
	}
	_, err := r.schoolAudit.InsertOne(ctx, d)
	return err
}

// ListSchoolAudit devolve o histórico da escola, mais recente primeiro.
func (r *Repo) ListSchoolAudit(ctx context.Context, tenantID string, f ports.SchoolAuditFilter) ([]audit.Entry, error) {
	q := bson.M{"tenant_id": tenantID, "at": bson.M{"$gte": f.Since.UTC()}}
	if len(f.Actions) > 0 {
		q["action"] = bson.M{"$in": f.Actions}
	}
	if f.ClassIDs != nil {
		// As alterações das turmas pedidas e as da escola toda (calendário).
		q["$or"] = bson.A{bson.M{"class_ids": bson.M{"$in": f.ClassIDs}}, bson.M{"class_ids": bson.M{"$size": 0}}}
	}
	limit := f.Limit
	if limit <= 0 || limit > 500 {
		limit = 500
	}
	cur, err := r.schoolAudit.Find(ctx, q, options.Find().SetSort(bson.D{{Key: "at", Value: -1}, {Key: "_id", Value: -1}}).SetLimit(int64(limit)))
	if err != nil {
		return nil, err
	}
	var docs []schoolAuditDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]audit.Entry, 0, len(docs))
	for _, d := range docs {
		e := audit.Entry{ID: d.ID, TenantID: d.TenantID, At: d.At.UTC(), ActorID: d.ActorID, ActorName: d.ActorName, ActorRole: d.ActorRole,
			Action: d.Action, ClassIDs: d.ClassIDs, Target: d.Target, TargetLabel: d.TargetLabel, Reason: d.Reason, Origin: d.Origin, RequestID: d.RequestID}
		for _, c := range d.Changes {
			e.Changes = append(e.Changes, audit.Change{Field: c.Field, Before: c.Before, After: c.After})
		}
		out = append(out, e)
	}
	return out, nil
}
