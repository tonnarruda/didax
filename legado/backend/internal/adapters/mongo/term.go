package mongo

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
)

// CollSchoolTerms é a coleção do ano letivo das escolas.
const CollSchoolTerms = "school_terms"

type periodDoc struct {
	ID    string `bson:"id"`
	Name  string `bson:"name"`
	Start string `bson:"start"`
	End   string `bson:"end"`
}

type termDoc struct {
	TenantID      string      `bson:"tenant_id"`
	Year          int         `bson:"year"`
	Periods       []periodDoc `bson:"periods"`
	MinGrade      float64     `bson:"min_grade"`
	MinAttendance float64     `bson:"min_attendance"`
	// Diagnosis ausente em ano letivo gravado antes da F2-02: vale o padrão.
	Diagnosis *diagnosisDoc `bson:"diagnosis,omitempty"`
	UpdatedAt time.Time     `bson:"updated_at"`
}

type diagnosisDoc struct {
	MinQuestions    int     `bson:"min_questions"`
	MinAssessments  int     `bson:"min_assessments"`
	DifficultyBelow float64 `bson:"difficulty_below"`
	HypothesisBelow float64 `bson:"hypothesis_below"`
	HighQuestions   int     `bson:"high_questions"`
	HighAssessments int     `bson:"high_assessments"`
}

// GetTerm busca o ano letivo.
func (r *Repo) GetTerm(ctx context.Context, tenantID string, year int) (*term.Term, error) {
	var doc termDoc
	err := r.terms.FindOne(ctx, bson.M{"tenant_id": tenantID, "year": year}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("ano letivo não configurado")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar ano letivo", err)
	}
	out := &term.Term{
		TenantID: doc.TenantID, Year: doc.Year, MinGrade: doc.MinGrade,
		MinAttendance: doc.MinAttendance, Custom: true, UpdatedAt: doc.UpdatedAt,
	}
	if d := doc.Diagnosis; d != nil {
		out.Diagnosis = diagnosis.Criteria{MinQuestions: d.MinQuestions, MinAssessments: d.MinAssessments,
			DifficultyBelow: d.DifficultyBelow, HypothesisBelow: d.HypothesisBelow,
			HighQuestions: d.HighQuestions, HighAssessments: d.HighAssessments}
	}
	out.Diagnosis = out.Diagnosis.OrDefault()
	for _, p := range doc.Periods {
		out.Periods = append(out.Periods, term.Period{ID: p.ID, Name: p.Name, Start: p.Start, End: p.End})
	}
	return out, nil
}

// UpsertTerm cria ou substitui o ano letivo.
func (r *Repo) UpsertTerm(ctx context.Context, t *term.Term) error {
	doc := termDoc{TenantID: t.TenantID, Year: t.Year, MinGrade: t.MinGrade, MinAttendance: t.MinAttendance, UpdatedAt: t.UpdatedAt}
	if c := t.Diagnosis; !c.IsZero() {
		doc.Diagnosis = &diagnosisDoc{c.MinQuestions, c.MinAssessments, c.DifficultyBelow, c.HypothesisBelow, c.HighQuestions, c.HighAssessments}
	}
	for _, p := range t.Periods {
		doc.Periods = append(doc.Periods, periodDoc{ID: p.ID, Name: p.Name, Start: p.Start, End: p.End})
	}
	_, err := r.terms.ReplaceOne(ctx, bson.M{"tenant_id": t.TenantID, "year": t.Year}, doc, options.Replace().SetUpsert(true))
	if err != nil {
		return lessonplan.Internal("falha ao gravar ano letivo", err)
	}
	return nil
}
