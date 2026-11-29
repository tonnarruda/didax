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
// ItemIndex). A nota é calculada por correction.ScoreItems.
type ScanGradeResult struct {
	Answers    []correction.Answer
	OpenPoints map[int]float64
	Feedback   string
}

// OpenGradeItem é uma questão discursiva respondida, enviada à IA no
// "Corrigir pelo gabarito". ItemIndex é a posição da questão na prova.
type OpenGradeItem struct {
	ItemIndex     int
	Prompt        string
	Answer        string // gabarito / resposta esperada
	Points        float64
	StudentAnswer string
}

// OpenGradeInput contém as discursivas respondidas de uma submissão. Não leva
// o nome do aluno.
type OpenGradeInput struct {
	Title   string
	Subject string
	Grade   string
	Items   []OpenGradeItem
}

// OpenGradeResult é a pontuação sugerida pela IA. Como no scan, a IA não dá a
// nota: dá os pontos de cada discursiva (OpenPoints, por ItemIndex) e um
// comentário por questão abaixo do máximo (Comments). O serviço calcula a nota
// e monta o "Questão N" (a IA numerava errado em texto livre).
type OpenGradeResult struct {
	OpenPoints map[int]float64
	Comments   map[int]string
}

// CorrectionAI sugere feedback, corrige scans importados e pontua as
// discursivas de submissões online.
type CorrectionAI interface {
	SuggestFeedback(context.Context, FeedbackInput) (string, error)
	GradeFromScan(context.Context, ScanGradeInput) (ScanGradeResult, error)
	GradeOpenAnswers(context.Context, OpenGradeInput) (OpenGradeResult, error)
}
