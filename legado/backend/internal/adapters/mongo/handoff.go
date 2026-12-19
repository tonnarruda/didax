package mongo

import (
	"context"
	"errors"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

const CollHandoffs = "handoffs"

type handoffSeedDoc struct {
	SourcePlanID    string   `bson:"source_plan_id"`
	Title           string   `bson:"title"`
	Subject         string   `bson:"subject"`
	Grade           string   `bson:"grade"`
	DurationMinutes int      `bson:"duration_minutes"`
	Objectives      []string `bson:"objectives,omitempty"`
	Competencies    []refDoc `bson:"competencies,omitempty"`
	Skills          []refDoc `bson:"skills,omitempty"`
	Outline         []string `bson:"outline,omitempty"`
	Syllabus        string   `bson:"syllabus,omitempty"`
}

type handoffDoc struct {
	ID       string         `bson:"_id"`
	TenantID string         `bson:"tenant_id"`
	OwnerID  string         `bson:"owner_id"`
	Module   string         `bson:"module"`
	Seed     handoffSeedDoc `bson:"seed"`
}

func toHandoffDoc(tenantID, ownerID, module string, h lessonplan.Handoff) handoffDoc {
	comps := make([]refDoc, 0, len(h.Seed.Competencies))
	for _, r := range h.Seed.Competencies {
		comps = append(comps, refDoc{Code: r.Code, Description: r.Description})
	}
	skills := make([]refDoc, 0, len(h.Seed.Skills))
	for _, r := range h.Seed.Skills {
		skills = append(skills, refDoc{Code: r.Code, Description: r.Description})
	}
	return handoffDoc{
		ID:       tenantID + "/" + ownerID + "/" + module,
		TenantID: tenantID, OwnerID: ownerID, Module: module,
		Seed: handoffSeedDoc{
			SourcePlanID: h.Seed.SourcePlanID, Title: h.Seed.Title, Subject: h.Seed.Subject,
			Grade: h.Seed.Grade, DurationMinutes: h.Seed.DurationMinutes,
			Objectives: h.Seed.Objectives, Competencies: comps, Skills: skills,
			Outline: h.Seed.Outline, Syllabus: h.Seed.Syllabus,
		},
	}
}

func (d handoffDoc) toDomain() *lessonplan.Handoff {
	comps := make([]lessonplan.BNCCRef, 0, len(d.Seed.Competencies))
	for _, r := range d.Seed.Competencies {
		comps = append(comps, lessonplan.BNCCRef{Code: r.Code, Description: r.Description})
	}
	skills := make([]lessonplan.BNCCRef, 0, len(d.Seed.Skills))
	for _, r := range d.Seed.Skills {
		skills = append(skills, lessonplan.BNCCRef{Code: r.Code, Description: r.Description})
	}
	h := lessonplan.Handoff{
		Module: d.Module,
		Seed: lessonplan.HandoffSeed{
			SourcePlanID: d.Seed.SourcePlanID, Title: d.Seed.Title, Subject: d.Seed.Subject,
			Grade: d.Seed.Grade, DurationMinutes: d.Seed.DurationMinutes,
			Objectives: d.Seed.Objectives, Competencies: comps, Skills: skills,
			Outline: d.Seed.Outline, Syllabus: d.Seed.Syllabus,
		},
	}
	cloned := h.Clone()
	return &cloned
}

// UpsertHandoff grava a semente do usuário para o módulo de destino.
func (r *Repo) UpsertHandoff(ctx context.Context, tenantID, ownerID, module string, handoff lessonplan.Handoff) error {
	tenantID, ownerID, module = strings.TrimSpace(tenantID), strings.TrimSpace(ownerID), strings.TrimSpace(module)
	if tenantID == "" || ownerID == "" || module == "" {
		return lessonplan.Invalid("handoff inválido", lessonplan.FieldError{Field: "handoff", Reason: "required"})
	}
	doc := toHandoffDoc(tenantID, ownerID, module, handoff)
	_, err := r.handoffs.ReplaceOne(ctx, bson.M{"_id": doc.ID}, doc, options.Replace().SetUpsert(true))
	if err != nil {
		return lessonplan.Internal("falha ao gravar handoff", err)
	}
	return nil
}

// FindHandoff busca a semente persistida do usuário.
func (r *Repo) FindHandoff(ctx context.Context, tenantID, ownerID, module string) (*lessonplan.Handoff, error) {
	var d handoffDoc
	err := r.handoffs.FindOne(ctx, bson.M{
		"tenant_id": tenantID, "owner_id": ownerID, "module": module,
	}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("handoff não encontrado")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar handoff", err)
	}
	return d.toDomain(), nil
}
