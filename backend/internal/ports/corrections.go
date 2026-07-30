package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
)

// CorrectionFilter contém os filtros de correções.
type CorrectionFilter struct {
	AssessmentID, ClassID, StudentID string
	Status                           correction.Status
}

// CorrectionRepository persiste submissões.
type CorrectionRepository interface {
	InsertSubmission(context.Context, *correction.Submission) error
	UpdateSubmission(context.Context, *correction.Submission) error
	FindSubmissionByID(ctx context.Context, tenantID, id string) (*correction.Submission, error)
	ListSubmissions(ctx context.Context, tenantID, ownerID string, filter CorrectionFilter) ([]*correction.Submission, error)
}

// FeedbackInput contém dados para sugestão de feedback.
type FeedbackInput struct {
	StudentName string
	Answers     []correction.Answer
}

// CorrectionAI sugere feedback para uma submissão.
type CorrectionAI interface {
	SuggestFeedback(context.Context, FeedbackInput) (string, error)
}
