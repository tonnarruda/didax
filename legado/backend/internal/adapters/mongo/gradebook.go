package mongo

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/gradebook"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

const (
	// CollPeriodClosures guarda o fechamento de cada turma por período.
	CollPeriodClosures = "period_closures"
	// CollPeriodResults guarda as fotos do boletim (todas as versões).
	CollPeriodResults = "period_results"
)

type reopenDoc struct {
	By     string    `bson:"by"`
	ByName string    `bson:"by_name"`
	At     time.Time `bson:"at"`
	Reason string    `bson:"reason"`
}

type closureDoc struct {
	TenantID     string      `bson:"tenant_id"`
	ClassID      string      `bson:"class_id"`
	Subject      string      `bson:"subject"`
	PeriodID     string      `bson:"period_id"`
	Status       string      `bson:"status"`
	ClosedBy     string      `bson:"closed_by,omitempty"`
	ClosedByName string      `bson:"closed_by_name,omitempty"`
	ClosedAt     *time.Time  `bson:"closed_at,omitempty"`
	Version      int         `bson:"version"`
	Reopens      []reopenDoc `bson:"reopens,omitempty"`
	UpdatedAt    time.Time   `bson:"updated_at"`
}

type resultItemDoc struct {
	AssessmentID string   `bson:"assessment_id"`
	Title        string   `bson:"title"`
	Kind         string   `bson:"kind"`
	Counts       bool     `bson:"counts"`
	Weight       float64  `bson:"weight"`
	Score        *float64 `bson:"score,omitempty"`
}

type resultDoc struct {
	TenantID    string          `bson:"tenant_id"`
	ClassID     string          `bson:"class_id"`
	Subject     string          `bson:"subject"`
	PeriodID    string          `bson:"period_id"`
	StudentID   string          `bson:"student_id"`
	StudentName string          `bson:"student_name"`
	Average     *float64        `bson:"average,omitempty"`
	Attendance  *float64        `bson:"attendance,omitempty"`
	Present     int             `bson:"present"`
	Sessions    int             `bson:"sessions"`
	Items       []resultItemDoc `bson:"items"`
	Version     int             `bson:"version"`
	ClosedAt    time.Time       `bson:"closed_at"`
}

func (d closureDoc) toDomain() *gradebook.Closure {
	c := &gradebook.Closure{TenantID: d.TenantID, ClassID: d.ClassID, Subject: d.Subject, PeriodID: d.PeriodID, Status: gradebook.Status(d.Status),
		ClosedBy: d.ClosedBy, ClosedByName: d.ClosedByName, ClosedAt: d.ClosedAt, Version: d.Version, UpdatedAt: d.UpdatedAt}
	for _, r := range d.Reopens {
		c.Reopens = append(c.Reopens, gradebook.Reopen{By: r.By, ByName: r.ByName, At: r.At, Reason: r.Reason})
	}
	return c
}

func (r *Repo) ensureGradebookIndexes(ctx context.Context) error {
	// F1-02: o fechamento passou a ser por disciplina; o índice único antigo
	// (turma + período) impediria fechar a segunda disciplina.
	dropIndexIfExists(ctx, r.closures, "tenant_id_1_class_id_1_period_id_1")
	if _, err := r.closures.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tenant_id", Value: 1}, {Key: "class_id", Value: 1}, {Key: "subject", Value: 1}, {Key: "period_id", Value: 1}},
		Options: options.Index().SetUnique(true),
	}); err != nil {
		return err
	}
	_, err := r.results.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "student_id", Value: 1}},
	})
	return err
}

// GetClosure busca o fechamento da turma no período.
func (r *Repo) GetClosure(ctx context.Context, tenantID, classID, subject, periodID string) (*gradebook.Closure, error) {
	var doc closureDoc
	err := r.closures.FindOne(ctx, bson.M{"tenant_id": tenantID, "class_id": classID, "subject": subject, "period_id": periodID}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("período sem fechamento")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar fechamento", err)
	}
	return doc.toDomain(), nil
}

