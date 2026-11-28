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
	// RelinkSubmissionsStudent troca oldID por newID nas submissões da turma.
	// Idempotente: sem oldID, não faz nada. Não mexe em updated_at, para a
	// submissão não subir na lista de recentes só por causa do vínculo.
	RelinkSubmissionsStudent(ctx context.Context, tenantID, classID, oldID, newID string) error
}

// FeedbackInput contém dados para sugestão de feedback.
type FeedbackInput struct {
	StudentName string
	Answers     []correction.Answer
}

// ScanGradeItem é uma questão da prova usada na correção por scan.
type ScanGradeItem struct {
	Prompt  string
	Type    string
	Choices []string
	Answer  string
	Points  float64
}

// ScanGradeInput contém a prova escaneada e o gabarito para a IA.
type ScanGradeInput struct {
	StudentName string
	Title       string
	Subject     string
	Grade       string
	Items       []ScanGradeItem
	Filename    string
	ContentType string
	Data        []byte
}

// ScanGradeResult é o resultado da correção por scan. A IA não dá a nota:
// ela lê as respostas e pontua só as questões abertas (OpenPoints, por
// ItemIndex). A nota é calculada por correction.ScoreScan.
type ScanGradeResult struct {
	Answers    []correction.Answer
	OpenPoints map[int]float64
	Feedback   string
}

// CorrectionAI sugere feedback e corrige scans importados.
type CorrectionAI interface {
	SuggestFeedback(context.Context, FeedbackInput) (string, error)
	GradeFromScan(context.Context, ScanGradeInput) (ScanGradeResult, error)
}
