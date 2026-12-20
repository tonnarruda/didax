package mongo

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	collAssessments = "assessments"
	collAttempts    = "assessment_attempts"
	collSheets      = "assessment_sheets"
)

func (s *Store) assessmentsReady() {
	if s.assessments == nil {
		s.assessments = s.db.Collection(collAssessments)
	}
	if s.attempts == nil {
		s.attempts = s.db.Collection(collAttempts)
	}
	if s.sheets == nil {
		s.sheets = s.db.Collection(collSheets)
	}
}

// EnsureAssessmentIndexes cria os índices da Fase 6.
func (s *Store) EnsureAssessmentIndexes(ctx context.Context) error {
	s.assessmentsReady()
	_, err := s.assessments.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tenantid", Value: 1}, {Key: "ownerid", Value: 1}},
		Options: options.Index().SetName("assessments_tenant_owner"),
	})
	if err != nil {
		return err
	}
	_, err = s.attempts.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tenantid", Value: 1}, {Key: "assessmentid", Value: 1}, {Key: "studentid", Value: 1}},
		Options: options.Index().SetName("attempts_tenant_assessment_student").SetUnique(true),
	})
	if err != nil {
		return err
	}
	_, err = s.sheets.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "assessmentid", Value: 1}},
		Options: options.Index().SetName("sheets_assessment"),
	})
	return err
}

// DropAssessments apaga as coleções da Fase 6.
func (s *Store) DropAssessments(ctx context.Context) error {
	s.assessmentsReady()
	for _, coll := range []*mongo.Collection{s.assessments, s.attempts, s.sheets} {
		if err := coll.Drop(ctx); err != nil {
			return err
		}
	}
	return nil
}

// InsertAssessment grava a avaliação.
func (s *Store) InsertAssessment(ctx context.Context, value assessment.Assessment) error {
	s.assessmentsReady()
	_, err := s.assessments.InsertOne(ctx, value)
	return err
}

// UpdateAssessment substitui a avaliação.
func (s *Store) UpdateAssessment(ctx context.Context, value assessment.Assessment) error {
	s.assessmentsReady()
	res, err := s.assessments.ReplaceOne(ctx, bson.M{"id": value.ID, "tenantid": value.TenantID}, value)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// FindAssessment busca a avaliação na escola.
func (s *Store) FindAssessment(ctx context.Context, tenantID, id string) (assessment.Assessment, error) {
	s.assessmentsReady()
	var value assessment.Assessment
	err := s.assessments.FindOne(ctx, bson.M{"id": id, "tenantid": tenantID}).Decode(&value)
	return value, mapNotFound(err)
}

// ListAssessments lista as avaliações da escola.
func (s *Store) ListAssessments(ctx context.Context, tenantID string) ([]assessment.Assessment, error) {
	s.assessmentsReady()
	return findAll[assessment.Assessment](ctx, s.assessments, bson.M{"tenantid": tenantID})
}

// DeleteAssessment apaga a avaliação.
func (s *Store) DeleteAssessment(ctx context.Context, tenantID, id string) error {
	s.assessmentsReady()
	res, err := s.assessments.DeleteOne(ctx, bson.M{"id": id, "tenantid": tenantID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// UpsertAttempt grava a tentativa do aluno.
func (s *Store) UpsertAttempt(ctx context.Context, value assessment.Attempt) error {
	s.assessmentsReady()
	_, err := s.attempts.ReplaceOne(ctx, bson.M{
		"tenantid": value.TenantID, "assessmentid": value.AssessmentID, "studentid": value.StudentID,
	}, value, options.Replace().SetUpsert(true))
	return err
}

// FindAttempt busca a tentativa do aluno.
func (s *Store) FindAttempt(ctx context.Context, tenantID, assessmentID, studentID string) (assessment.Attempt, error) {
	s.assessmentsReady()
	var value assessment.Attempt
	err := s.attempts.FindOne(ctx, bson.M{"tenantid": tenantID, "assessmentid": assessmentID, "studentid": studentID}).Decode(&value)
	return value, mapNotFound(err)
}

// ListAttempts lista as tentativas da avaliação.
func (s *Store) ListAttempts(ctx context.Context, tenantID, assessmentID string) ([]assessment.Attempt, error) {
	s.assessmentsReady()
	return findAll[assessment.Attempt](ctx, s.attempts, bson.M{"tenantid": tenantID, "assessmentid": assessmentID})
}

// InsertSheet grava a folha impressa.
func (s *Store) InsertSheet(ctx context.Context, value assessment.Sheet) error {
	s.assessmentsReady()
	_, err := s.sheets.InsertOne(ctx, value)
	return err
}

// ListSheets lista as folhas da avaliação.
func (s *Store) ListSheets(ctx context.Context, tenantID, assessmentID string) ([]assessment.Sheet, error) {
	s.assessmentsReady()
	_ = tenantID
	return findAll[assessment.Sheet](ctx, s.sheets, bson.M{"assessmentid": assessmentID})
}
