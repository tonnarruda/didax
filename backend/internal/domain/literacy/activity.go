package literacy

import (
	"slices"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Atividade (SPEC-023 Entrega D): publica uma proposta aprovada para turmas
// ou alunos, com prazo. Congela uma cópia da proposta e a versão da rubrica
// (RB-06): editar depois a proposta ou a rubrica não muda o que já foi
// publicado.

// ActivityStatus é o estado da atividade.
type ActivityStatus string

const (
	ActivityDraft     ActivityStatus = "draft"
	ActivityPublished ActivityStatus = "published"
	ActivityClosed    ActivityStatus = "closed"
)

// Mode é a forma de entrega aceita.
type Mode string

const (
	ModeDigital     Mode = "digital"
	ModeHandwritten Mode = "handwritten"
)

// Limites da atividade.
const (
	MaxRewritesLimit    = 3
	MaxTimeLimitMinutes = 180
	// TimeGrace é a tolerância depois do tempo de prova para o último salvamento.
	TimeGrace = 30 * time.Second
)

// ActivityInput é o que o professor configura ao publicar.
type ActivityInput struct {
	PromptID    string
	ClassIDs    []string
	StudentIDs  []string
	Modes       []Mode
	OpensAt     *time.Time
	DueAt       *time.Time
	AllowLate   bool
	MaxRewrites int
	// TimeLimitMinutes é o tempo de prova do simulado (EN-05); 0 = sem tempo.
	TimeLimitMinutes int
	// InterventionID vincula a atividade a uma intervenção (D-23). Não é
	// gravado na atividade: o vínculo fica na intervenção.
	InterventionID string
}

// Activity é uma atividade de produção textual.
type Activity struct {
	ID       string
	TenantID string
	AuthorID string
	ActivityInput
	Prompt        WritingPrompt // cópia congelada
	RubricID      string
	RubricVersion int
	Status        ActivityStatus
	CreatedAt     time.Time
	UpdatedAt     time.Time
	PublishedAt   *time.Time
}

// NewActivity monta a atividade em rascunho a partir de uma proposta aprovada
// e da versão ativa da rubrica dela.
func NewActivity(id, tenantID, authorID string, p *WritingPrompt, r *Rubric, in ActivityInput, now time.Time) (*Activity, error) {
	if p == nil || p.Status != PromptApproved {
		return nil, lessonplan.Invalid("aprove a proposta antes de publicar", lessonplan.FieldError{Field: "prompt_id", Reason: "not_approved"})
	}
	if r == nil || r.RubricID != p.RubricID || r.Status != RubricActive || !r.FitsGrade(p.Grade) || !r.FitsGenre(p.Genre) {
		return nil, lessonplan.Invalid("a rubrica da proposta não está ativa ou não serve para ela", lessonplan.FieldError{Field: "rubric_id", Reason: "incompatible"})
	}
	in.PromptID = p.ID
	in.ClassIDs = dedupe(in.ClassIDs)
	in.StudentIDs = dedupe(in.StudentIDs)
	if len(in.Modes) == 0 {
		in.Modes = []Mode{ModeDigital}
	}
	if err := in.validate(); err != nil {
		return nil, err
	}
	snap := *p
	snap.SkillCodes = append([]string(nil), p.SkillCodes...)
	snap.SuggestedSkillCodes = nil
	snap.MotivatingTexts = append([]MotivatingText(nil), p.MotivatingTexts...)
	return &Activity{ID: id, TenantID: tenantID, AuthorID: authorID, ActivityInput: in, Prompt: snap,
		RubricID: r.RubricID, RubricVersion: r.Version, Status: ActivityDraft, CreatedAt: now, UpdatedAt: now}, nil
}

func (in ActivityInput) validate() error {
	var fields []lessonplan.FieldError
	add := func(f, r string) { fields = append(fields, lessonplan.FieldError{Field: f, Reason: r}) }
	if len(in.ClassIDs) == 0 {
		add("class_ids", "required")
	}
	for _, m := range in.Modes {
		if m != ModeDigital && m != ModeHandwritten {
			add("modes", "invalid")
		}
	}
	if in.TimeLimitMinutes < 0 || in.TimeLimitMinutes > MaxTimeLimitMinutes {
		add("time_limit_minutes", "out_of_range")
	}
	if in.MaxRewrites < 0 || in.MaxRewrites > MaxRewritesLimit {
		add("max_rewrites", "out_of_range")
	}
	if in.OpensAt != nil && in.DueAt != nil && !in.DueAt.After(*in.OpensAt) {
		add("due_at", "before_opens_at")
	}
	if len(fields) > 0 {
		return lessonplan.Invalid("atividade inválida", fields...)
	}
	return nil
}

func dedupe(xs []string) []string {
	out := []string{}
	for _, x := range xs {
		if x != "" && !slices.Contains(out, x) {
			out = append(out, x)
		}
	}
	return out
}

// Publish libera a atividade para os alunos.
func (a *Activity) Publish(now time.Time) error {
	if a.Status != ActivityDraft {
		return lessonplan.Conflict("a atividade já foi publicada")
	}
	a.Status = ActivityPublished
	a.PublishedAt = &now
	a.UpdatedAt = now
	return nil
}

// Close encerra os envios (correções e reescritas em andamento continuam).
func (a *Activity) Close(now time.Time) error {
	if a.Status != ActivityPublished {
		return lessonplan.Conflict("só atividade publicada pode ser encerrada")
	}
	a.Status = ActivityClosed
	a.UpdatedAt = now
	return nil
}

// TargetsStudent diz se a atividade é para o aluno (RN-003): publicada para
// uma turma dele ou para ele. Com StudentIDs, vale só para esses alunos das
// turmas escolhidas.
func (a *Activity) TargetsStudent(studentID string, studentClassIDs []string) bool {
	inClass := false
	for _, c := range studentClassIDs {
		if slices.Contains(a.ClassIDs, c) {
			inClass = true
			break
		}
	}
	if !inClass {
		return false
	}
	return len(a.StudentIDs) == 0 || slices.Contains(a.StudentIDs, studentID)
}

// VisibleTo diz se o aluno vê a atividade agora: publicada (ou encerrada,
// para ver o histórico), aberta e direcionada a ele.
func (a *Activity) VisibleTo(studentID string, studentClassIDs []string, now time.Time) bool {
	if a.Status == ActivityDraft {
		return false
	}
	if a.OpensAt != nil && now.Before(*a.OpensAt) {
		return false
	}
	return a.TargetsStudent(studentID, studentClassIDs)
}

// AcceptsSubmission diz se o aluno ainda pode enviar (AT-04) e se o envio é
// atrasado.
func (a *Activity) AcceptsSubmission(now time.Time) (late bool, err error) {
	if a.Status != ActivityPublished {
		return false, lessonplan.Conflict("a atividade não está aberta para envios")
	}
	if a.OpensAt != nil && now.Before(*a.OpensAt) {
		return false, lessonplan.Conflict("a atividade ainda não abriu")
	}
	if a.DueAt != nil && now.After(*a.DueAt) {
		if !a.AllowLate {
			return false, lessonplan.Conflict("o prazo de entrega acabou")
		}
		return true, nil
	}
	return false, nil
}

// AllowsMode diz se a forma de entrega é aceita.
func (a *Activity) AllowsMode(m Mode) bool { return slices.Contains(a.Modes, m) }

// Deadline é o fim do tempo de prova para quem começou em startedAt; zero se
// a atividade não tem tempo.
func (a *Activity) Deadline(startedAt *time.Time) time.Time {
	if a.TimeLimitMinutes <= 0 || startedAt == nil {
		return time.Time{}
	}
	return startedAt.Add(time.Duration(a.TimeLimitMinutes) * time.Minute)
}

// TimeIsUp diz se o tempo de prova acabou (com a tolerância).
func (a *Activity) TimeIsUp(startedAt *time.Time, now time.Time) bool {
	d := a.Deadline(startedAt)
	return !d.IsZero() && now.After(d.Add(TimeGrace))
}
