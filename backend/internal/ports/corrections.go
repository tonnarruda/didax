package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/opengrade"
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

// OpenGradeCache é o cache de resultado da correção de discursiva por escola
// (PRD correcao-discursiva-por-questao, camada 2). Guarda a nota e o
// comentário por hash, nunca o texto da resposta.
type OpenGradeCache interface {
	// FindOpenGrades devolve as notas guardadas das chaves pedidas.
	FindOpenGrades(ctx context.Context, tenantID string, keys []string) (map[string]opengrade.Entry, error)
	// SaveOpenGrades grava as notas; a da IA nunca substitui a do professor
	// (opengrade.Prefer).
	SaveOpenGrades(ctx context.Context, entries []opengrade.Entry) error
	// DeleteOpenGradesByAssessment apaga o que a avaliação gravou (RN-P3-17).
	DeleteOpenGradesByAssessment(ctx context.Context, tenantID, assessmentID string) error
}

// OpenBatchAnswer é uma resposta distinta, numerada, enviada à IA na
// correção por questão.
type OpenBatchAnswer struct {
	Number int
	Text   string
}

// OpenBatchInput é uma parte de uma questão: o bloco da questão, que vai no
// prefixo em cache, e as respostas distintas. Não leva nome de aluno.
type OpenBatchInput struct {
	Title    string
	Subject  string
	Grade    string
	Question opengrade.Question
	Answers  []OpenBatchAnswer
}

// OpenBatchGrade é a nota sugerida para uma resposta.
type OpenBatchGrade struct {
	Points  float64
	Comment string
}

// OpenBatchResult são as notas por número de resposta, com o modelo e a
// versão do prompt que as deram (validade no cache, RN-P3-14).
type OpenBatchResult struct {
	Grades        map[int]OpenBatchGrade
	Model         string
	PromptVersion string
}

// OpenBatchRequest é uma parte enviada à fila de lote, com o ID que liga o
// resultado à parte.
type OpenBatchRequest struct {
	CustomID string
	Input    OpenBatchInput
}

// OpenBatchOutcome é o resultado de uma parte da fila: notas ou erro.
type OpenBatchOutcome struct {
	Result OpenBatchResult
	Err    error
}

// OpenBatchAI corrige uma questão para a turma inteira: na hora
// (GradeOpenBatch) ou pela fila de lote da Anthropic, pela metade do preço
// (SubmitOpenBatches, fase 2).
type OpenBatchAI interface {
	GradeOpenBatch(ctx context.Context, in OpenBatchInput) (OpenBatchResult, error)
	// OpenBatchVersion é o modelo e a versão do prompt em vigor: a nota da
	// IA no cache só vale com os dois iguais.
	OpenBatchVersion() (model, promptVersion string)
	SubmitOpenBatches(ctx context.Context, reqs []OpenBatchRequest) (batchID string, err error)
	// OpenBatchEnded diz se a fila terminou (com sucesso ou não).
	OpenBatchEnded(ctx context.Context, batchID string) (bool, error)
	// OpenBatchResults lê o resultado de cada parte, por CustomID. inputs
	// são os pedidos originais: a validação confere os números enviados.
	OpenBatchResults(ctx context.Context, batchID string, inputs map[string]OpenBatchInput) (map[string]OpenBatchOutcome, error)
}

// OpenGradeJobRepository guarda as correções em segundo plano.
type OpenGradeJobRepository interface {
	InsertOpenGradeJob(ctx context.Context, job *opengrade.Job) error
	UpdateOpenGradeJob(ctx context.Context, job *opengrade.Job) error
	FindOpenGradeJob(ctx context.Context, tenantID, id string) (*opengrade.Job, error)
	// LatestOpenGradeJob é o job mais novo da avaliação na turma (nil se não há).
	LatestOpenGradeJob(ctx context.Context, tenantID, assessmentID, classID string) (*opengrade.Job, error)
	// RunningOpenGradeJobs lista, de todas as escolas, os jobs na fila.
	RunningOpenGradeJobs(ctx context.Context, limit int) ([]*opengrade.Job, error)
}
