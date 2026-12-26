package ports

import (
	"context"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

// RubricFilter filtra a lista de rubricas ativas.
type RubricFilter struct {
	Stage literacy.Stage
	Grade literacy.Grade
	Genre literacy.Genre
}

// LiteracyRubricRepository guarda as rubricas versionadas (SPEC-023 Entrega
// B). Rubrica com TenantID vazio é DIDAX e aparece para todas as escolas.
type LiteracyRubricRepository interface {
	InsertRubric(context.Context, *literacy.Rubric) error
	// RetireRubric aposenta uma versão (status retired); ela continua legível.
	RetireRubric(ctx context.Context, tenantID, id string) error
	// FindRubric acha uma versão pelo id, da escola ou DIDAX.
	FindRubric(ctx context.Context, tenantID, id string) (*literacy.Rubric, error)
	// FindRubricVersion acha a versão exata de uma rubrica, da escola ou DIDAX.
	FindRubricVersion(ctx context.Context, tenantID, rubricID string, version int) (*literacy.Rubric, error)
	// ListActiveRubrics lista a versão ativa de cada rubrica: as DIDAX e as da escola.
	ListActiveRubrics(ctx context.Context, tenantID string, f RubricFilter) ([]*literacy.Rubric, error)
	// SeedRubrics grava as rubricas DIDAX que ainda não existem (pelo id).
	SeedRubrics(context.Context, []*literacy.Rubric) error
}

// PromptFilter filtra a biblioteca de propostas (PP-20).
type PromptFilter struct {
	// AuthorID restringe às do autor; com IncludeShared, soma as
	// compartilhadas por outros professores da escola.
	AuthorID      string
	IncludeShared bool
	Grade         literacy.Grade
	Genre         literacy.Genre
	Origin        literacy.PromptOrigin
	Status        literacy.PromptStatus
	SkillCode     string
	// Query procura no título e no tema, sem acento nem caixa.
	Query string
}

// LiteracyPromptRepository guarda as propostas de produção textual.
type LiteracyPromptRepository interface {
	InsertPrompt(context.Context, *literacy.WritingPrompt) error
	// UpdatePrompt grava se a versão no banco for prevVersion (otimista).
	UpdatePrompt(ctx context.Context, p *literacy.WritingPrompt, prevVersion int) error
	FindPrompt(ctx context.Context, tenantID, id string) (*literacy.WritingPrompt, error)
	ListPrompts(ctx context.Context, tenantID string, f PromptFilter) ([]*literacy.WritingPrompt, error)
}

// ---------------------------------------------------------------- IA ----
// Interfaces independentes de fornecedor (PRD §13.3). A implementação de
// produção é adapters/ai (Claude); adapters/ai.Fake serve aos testes.

// PromptGenerationInput é o pedido de proposta gerada por IA (PP-10).
type PromptGenerationInput struct {
	Grade      string // rótulo da série ("5º ano")
	Stage      string
	Genre      string // rótulo do gênero
	Goal       string
	Theme      string
	SkillCodes []string
	// AllowedSkills é a lista oficial de Língua Portuguesa da série (ou só as
	// do professor, se ele escolheu). As sugestões da IA saem só dela: de
	// memória, sugeria leitura de romances e publicidade para uma carta (QA
	// IA-PROFESSOR A-38).
	AllowedSkills []SkillOption
}

// GeneratedPrompt é o rascunho devolvido pela IA. Gênero e série não voltam:
// valem os pedidos.
type GeneratedPrompt struct {
	Title           string
	Theme           string
	Description     string
	Goal            string
	Instructions    string
	MinWords        int
	MaxWords        int
	SkillCodes      []string
	MotivatingTexts []literacy.MotivatingText
	// Argumentative: o texto pedido argumenta (carta de solicitação, de
	// reclamação, de leitor) em vez de narrar ou relatar. Escolhe a rubrica
	// quando mais de uma serve ao gênero (QA IA-PROFESSOR A-39).
	Argumentative bool
}

// TopicGenerationInput é o pedido de tema ENEM gerado por IA.
type TopicGenerationInput struct {
	Grades     []string // rótulos das séries ("9º ano", "3º ano EM")
	Idea       string
	Area       string
	Difficulty string // facil, media, dificil ou vazio
}

// GeneratedTopic é o rascunho de tema devolvido pela IA. Não é salvo: o
// professor revisa no formulário do tema da escola. Séries não voltam: valem
// as pedidas.
type GeneratedTopic struct {
	Theme           string
	Context         string
	Area            string
	Difficulty      string
	MotivatingTexts []literacy.MotivatingText
}

// TextGenerationProvider gera propostas e temas ENEM.
type TextGenerationProvider interface {
	GenerateWritingPrompt(ctx context.Context, in PromptGenerationInput) (GeneratedPrompt, error)
	GenerateEnemTopic(ctx context.Context, in TopicGenerationInput) (GeneratedTopic, error)
}

// HandwritingPage é uma página de redação manuscrita, já em imagem.
type HandwritingPage struct {
	Data      []byte
	MediaType string // image/jpeg ou image/png
}

// TranscriptionHints ajudam a leitura sem corrigir o aluno.
type TranscriptionHints struct {
	Grade string
	Genre string
	Title string
}

// TranscriptionLine é uma linha lida, com a confiança declarada pelo modelo.
type TranscriptionLine struct {
	Page       int
	Text       string
	Confidence float64
}

// Transcription é a leitura literal do manuscrito (MS-10). Trecho ilegível
// vem como "[ilegível]" no texto.
type Transcription struct {
	Lines      []TranscriptionLine
	Model      string
	PromptName string
}

// OCRProvider transcreve manuscritos.
type OCRProvider interface {
	TranscribeHandwriting(ctx context.Context, pages []HandwritingPage, hints TranscriptionHints) (Transcription, error)
}

// EvaluationLevel é um nível de critério como a IA o lê.
type EvaluationLevel struct {
	Code       string
	Label      string
	Descriptor string
}

// EvaluationCriterion é um critério da rubrica para a IA.
type EvaluationCriterion struct {
	Key         string
	Name        string
	Description string
	Levels      []EvaluationLevel
}

// EvaluationInput é o pedido de correção (AV-01).
type EvaluationInput struct {
	Text            string
	Grade           string // rótulo
	Stage           string
	Genre           string // rótulo
	Title           string
	Theme           string
	Instructions    string
	MotivatingTexts []literacy.MotivatingText
	Criteria        []EvaluationCriterion
	// ENEM pede o prompt da matriz de redação do ENEM (Fase 2).
	ENEM bool
}

// EvidenceQuote é um trecho literal do texto com o comentário.
type EvidenceQuote struct {
	Quote   string
	Comment string
}

// CriterionEvaluation é a resposta da IA para um critério (AV-02). Sem nota:
// o backend calcula (PRD §16.4).
type CriterionEvaluation struct {
	CriterionKey            string
	LevelCode               string
	Evidence                []EvidenceQuote
	Justification           string
	Feedback                string
	Confidence              float64
	InsufficientInformation bool
}

// EvaluationOutput é a correção sugerida pela IA.
type EvaluationOutput struct {
	Criteria        []CriterionEvaluation
	Strengths       []string
	Difficulties    []string
	NextSteps       []string
	RewriteGuidance string
	OffTopic        bool
	OffGenre        bool
	Model           string
	PromptName      string
	PromptHash      string
}

// TextEvaluationProvider corrige produções pela rubrica.
type TextEvaluationProvider interface {
	EvaluateWriting(ctx context.Context, in EvaluationInput) (EvaluationOutput, error)
}

// LiteracyAI junta as três capacidades de IA do Letramento.
type LiteracyAI interface {
	TextGenerationProvider
	OCRProvider
	TextEvaluationProvider
	ReadingDiagnosisProvider
}

// ReadingDiagnosisInput é a leitura medida, sem nada que identifique o aluno.
type ReadingDiagnosisInput struct {
	Grade         string
	TextTitle     string
	TextGrade     string
	Text          string
	TextWords     int
	Profile       literacy.ReaderProfile // só no teste do 2º ano
	Metrics       literacy.ReadingMetrics
	Mark          *literacy.ReadingMark  // nil: série sem referência
	Deviations    []literacy.AlignedWord // só o que diferiu do texto
	Comprehension *float64
}

// ReadingDiagnosisOutput é a análise, ainda sem a conferência do domínio.
type ReadingDiagnosisOutput struct {
	literacy.DiagnosisText
	Model      string
	PromptName string
	PromptHash string
}

// ReadingDiagnosisProvider classifica e explica uma leitura medida.
type ReadingDiagnosisProvider interface {
	DiagnoseReading(ctx context.Context, in ReadingDiagnosisInput) (ReadingDiagnosisOutput, error)
}

// ActivityFilter filtra atividades.
type ActivityFilter struct {
	AuthorID string
	// AnyClassIDs: atividades publicadas para alguma destas turmas.
	AnyClassIDs []string
	Status      literacy.ActivityStatus
	PromptID    string
}

// LiteracyActivityRepository guarda as atividades de produção textual.
type LiteracyActivityRepository interface {
	InsertActivity(context.Context, *literacy.Activity) error
	UpdateActivity(context.Context, *literacy.Activity) error
	FindActivity(ctx context.Context, tenantID, id string) (*literacy.Activity, error)
	ListActivities(ctx context.Context, tenantID string, f ActivityFilter) ([]*literacy.Activity, error)
}

// SubmissionFilter filtra produções.
type SubmissionFilter struct {
	ActivityID string
	StudentID  string
	Statuses   []literacy.SubmissionStatus
}

// LiteracySubmissionRepository guarda produções e versões.
type LiteracySubmissionRepository interface {
	InsertWritingSubmission(context.Context, *literacy.Submission) error
	UpdateWritingSubmission(context.Context, *literacy.Submission) error
	FindWritingSubmission(ctx context.Context, tenantID, id string) (*literacy.Submission, error)
	// ListIdleDrafts: rascunhos digitados sem sinal do aluno desde antes de `before` (D-17).
	ListIdleDrafts(ctx context.Context, before time.Time) ([]*literacy.Submission, error)
	// FindStudentWritingSubmission acha a produção do aluno na atividade.
	FindStudentWritingSubmission(ctx context.Context, tenantID, activityID, studentID string) (*literacy.Submission, error)
	ListWritingSubmissions(ctx context.Context, tenantID string, f SubmissionFilter) ([]*literacy.Submission, error)

	InsertWritingVersion(context.Context, *literacy.Version) error
	FindWritingVersion(ctx context.Context, tenantID, id string) (*literacy.Version, error)
	ListWritingVersions(ctx context.Context, tenantID, submissionID string) ([]*literacy.Version, error)
}

// LiteracyJobRepository é a fila de processamento (Entrega G).
type LiteracyJobRepository interface {
	// EnqueueLiteracyJob grava a tarefa; se a chave de idempotência já existe,
	// devolve a existente e created=false.
	EnqueueLiteracyJob(ctx context.Context, j *literacy.Job) (existing *literacy.Job, created bool, err error)
	// ClaimLiteracyJob pega a próxima tarefa vencida (queued ou
	// waiting_pack com NotBefore no passado, ou processing com lease
	// vencido), de qualquer escola, e a marca processing com lease. nil se não há.
	ClaimLiteracyJob(ctx context.Context, now time.Time, lease time.Duration) (*literacy.Job, error)
	UpdateLiteracyJob(ctx context.Context, j *literacy.Job) error
	// LatestLiteracyJob é a tarefa mais recente da produção.
	LatestLiteracyJob(ctx context.Context, tenantID, submissionID string) (*literacy.Job, error)
}

// ResultFilter filtra correções.
type ResultFilter struct {
	ActivityIDs  []string
	SubmissionID string
	StudentID    string
	Status       literacy.ReviewStatus
}

// LiteracyResultRepository guarda as correções (assessment_results).
type LiteracyResultRepository interface {
	InsertLiteracyResult(context.Context, *literacy.AssessmentResult) error
	UpdateLiteracyResult(context.Context, *literacy.AssessmentResult) error
	FindLiteracyResult(ctx context.Context, tenantID, id string) (*literacy.AssessmentResult, error)
	// FindLiteracyResultByVersion acha a correção de uma versão (uma por versão).
	FindLiteracyResultByVersion(ctx context.Context, tenantID, versionID string) (*literacy.AssessmentResult, error)
	ListLiteracyResults(ctx context.Context, tenantID string, f ResultFilter) ([]*literacy.AssessmentResult, error)
}

// TopicFilter filtra o banco de temas ENEM.
type TopicFilter struct {
	Grade literacy.Grade
	Area  string
	Query string
}

// LiteracyTopicRepository guarda o banco de temas ENEM (Fase 2). Tema com
// TenantID vazio é DIDAX e aparece para todas as escolas.
type LiteracyTopicRepository interface {
	InsertTopic(context.Context, *literacy.Topic) error
	FindTopic(ctx context.Context, tenantID, id string) (*literacy.Topic, error)
	ListTopics(ctx context.Context, tenantID string, f TopicFilter) ([]*literacy.Topic, error)
	SeedTopics(context.Context, []*literacy.Topic) error
}

// ReadingTextFilter filtra a biblioteca de leitura.
type ReadingTextFilter struct {
	Grade    literacy.Grade
	Query    string
	Archived bool // só os arquivados; falso: só os ativos
}

// ReadingAttemptFilter filtra tentativas de leitura.
type ReadingAttemptFilter struct {
	ActivityID string
	StudentID  string
	Status     literacy.ReadingAttemptStatus
	// ActivityIDs e IDs, quando não nulos, limitam a lista (vazio: nada).
	ActivityIDs, IDs []string
}

// LiteracyReadingRepository guarda a Fluência Leitora (Fase 3).
type LiteracyReadingRepository interface {
	InsertReadingText(context.Context, *literacy.ReadingText) error
	FindReadingText(ctx context.Context, tenantID, id string) (*literacy.ReadingText, error)
	ListReadingTexts(ctx context.Context, tenantID string, f ReadingTextFilter) ([]*literacy.ReadingText, error)
	SeedReadingTexts(context.Context, []*literacy.ReadingText) error
	// UpdateReadingText grava um texto da própria escola; o do DIDAX não muda.
	UpdateReadingText(context.Context, *literacy.ReadingText) error
	// UsedReadingTexts diz quais textos já têm avaliação nesta escola.
	UsedReadingTexts(ctx context.Context, tenantID string) (map[string]bool, error)

	InsertReadingActivity(context.Context, *literacy.ReadingActivity) error
	UpdateReadingActivity(context.Context, *literacy.ReadingActivity) error
	FindReadingActivity(ctx context.Context, tenantID, id string) (*literacy.ReadingActivity, error)
	ListReadingActivities(ctx context.Context, tenantID string, f ActivityFilter) ([]*literacy.ReadingActivity, error)

	InsertReadingAttempt(context.Context, *literacy.ReadingAttempt) error
	UpdateReadingAttempt(context.Context, *literacy.ReadingAttempt) error
	FindReadingAttempt(ctx context.Context, tenantID, id string) (*literacy.ReadingAttempt, error)
	FindStudentReadingAttempt(ctx context.Context, tenantID, activityID, studentID string) (*literacy.ReadingAttempt, error)
	ListReadingAttempts(ctx context.Context, tenantID string, f ReadingAttemptFilter) ([]*literacy.ReadingAttempt, error)
	// ListPublishedReadings são todas as leituras aprovadas da escola, sem
	// limite e só com o que o sorteio usa.
	ListPublishedReadings(ctx context.Context, tenantID string) ([]literacy.PublishedReading, error)

	// ListReadingResults são as leituras aprovadas das turmas, enviadas de from
	// (inclusive) a to (exclusive): sem limite, e sem as palavras, as versões e
	// os ajustes.
	ListReadingResults(ctx context.Context, tenantID string, classIDs []string, from, to time.Time) ([]*literacy.ReadingAttempt, error)
	// FindReadingActivities acha várias avaliações pelo id.
	FindReadingActivities(ctx context.Context, tenantID string, ids []string) ([]*literacy.ReadingActivity, error)

	// InsertReadingDraw grava um sorteio; número repetido é conflito.
	InsertReadingDraw(context.Context, *literacy.ReadingDraw) error
	// ListReadingDraws lista os sorteios da escola, do mais antigo ao mais novo.
	ListReadingDraws(ctx context.Context, tenantID string) ([]*literacy.ReadingDraw, error)
}

// SpeechRecognition é o resultado do reconhecimento: palavras com tempo (s).
type SpeechRecognition struct {
	Words    []literacy.RecognizedWord
	Duration float64
	Model    string
	// Transcript é o texto original do reconhecedor, para auditoria.
	Transcript string
}

// SpeechRecognitionProvider transcreve a leitura com o tempo de cada palavra
// (PRD §13.3, D-03, D-12).
type SpeechRecognitionProvider interface {
	RecognizeSpeech(ctx context.Context, audio []byte, contentType, language string) (SpeechRecognition, error)
}

// LiteracyInterventionFilter filtra intervenções do Letramento.
type LiteracyInterventionFilter struct {
	StudentID  string
	ClassID    string
	ActivityID string // intervenções que têm a atividade vinculada
}

// LiteracyInterventionRepository guarda as intervenções pedagógicas (Fase 4).
type LiteracyInterventionRepository interface {
	InsertLiteracyIntervention(context.Context, *literacy.Intervention) error
	UpdateLiteracyIntervention(context.Context, *literacy.Intervention) error
	FindLiteracyIntervention(ctx context.Context, tenantID, id string) (*literacy.Intervention, error)
	ListLiteracyInterventions(ctx context.Context, tenantID string, f LiteracyInterventionFilter) ([]*literacy.Intervention, error)
}
