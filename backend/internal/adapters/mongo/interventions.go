package mongo

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// CollInterventions guarda as intervenções pedagógicas (F2-08).
const CollInterventions = "interventions"

type interventionDoc struct {
	ID              string               `bson:"_id"`
	TenantID        string               `bson:"tenant_id"`
	ClassID         string               `bson:"class_id"`
	Subject         string               `bson:"subject"`
	Title           string               `bson:"title"`
	SkillCodes      []string             `bson:"skill_codes"`
	StudentIDs      []string             `bson:"student_ids"`
	Baseline        *recoveryDoc         `bson:"baseline"`
	Final           *recoveryDoc         `bson:"final,omitempty"`
	ActivityIDs     []string             `bson:"activity_ids"`
	Notes           string               `bson:"notes,omitempty"`
	Plan            *interventionPlanDoc `bson:"plan,omitempty"`
	SuggestionID    string               `bson:"suggestion_id,omitempty"`
	ResponsibleID   string               `bson:"responsible_id"`
	ResponsibleName string               `bson:"responsible_name"`
	CreatedBy       string               `bson:"created_by"`
	Status          intervention.Status  `bson:"status"`
	ClosedAt        *time.Time           `bson:"closed_at,omitempty"`
	CreatedAt       time.Time            `bson:"created_at"`
	UpdatedAt       time.Time            `bson:"updated_at"`
}

type interventionPlanDoc struct {
	Objective       string   `bson:"objective"`
	Strategies      []string `bson:"strategies"`
	Activities      []string `bson:"activities"`
	SuccessCriteria string   `bson:"success_criteria"`
}

func toInterventionDoc(it *intervention.Intervention) interventionDoc {
	return interventionDoc{
		ID: it.ID, TenantID: it.TenantID, ClassID: it.ClassID, Subject: it.Subject, Title: it.Title,
		SkillCodes: nonNil(it.SkillCodes), StudentIDs: nonNil(it.StudentIDs), Baseline: toRecoveryDoc(it.Baseline), Final: toRecoveryDoc(it.Final),
		ActivityIDs: nonNil(it.ActivityIDs), Notes: it.Notes, ResponsibleID: it.ResponsibleID, ResponsibleName: it.ResponsibleName,
		CreatedBy: it.CreatedBy, Status: it.Status, ClosedAt: it.ClosedAt, CreatedAt: it.CreatedAt, UpdatedAt: it.UpdatedAt,
		Plan: (*interventionPlanDoc)(it.Plan), SuggestionID: it.SuggestionID,
	}
}

func fromInterventionDoc(d interventionDoc) *intervention.Intervention {
	it := &intervention.Intervention{
		ID: d.ID, TenantID: d.TenantID, ClassID: d.ClassID, Subject: d.Subject, Title: d.Title,
		SkillCodes: d.SkillCodes, StudentIDs: d.StudentIDs, Baseline: fromRecoveryDoc(d.Baseline), Final: fromRecoveryDoc(d.Final),
		ActivityIDs: d.ActivityIDs, Notes: d.Notes, ResponsibleID: d.ResponsibleID, ResponsibleName: d.ResponsibleName,
		CreatedBy: d.CreatedBy, Status: d.Status, CreatedAt: d.CreatedAt.UTC(), UpdatedAt: d.UpdatedAt.UTC(),
		Plan: (*intervention.Plan)(d.Plan), SuggestionID: d.SuggestionID,
	}
	if d.ClosedAt != nil {
		t := d.ClosedAt.UTC()
		it.ClosedAt = &t
	}
	return it
}

func nonNil(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

func (r *Repo) ensureInterventionIndexes(ctx context.Context) error {
	_, err := r.interventions.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "class_id", Value: 1}, {Key: "created_at", Value: -1}}},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "status", Value: 1}, {Key: "created_at", Value: -1}}},
		// LGPD (F4-03): achar as intervenções de um aluno.
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "student_ids", Value: 1}}},
	})
	return err
}

func (r *Repo) InsertIntervention(ctx context.Context, it *intervention.Intervention) error {
	if _, err := r.interventions.InsertOne(ctx, toInterventionDoc(it)); err != nil {
		return lessonplan.Internal("falha ao gravar a intervenção", err)
	}
	return nil
}

func (r *Repo) UpdateIntervention(ctx context.Context, it *intervention.Intervention) error {
	res, err := r.interventions.ReplaceOne(ctx, bson.M{"_id": it.ID, "tenant_id": it.TenantID}, toInterventionDoc(it))
	if err != nil {
		return lessonplan.Internal("falha ao atualizar a intervenção", err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("intervenção não encontrada")
	}
	return nil
}

func (r *Repo) FindInterventionByID(ctx context.Context, tenantID, id string) (*intervention.Intervention, error) {
	var d interventionDoc
	err := r.interventions.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("intervenção não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar a intervenção", err)
	}
	return fromInterventionDoc(d), nil
}

func (r *Repo) ListInterventions(ctx context.Context, tenantID string, f ports.InterventionFilter) ([]*intervention.Intervention, error) {
	q := bson.M{"tenant_id": tenantID}
	if f.ClassIDs != nil {
		q["class_id"] = bson.M{"$in": f.ClassIDs}
	}
	if f.Status != "" {
		q["status"] = f.Status
	}
	cur, err := r.interventions.Find(ctx, q, options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}, {Key: "_id", Value: -1}}))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar as intervenções", err)
	}
	var docs []interventionDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao listar as intervenções", err)
	}
	out := make([]*intervention.Intervention, 0, len(docs))
	for _, d := range docs {
		out = append(out, fromInterventionDoc(d))
	}
	return out, nil
}