// UpsertClosure grava o fechamento.
func (r *Repo) UpsertClosure(ctx context.Context, c *gradebook.Closure) error {
	doc := closureDoc{TenantID: c.TenantID, ClassID: c.ClassID, Subject: c.Subject, PeriodID: c.PeriodID, Status: string(c.Status),
		ClosedBy: c.ClosedBy, ClosedByName: c.ClosedByName, ClosedAt: c.ClosedAt, Version: c.Version, UpdatedAt: c.UpdatedAt}
	for _, ro := range c.Reopens {
		doc.Reopens = append(doc.Reopens, reopenDoc{By: ro.By, ByName: ro.ByName, At: ro.At, Reason: ro.Reason})
	}
	_, err := r.closures.ReplaceOne(ctx, bson.M{"tenant_id": c.TenantID, "class_id": c.ClassID, "subject": c.Subject, "period_id": c.PeriodID},
		doc, options.Replace().SetUpsert(true))
	if err != nil {
		return lessonplan.Internal("falha ao gravar fechamento", err)
	}
	return nil
}

// ListClosures lista os fechamentos das turmas.
func (r *Repo) ListClosures(ctx context.Context, tenantID string, classIDs []string) ([]*gradebook.Closure, error) {
	cur, err := r.closures.Find(ctx, bson.M{"tenant_id": tenantID, "class_id": bson.M{"$in": classIDs}})
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar fechamentos", err)
	}
	var docs []closureDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao ler fechamentos", err)
	}
	out := make([]*gradebook.Closure, 0, len(docs))
	for _, d := range docs {
		out = append(out, d.toDomain())
	}
	return out, nil
}

// InsertResults grava a foto do fechamento.
func (r *Repo) InsertResults(ctx context.Context, results []gradebook.StudentResult) error {
	if len(results) == 0 {
		return nil
	}
	docs := make([]any, 0, len(results))
	for _, s := range results {
		d := resultDoc{TenantID: s.TenantID, ClassID: s.ClassID, Subject: s.Subject, PeriodID: s.PeriodID, StudentID: s.StudentID, StudentName: s.StudentName,
			Average: s.Average, Attendance: s.Attendance, Present: s.Present, Sessions: s.Sessions, Version: s.Version, ClosedAt: s.ClosedAt,
			Items: []resultItemDoc{}}
		for _, it := range s.Items {
			d.Items = append(d.Items, resultItemDoc{AssessmentID: it.AssessmentID, Title: it.Title, Kind: it.Kind, Counts: it.Counts, Weight: it.Weight, Score: it.Score})
		}
		docs = append(docs, d)
	}
	if _, err := r.results.InsertMany(ctx, docs); err != nil {
		return lessonplan.Internal("falha ao gravar boletim", err)
	}
	return nil
}

// ListStudentResults lista as fotos do aluno (todas as versões).
func (r *Repo) ListStudentResults(ctx context.Context, tenantID, studentID string) ([]gradebook.StudentResult, error) {
	cur, err := r.results.Find(ctx, bson.M{"tenant_id": tenantID, "student_id": studentID})
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar boletim", err)
	}
	var docs []resultDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao ler boletim", err)
	}
	out := make([]gradebook.StudentResult, 0, len(docs))
	for _, d := range docs {
		s := gradebook.StudentResult{TenantID: d.TenantID, ClassID: d.ClassID, Subject: d.Subject, PeriodID: d.PeriodID, StudentID: d.StudentID, StudentName: d.StudentName,
			Average: d.Average, Attendance: d.Attendance, Present: d.Present, Sessions: d.Sessions, Version: d.Version, ClosedAt: d.ClosedAt}
		for _, it := range d.Items {
			s.Items = append(s.Items, gradebook.ResultItem{AssessmentID: it.AssessmentID, Title: it.Title, Kind: it.Kind, Counts: it.Counts, Weight: it.Weight, Score: it.Score})
		}
		out = append(out, s)
	}
	return out, nil
}
