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

type litInterventionEventDoc struct {
	At     time.Time `bson:"at"`
	By     string    `bson:"by"`
	Status string    `bson:"status"`
	Note   string    `bson:"note"`
}

type litSnapshotDoc struct {
	Rank       float64   `bson:"rank"`
	Label      string    `bson:"label"`
	ActivityID string    `bson:"activity_id,omitempty"`
	At         time.Time `bson:"at"`
}

type litInterventionDoc struct {
	ID            string                    `bson:"_id"`
	TenantID      string                    `bson:"tenant_id"`
	StudentIDs    []string                  `bson:"student_ids"`
	StudentID     string                    `bson:"student_id,omitempty"` // registros antigos, de um aluno só
	ClassID       string                    `bson:"class_id"`
	Competency    string                    `bson:"competency"`
	Skill         string                    `bson:"skill"`
	Evidence      string                    `bson:"evidence"`
	Justification string                    `bson:"justification"`
	Activity      string                    `bson:"activity"`
	Goal          string                    `bson:"goal"`
	Origin        string                    `bson:"origin"`
	Status        string                    `bson:"status"`
	History       []litInterventionEventDoc `bson:"history"`
	ActivityIDs   []string                  `bson:"activity_ids,omitempty"`
	Baseline      map[string]litSnapshotDoc `bson:"baseline,omitempty"`
	Concluded     []string                  `bson:"concluded,omitempty"`
	CreatedBy     string                    `bson:"created_by"`
	CreatedAt     time.Time                 `bson:"created_at"`
	UpdatedAt     time.Time                 `bson:"updated_at"`
}

func toLitInterventionDoc(i *literacy.Intervention) litInterventionDoc {
	d := litInterventionDoc{ID: i.ID, TenantID: i.TenantID, StudentIDs: i.StudentIDs, ClassID: i.ClassID, Competency: i.Competency, Skill: i.Skill,
		Evidence: i.Evidence, Justification: i.Justification, Activity: i.Activity, Goal: i.Goal, Origin: i.Origin, Status: string(i.Status),
		CreatedBy: i.CreatedBy, CreatedAt: i.CreatedAt, UpdatedAt: i.UpdatedAt, History: []litInterventionEventDoc{},
		ActivityIDs: i.ActivityIDs, Concluded: i.Concluded}
	if len(i.Baseline) > 0 {
		d.Baseline = map[string]litSnapshotDoc{}
		for k, v := range i.Baseline {
			d.Baseline[k] = litSnapshotDoc{Rank: v.Rank, Label: v.Label, ActivityID: v.ActivityID, At: v.At}
		}
	}
	for _, e := range i.History {
		d.History = append(d.History, litInterventionEventDoc{At: e.At, By: e.By, Status: string(e.Status), Note: e.Note})
	}
	return d
}

func fromLitInterventionDoc(d litInterventionDoc) *literacy.Intervention {
	ids := d.StudentIDs
	if len(ids) == 0 && d.StudentID != "" {
		ids = []string{d.StudentID}
	}
	i := &literacy.Intervention{ID: d.ID, TenantID: d.TenantID, StudentIDs: ids, ClassID: d.ClassID, Origin: d.Origin,
		Status: literacy.InterventionStatus(d.Status), CreatedBy: d.CreatedBy, CreatedAt: d.CreatedAt.UTC(), UpdatedAt: d.UpdatedAt.UTC(),
		Recommendation: literacy.Recommendation{Competency: d.Competency, Skill: d.Skill, Evidence: d.Evidence, Justification: d.Justification, Activity: d.Activity, Goal: d.Goal}}
	for _, e := range d.History {
		i.History = append(i.History, literacy.InterventionEvent{At: e.At.UTC(), By: e.By, Status: literacy.InterventionStatus(e.Status), Note: e.Note})
	}
	i.ActivityIDs, i.Concluded = d.ActivityIDs, d.Concluded
	if len(d.Baseline) > 0 {
		i.Baseline = map[string]literacy.Snapshot{}
		for k, v := range d.Baseline {
			i.Baseline[k] = literacy.Snapshot{Rank: v.Rank, Label: v.Label, ActivityID: v.ActivityID, At: v.At.UTC()}
		}
	}
	return i
}

func (r *Repo) InsertLiteracyIntervention(ctx context.Context, i *literacy.Intervention) error {
	if _, err := r.lit.interventions.InsertOne(ctx, toLitInterventionDoc(i)); err != nil {
		return lessonplan.Internal("falha ao gravar intervenção", err)
	}
	return nil
}

func (r *Repo) UpdateLiteracyIntervention(ctx context.Context, i *literacy.Intervention) error {
	res, err := r.lit.interventions.ReplaceOne(ctx, bson.M{"_id": i.ID, "tenant_id": i.TenantID}, toLitInterventionDoc(i))
	if err != nil {
		return lessonplan.Internal("falha ao gravar intervenção", err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("intervenção não encontrada")
	}
	return nil
}

func (r *Repo) FindLiteracyIntervention(ctx context.Context, tenantID, id string) (*literacy.Intervention, error) {
	var d litInterventionDoc
	err := r.lit.interventions.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return nil, lessonplan.NotFound("intervenção não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar intervenção", err)
	}
	return fromLitInterventionDoc(d), nil
}

func (r *Repo) ListLiteracyInterventions(ctx context.Context, tenantID string, f ports.LiteracyInterventionFilter) ([]*literacy.Intervention, error) {
	filter := bson.M{"tenant_id": tenantID}
	if f.StudentID != "" {
		filter["$or"] = bson.A{bson.M{"student_ids": f.StudentID}, bson.M{"student_id": f.StudentID}}
	}
	if f.ClassID != "" {
		filter["class_id"] = f.ClassID
	}
	if f.ActivityID != "" {
		filter["activity_ids"] = f.ActivityID
	}
	cur, err := r.lit.interventions.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}).SetLimit(1000))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar intervenções", err)
	}
	var docs []litInterventionDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao ler intervenções", err)
	}
	out := make([]*literacy.Intervention, 0, len(docs))
	for _, d := range docs {
		out = append(out, fromLitInterventionDoc(d))
	}
	return out, nil
}
