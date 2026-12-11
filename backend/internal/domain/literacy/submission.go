package literacy

import (
	"strings"
	"time"
	"unicode"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Produção do aluno e versões (SPEC-023 Entregas E, F e J, PRD §14.1-14.2).
// Uma produção por aluno e atividade. O rascunho é sobrescrito pelo
// salvamento automático; versão só nasce no envio e nunca muda (RN-005).

// InputType é a forma da produção.
type InputType string

const (
	InputDigital     InputType = "digital"
	InputHandwritten InputType = "handwritten"
)

// SubmissionStatus é o estado da produção (PRD §14.1).
type SubmissionStatus string

const (
	SubmissionDraft              SubmissionStatus = "draft"
	SubmissionSubmitted          SubmissionStatus = "submitted"
	SubmissionProcessing         SubmissionStatus = "processing"
	SubmissionAwaitingValidation SubmissionStatus = "awaiting_validation"
	SubmissionEvaluating         SubmissionStatus = "evaluating"
	SubmissionCompleted          SubmissionStatus = "completed"
	SubmissionFailed             SubmissionStatus = "failed"
)

// VersionSource diz de onde veio o texto da versão.
type VersionSource string

const (
	SourceDigital             VersionSource = "digital"
	SourceTranscription       VersionSource = "transcription"
	SourceTranscriptionEdited VersionSource = "transcription_edited"
	SourceRewrite             VersionSource = "rewrite"
	// SourcePhoto: versão sem texto, de redação por foto corrigida pelo professor
	// olhando a foto, sem a leitura da IA (D-19).
	SourcePhoto VersionSource = "photo"
)

// Limites do texto.
const (
	MinSubmitWords = 20
	MaxContentLen  = 20000
)

// Submission é a produção de um aluno numa atividade.
type Submission struct {
	ID          string
	TenantID    string
	ActivityID  string
	StudentID   string
	StudentName string
	ClassID     string
	InputType   InputType
	Status      SubmissionStatus
	// DraftContent é o rascunho; DraftVersion controla o salvamento
	// concorrente (duas abas).
	DraftContent string
	DraftVersion int
	// Rewriting marca que o rascunho é uma reescrita (RE-01).
	Rewriting bool
	// Manuscrito (Entrega F).
	FileKeys                []string
	FileTypes               []string
	UploadedBy              string
	Transcription           string
	TranscriptionConfidence float64
	TranscriptionModel      string
	// NeedsReview marca validação de transcrição com edição grande (MS-21).
	NeedsReview bool
	// Versões.
	CurrentVersionID string
	VersionCount     int
	RewriteCount     int
	Late             bool
	FailureReason    string
	// StartedAt marca quando o aluno abriu o simulado (EN-05).
	StartedAt *time.Time
	// LeftPage marca a redação digitada entregue porque o aluno saiu da página
	// (ou ficou 10 min sem atividade); NoText, a que saiu vazia (D-17).
	LeftPage bool
	NoText   bool
	// LastSeenAt é o último sinal de que o aluno está com a página aberta.
	LastSeenAt  *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
	SubmittedAt *time.Time
}

// Version é uma versão imutável do texto (PRD §14.2).
type Version struct {
	ID           string
	TenantID     string
	SubmissionID string
	Number       int
	Content      string
	WordCount    int
	Source       VersionSource
	CreatedAt    time.Time
}

// WordCount conta palavras (sequências com letra ou número).
func WordCount(s string) int {
	n, in := 0, false
	for _, r := range s {
		w := unicode.IsLetter(r) || unicode.IsNumber(r) || r == '-' || r == '\''
		if w && !in {
			n++
		}
		in = w
	}
	return n
}

// NewSubmission abre a produção do aluno, em rascunho digital.
func NewSubmission(id, tenantID, activityID, studentID, studentName, classID string, now time.Time) *Submission {
	return &Submission{ID: id, TenantID: tenantID, ActivityID: activityID, StudentID: studentID, StudentName: studentName,
		ClassID: classID, InputType: InputDigital, Status: SubmissionDraft, CreatedAt: now, UpdatedAt: now}
}

// Editable diz se o aluno pode mexer no rascunho.
func (s *Submission) Editable() bool { return s.Status == SubmissionDraft }

// SaveDraft grava o rascunho com controle de versão (ED-03, ED-05).
func (s *Submission) SaveDraft(content string, expectedVersion int, now time.Time) error {
	if !s.Editable() {
		return lessonplan.Conflict("a produção já foi enviada")
	}
	if expectedVersion != s.DraftVersion {
		return lessonplan.VersionConflict(expectedVersion, s.DraftVersion)
	}
	if len(content) > MaxContentLen {
		return lessonplan.Invalid("texto longo demais", lessonplan.FieldError{Field: "content", Reason: "too_long"})
	}
	s.DraftContent = content
	s.DraftVersion++
	s.UpdatedAt = now
	return nil
}

// Submit envia o rascunho digital (ou a reescrita) e cria a versão (ED-06).
// O texto fica bloqueado até a correção e uma eventual reescrita (ED-07).
func (s *Submission) Submit(versionID string, late bool, now time.Time) (*Version, error) {
	if !s.Editable() {
		return nil, lessonplan.Conflict("a produção já foi enviada")
	}
	text := strings.TrimSpace(s.DraftContent)
	if WordCount(text) < MinSubmitWords {
		return nil, lessonplan.Invalid("escreva pelo menos 20 palavras antes de enviar", lessonplan.FieldError{Field: "content", Reason: "too_short"})
	}
	source := SourceDigital
	if s.Rewriting {
		source = SourceRewrite
		s.RewriteCount++
	} else {
		s.Late = late
		s.SubmittedAt = &now
	}
	v := s.newVersion(versionID, text, source, now)
	s.Rewriting = false
	s.Status = SubmissionSubmitted
	return v, nil
}

func (s *Submission) newVersion(id, text string, source VersionSource, now time.Time) *Version {
	s.VersionCount++
	s.CurrentVersionID = id
	s.UpdatedAt = now
	return &Version{ID: id, TenantID: s.TenantID, SubmissionID: s.ID, Number: s.VersionCount, Content: text,
		WordCount: WordCount(text), Source: source, CreatedAt: now}
}

// SubmitOnLeave entrega a redação digitada do jeito que está porque o aluno
// saiu da página (D-17): sem o mínimo de palavras. Vazia, fica "sem texto" e
// não cria versão (não vai para a IA).
func (s *Submission) SubmitOnLeave(versionID string, late bool, now time.Time) (*Version, error) {
	if !s.Editable() {
		return nil, lessonplan.Conflict("a produção já foi enviada")
	}
	if s.InputType == InputHandwritten && len(s.FileKeys) > 0 && !s.Rewriting {
		return nil, lessonplan.Conflict("a entrega é pelas fotos: envie as fotos")
	}
	s.LeftPage = true
	text := strings.TrimSpace(s.DraftContent)
	if text == "" {
		s.NoText = true
		if !s.Rewriting {
			s.Late, s.SubmittedAt = late, &now
		}
		s.Rewriting = false
		s.Status, s.UpdatedAt = SubmissionSubmitted, now
		return nil, nil
	}
	source := SourceDigital
	if s.Rewriting {
		source = SourceRewrite
		s.RewriteCount++
	} else {
		s.Late, s.SubmittedAt = late, &now
	}
	v := s.newVersion(versionID, text, source, now)
	s.Rewriting = false
	s.Status = SubmissionSubmitted
	return v, nil
}

// ManualVersion é a versão sobre a qual o professor corrige sem IA (D-19): a
// atual, se já existe; se não (foto não lida, ou entregue sem texto), cria uma
// versão vazia, e quem corrige olha a foto. Devolve nil quando já havia versão.
func (s *Submission) ManualVersion(versionID string, now time.Time) *Version {
	if s.CurrentVersionID != "" {
		return nil
	}
	source := SourceDigital
	if s.InputType == InputHandwritten {
		source = SourcePhoto
	}
	return s.newVersion(versionID, "", source, now)
}

// Touch registra que o aluno está com a página aberta (D-17).
func (s *Submission) Touch(now time.Time) {
	if s.Editable() {
		s.LastSeenAt = &now
	}
}

// IdleSince é desde quando o rascunho não tem sinal do aluno.
func (s *Submission) IdleSince() time.Time {
	if s.LastSeenAt != nil && s.LastSeenAt.After(s.UpdatedAt) {
		return *s.LastSeenAt
	}
	return s.UpdatedAt
}

// Typed diz se o rascunho tem algo digitado (ou é uma reescrita): só esse é
// entregue por inatividade. Quem só abriu a página não entrega nada.
func (s *Submission) Typed() bool {
	return s.Editable() && (s.Rewriting || (s.InputType != InputHandwritten && s.DraftVersion > 0))
}

// AwaitingTeacherAI diz se a produção entregue espera o professor pedir a
// correção por IA (D-18).
func (s *Submission) AwaitingTeacherAI() bool {
	return s.Status == SubmissionSubmitted && !s.NoText
}

// StartRewrite reabre o rascunho a partir da última versão (RE-01). Quem
// chama confere que o resultado foi publicado.
func (s *Submission) StartRewrite(lastContent string, maxRewrites int, now time.Time) error {
	if s.Status != SubmissionCompleted {
		return lessonplan.Conflict("a reescrita só abre depois da correção publicada")
	}
	if s.RewriteCount >= maxRewrites {
		return lessonplan.Conflict("o limite de reescritas desta atividade acabou")
	}
	s.Status = SubmissionDraft
	s.InputType = InputDigital
	s.Rewriting = true
	s.DraftContent = lastContent
	s.DraftVersion++
	s.UpdatedAt = now
	return nil
}

// MarkStatus troca o estado de processamento (fila de correção).
func (s *Submission) MarkStatus(st SubmissionStatus, reason string, now time.Time) {
	s.Status = st
	s.FailureReason = reason
	s.UpdatedAt = now
}
