package reports

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

type reportRepo struct {
	submissions []*correction.Submission
	assessments []*assessment.Assessment
}

func (r *reportRepo) ListSubmissions(context.Context, string, string, ports.CorrectionFilter) ([]*correction.Submission, error) {
	return r.submissions, nil
}
func (*reportRepo) InsertSubmission(context.Context, *correction.Submission) error { return nil }
func (*reportRepo) UpdateSubmission(context.Context, *correction.Submission) error { return nil }
func (*reportRepo) FindSubmissionByID(context.Context, string, string) (*correction.Submission, error) {
	return nil, nil
}
func (r *reportRepo) ListAssessments(context.Context, string, string, ports.AssessmentFilter) ([]*assessment.Assessment, error) {
	return r.assessments, nil
}
func (*reportRepo) InsertAssessment(context.Context, *assessment.Assessment) error { return nil }
func (*reportRepo) UpdateAssessment(context.Context, *assessment.Assessment) error { return nil }
func (*reportRepo) FindAssessmentByID(context.Context, string, string) (*assessment.Assessment, error) {
	return nil, nil
}
func (*reportRepo) FindAssessmentByIdempotencyKey(context.Context, string, string, string) (*assessment.Assessment, error) {
	return nil, nil
}
func (*reportRepo) DeleteAssessment(context.Context, string, string) error { return nil }
func (*reportRepo) InsertClass(context.Context, *classroom.Class) error    { return nil }
func (*reportRepo) UpdateClass(context.Context, *classroom.Class) error    { return nil }
func (*reportRepo) FindClassByID(context.Context, string, string) (*classroom.Class, error) {
	return nil, nil
}
func (*reportRepo) ListClasses(context.Context, string, string) ([]*classroom.Class, error) {
	return nil, nil
}
func (*reportRepo) DeleteClass(context.Context, string, string) error { return nil }

func TestSummaryAggregatesGradedSubmissions(t *testing.T) {
	low, high := 5.0, 9.0
	repo := &reportRepo{
		submissions: []*correction.Submission{
			{AssessmentID: "a1", StudentID: "s1", StudentName: "Ana", Score: &low, Status: correction.StatusGraded, UpdatedAt: time.Now()},
			{AssessmentID: "a2", StudentID: "s2", StudentName: "Beto", Score: &high, Status: correction.StatusGraded, UpdatedAt: time.Now().Add(time.Minute)},
		},
		assessments: []*assessment.Assessment{{ID: "a1", Title: "Frações"}, {ID: "a2", Title: "Geometria"}},
	}
	got, err := New(repo, repo, repo).Summary(context.Background(), lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}, "")
	if err != nil {
		t.Fatalf("Summary() erro = %v", err)
	}
	if got.AvgScore != 7 || len(got.AtRiskStudents) != 1 || got.HardTopics[0] != "Frações" {
		t.Fatalf("Summary() = %#v", got)
	}
}
