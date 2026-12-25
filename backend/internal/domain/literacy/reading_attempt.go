package literacy

import (
	"math"
	"slices"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Tentativa de leitura de um aluno numa avaliação (PRD §14.4, reading_attempts).

// ReadingAttemptStatus é o estado da tentativa.
type ReadingAttemptStatus string

const (
	ReadingInProgress ReadingAttemptStatus = "in_progress"
	ReadingSubmitted  ReadingAttemptStatus = "submitted"
	ReadingCompleted  ReadingAttemptStatus = "completed" // indicadores prontos, esperando o professor
	ReadingPublished  ReadingAttemptStatus = "published"
	ReadingFailed     ReadingAttemptStatus = "failed"
)

// Recognition é o que o reconhecedor de fala devolveu. Model fica vazio quando
// não houve reconhecimento automático.
type Recognition struct {
	Model      string
	Transcript string
	Words      []RecognizedWord
}

// ReadingAnalysis diz como a parte foi medida. A transcrição é a original do
// reconhecedor: os ajustes do professor não a alteram.
type ReadingAnalysis struct {
	Model      string
	Version    string
	Transcript string
	At         time.Time
}

// ReadingPartResult é uma parte gravada e o que foi medido nela.
type ReadingPartResult struct {
	Part         ReadingPart
	AudioKey     string
	AudioType    string
	AudioSeconds float64
	Words        []RecognizedWord
	Metrics      *ReadingMetrics
	Analysis     *ReadingAnalysis // nil nas leituras medidas antes do registro
	Adjusted     bool
}

// ReadingAnswer é a resposta a uma questão de compreensão.
type ReadingAnswer struct {
	QuestionID string
	Choice     *int
	Text       string
	Correct    *bool
}

// Adjustment é uma mudança manual do professor (RN-020).
type Adjustment struct {
	At     time.Time
	By     string
	Field  string
	Before string
	After  string
	Reason string
}

// ReadingAttempt é a tentativa do aluno.
type ReadingAttempt struct {
	ID                  string
	TenantID            string
	ActivityID          string
	StudentID           string
	StudentName         string
	ClassID             string
	Grade               Grade
	Parts               []ReadingPartResult
	Answers             []ReadingAnswer
	Status              ReadingAttemptStatus
	ProfileSuggested    ReaderProfile
	Profile             ReaderProfile
	ProfileNeedsConfirm bool
	ProfileScale        string
	NeedsReview         bool
	Adjustments         []Adjustment
	CreatedAt           time.Time
	UpdatedAt           time.Time
	SubmittedAt         *time.Time
	PublishedAt         *time.Time
}

// NewReadingAttempt abre a tentativa.
func NewReadingAttempt(id, tenantID, activityID, studentID, studentName, classID string, grade Grade, now time.Time) *ReadingAttempt {
	return &ReadingAttempt{ID: id, TenantID: tenantID, ActivityID: activityID, StudentID: studentID, StudentName: studentName,
		ClassID: classID, Grade: grade, Status: ReadingInProgress, CreatedAt: now, UpdatedAt: now}
}

// PartResult devolve a parte, se gravada.
func (t *ReadingAttempt) PartResult(p ReadingPart) (*ReadingPartResult, bool) {
	for i := range t.Parts {
		if t.Parts[i].Part == p {
			return &t.Parts[i], true
		}
	}
	return nil, false
}

// RecordPart grava (ou regrava) uma parte. Devolve a chave do áudio antigo.
func (t *ReadingAttempt) RecordPart(a *ReadingActivity, p ReadingPart, key, contentType string, seconds float64, now time.Time) (old string, err error) {
	if t.Status != ReadingInProgress {
		return "", lessonplan.Conflict("a leitura já foi enviada")
	}
	if !slices.Contains(a.Parts(), p) {
		return "", lessonplan.Invalid("parte que não é desta avaliação", lessonplan.FieldError{Field: "part", Reason: "invalid"})
	}
	if seconds <= 0 || seconds > MaxRecordingSeconds {
		return "", lessonplan.Invalid("gravação de até 90 segundos", lessonplan.FieldError{Field: "duration", Reason: "out_of_range"})
	}
	if r, ok := t.PartResult(p); ok {
		old = r.AudioKey
		*r = ReadingPartResult{Part: p, AudioKey: key, AudioType: contentType, AudioSeconds: seconds}
	} else {
		t.Parts = append(t.Parts, ReadingPartResult{Part: p, AudioKey: key, AudioType: contentType, AudioSeconds: seconds})
	}
	t.UpdatedAt = now
	return old, nil
}

// Answer grava as respostas de compreensão; a múltipla escolha é corrigida na hora.
func (t *ReadingAttempt) Answer(a *ReadingActivity, answers []ReadingAnswer, now time.Time) error {
	if t.Status != ReadingInProgress {
		return lessonplan.Conflict("a leitura já foi enviada")
	}
	var out []ReadingAnswer
	for _, ans := range answers {
		i := slices.IndexFunc(a.Questions, func(q ReadingQuestion) bool { return q.ID == ans.QuestionID })
		if i < 0 {
			return lessonplan.Invalid("questão que não é desta avaliação", lessonplan.FieldError{Field: "answers", Reason: "invalid"})
		}
		q := a.Questions[i]
		ans.Text = strings.TrimSpace(ans.Text)
		if q.Kind == "mcq" {
			ok := ans.Choice != nil && *ans.Choice == q.Answer
			ans.Correct = &ok
		}
		out = append(out, ans)
	}
	t.Answers, t.UpdatedAt = out, now
	return nil
}

// Submit envia a leitura: todas as partes gravadas.
func (t *ReadingAttempt) Submit(a *ReadingActivity, now time.Time) error {
	if t.Status != ReadingInProgress {
		return lessonplan.Conflict("a leitura já foi enviada")
	}
	for _, p := range a.Parts() {
		if _, ok := t.PartResult(p); !ok {
			return lessonplan.Invalid("grave todas as partes antes de enviar", lessonplan.FieldError{Field: "parts", Reason: "missing"})
		}
	}
	t.Status, t.SubmittedAt, t.UpdatedAt = ReadingSubmitted, &now, now
	return nil
}

// ApplyRecognition grava as palavras reconhecidas de uma parte e mede. Com
// todas as partes medidas, a tentativa fica completa (e com perfil, no teste
// do 2º ano).
func (t *ReadingAttempt) ApplyRecognition(a *ReadingActivity, p ReadingPart, rec Recognition, pol ConfidencePolicy, now time.Time) error {
	r, ok := t.PartResult(p)
	if !ok {
		return lessonplan.NotFound("parte não gravada")
	}
	m := Measure(TokenizeReference(a.Reference(p)), rec.Words, a.TimedPart(), r.AudioSeconds)
	if rec.Model == "" {
		m.Confidence = nil // sem análise automática não há o que medir
	} else {
		pol.apply(&m)
	}
	r.Words, r.Metrics = rec.Words, &m
	r.Analysis = &ReadingAnalysis{Model: rec.Model, Version: ReadingAnalysisVersion, Transcript: rec.Transcript, At: now}
	t.UpdatedAt = now
	for _, x := range t.Parts {
		if x.Metrics == nil {
			return nil
		}
	}
	t.finish(a)
	return nil
}

func (t *ReadingAttempt) finish(a *ReadingActivity) {
	t.Status = ReadingCompleted
	t.NeedsReview = false
	for _, x := range t.Parts {
		if x.Metrics != nil && x.Metrics.NeedsReview {
			t.NeedsReview = true
		}
	}
	t.suggestProfile(a)
}

func (t *ReadingAttempt) suggestProfile(a *ReadingActivity) {
	if a.Kind != ReadingTest || !ProfileAppliesTo(t.Grade) {
		t.ProfileSuggested, t.Profile, t.ProfileNeedsConfirm, t.ProfileScale = "", "", false, ""
		return
	}
	w, _ := t.PartResult(PartWords)
	ps, _ := t.PartResult(PartPseudowords)
	tx, _ := t.PartResult(PartText)
	p, confirm := SuggestProfile(CAEdScale2023, *w.Metrics, *ps.Metrics, *tx.Metrics)
	t.ProfileSuggested, t.Profile, t.ProfileNeedsConfirm, t.ProfileScale = p, p, confirm, CAEdScale2023.Version
	if confirm {
		t.NeedsReview = true
	}
}

// CountsEdit é o ajuste do professor numa parte (PRD §5.5: revisão quando há incerteza).
type CountsEdit struct {
	Correct, Omissions, Substitutions, Insertions int
}

// AdjustCounts troca as contagens de uma parte e recalcula velocidade e
// precisão, com registro (RN-020).
func (t *ReadingAttempt) AdjustCounts(a *ReadingActivity, p ReadingPart, c CountsEdit, by, reason string, now time.Time) error {
	if t.Status != ReadingCompleted && t.Status != ReadingPublished {
		return lessonplan.Conflict("a leitura ainda não foi medida")
	}
	if strings.TrimSpace(reason) == "" {
		return lessonplan.Invalid("diga o motivo do ajuste", lessonplan.FieldError{Field: "reason", Reason: "required"})
	}
	if c.Correct < 0 || c.Omissions < 0 || c.Substitutions < 0 || c.Insertions < 0 {
		return lessonplan.Invalid("contagem negativa", lessonplan.FieldError{Field: "counts", Reason: "invalid"})
	}
	r, ok := t.PartResult(p)
	if !ok || r.Metrics == nil {
		return lessonplan.NotFound("parte não medida")
	}
	m := r.Metrics
	before := itoa(m.Correct) + "/" + itoa(m.Omissions) + "/" + itoa(m.Substitutions) + "/" + itoa(m.Insertions)
	m.Correct, m.Omissions, m.Substitutions, m.Insertions = c.Correct, c.Omissions, c.Substitutions, c.Insertions
	m.TotalWords = c.Correct + c.Omissions + c.Substitutions
	errs := c.Omissions + c.Substitutions
	if m.DurationSeconds >= 1 {
		m.WCPM = math.Round(float64(m.TotalWords-errs)/(m.DurationSeconds/60)*10) / 10
	}
	m.Accuracy = 0
	if c.Correct+errs > 0 {
		m.Accuracy = math.Round(float64(c.Correct)/float64(c.Correct+errs)*1000) / 1000
	}
	r.Adjusted = true
	t.Adjustments = append(t.Adjustments, Adjustment{At: now, By: by, Field: "contagem:" + string(p), Before: before,
		After: itoa(c.Correct) + "/" + itoa(c.Omissions) + "/" + itoa(c.Substitutions) + "/" + itoa(c.Insertions), Reason: strings.TrimSpace(reason)})
	if prev := t.Profile; a.Kind == ReadingTest && ProfileAppliesTo(t.Grade) {
		t.suggestProfile(a)
		if prev != t.Profile {
			t.Adjustments = append(t.Adjustments, Adjustment{At: now, By: by, Field: "perfil", Before: string(prev), After: string(t.Profile), Reason: "recalculado depois do ajuste"})
		}
	}
	t.UpdatedAt = now
	return nil
}

// ConfirmProfile é a decisão do professor sobre o perfil (Pré-leitor 1 a 3 são qualitativos).
func (t *ReadingAttempt) ConfirmProfile(p ReaderProfile, by string, now time.Time) error {
	if t.ProfileScale == "" {
		return lessonplan.Conflict("esta leitura não tem perfil de leitor (só o teste do 2º ano)")
	}
	if _, ok := ProfileLabels[p]; !ok {
		return lessonplan.Invalid("perfil inválido", lessonplan.FieldError{Field: "profile", Reason: "invalid"})
	}
	if p != t.Profile {
		t.Adjustments = append(t.Adjustments, Adjustment{At: now, By: by, Field: "perfil", Before: string(t.Profile), After: string(p), Reason: "decisão do professor"})
	}
	t.Profile, t.ProfileNeedsConfirm, t.UpdatedAt = p, false, now
	return nil
}

// Publish libera os indicadores ao aluno.
func (t *ReadingAttempt) Publish(now time.Time) error {
	if t.Status != ReadingCompleted {
		return lessonplan.Conflict("a leitura não está pronta para publicar")
	}
	if t.ProfileNeedsConfirm {
		return lessonplan.Conflict("confirme o perfil de leitor antes de publicar")
	}
	t.Status, t.PublishedAt, t.UpdatedAt = ReadingPublished, &now, now
	return nil
}

// ComprehensionScore é a fração de acertos na múltipla escolha (nil sem questões).
func (t *ReadingAttempt) ComprehensionScore() *float64 {
	total, right := 0, 0
	for _, a := range t.Answers {
		if a.Correct != nil {
			total++
			if *a.Correct {
				right++
			}
		}
	}
	if total == 0 {
		return nil
	}
	v := math.Round(float64(right)/float64(total)*100) / 100
	return &v
}
