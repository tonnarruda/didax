package intervention

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Limites do plano.
const (
	MaxPlanItems = 6
	MaxPlanText  = 500
)

// Plan é o que a intervenção pretende: objetivo, estratégias, atividades e
// como saber que deu certo. Pode vir de uma sugestão da IA, mas só existe
// depois que uma pessoa salva.
type Plan struct {
	Objective       string   `json:"objective"`
	Strategies      []string `json:"strategies"`
	Activities      []string `json:"activities"`
	SuccessCriteria string   `json:"success_criteria"`
}

// IsZero diz se não há plano.
func (p *Plan) IsZero() bool {
	return p == nil || (p.Objective == "" && p.SuccessCriteria == "" && len(p.Strategies) == 0 && len(p.Activities) == 0)
}

// Clone copia o plano.
func (p *Plan) Clone() *Plan {
	if p == nil {
		return nil
	}
	c := *p
	c.Strategies, c.Activities = append([]string{}, p.Strategies...), append([]string{}, p.Activities...)
	return &c
}

// Equal compara dois planos já normalizados.
func (p *Plan) Equal(o *Plan) bool {
	if p.IsZero() || o.IsZero() {
		return p.IsZero() && o.IsZero()
	}
	return p.Objective == o.Objective && p.SuccessCriteria == o.SuccessCriteria && slices.Equal(p.Strategies, o.Strategies) && slices.Equal(p.Activities, o.Activities)
}

// NormalizePlan apara e confere. Plano vazio vira nil.
func NormalizePlan(p *Plan) (*Plan, error) {
	if p == nil {
		return nil, nil
	}
	line := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	list := func(in []string) []string {
		out := []string{}
		for _, s := range in {
			if s = line(s); s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	out := &Plan{Objective: line(p.Objective), SuccessCriteria: line(p.SuccessCriteria), Strategies: list(p.Strategies), Activities: list(p.Activities)}
	if out.IsZero() {
		return nil, nil
	}
	for field, items := range map[string][]string{"plan.objective": {out.Objective}, "plan.success_criteria": {out.SuccessCriteria},
		"plan.strategies": out.Strategies, "plan.activities": out.Activities} {
		if len(items) > MaxPlanItems {
			return nil, lessonplan.Invalid("o plano vai até 6 itens por lista", lessonplan.FieldError{Field: field, Reason: "too_many"})
		}
		for _, s := range items {
			if utf8.RuneCountInString(s) > MaxPlanText {
				return nil, lessonplan.Invalid("cada texto do plano vai até 500 caracteres", lessonplan.FieldError{Field: field, Reason: "too_long"})
			}
		}
	}
	return out, nil
}

// SetPlan troca o plano. Só com a intervenção em andamento: a encerrada é
// registro.
func (it *Intervention) SetPlan(p *Plan, now time.Time) error {
	if !it.IsActive() {
		return lessonplan.Invalid("reabra a intervenção para mudar o plano", lessonplan.FieldError{Field: "status", Reason: "not_active"})
	}
	n, err := NormalizePlan(p)
	if err != nil {
		return err
	}
	it.Plan, it.UpdatedAt = n, now
	return nil
}

// Decision é o que a pessoa fez com a sugestão da IA (Radar 4.2).
type Decision string

const (
	DecisionPending   Decision = "pending"
	DecisionAccepted  Decision = "accepted"
	DecisionEdited    Decision = "edited"
	DecisionDiscarded Decision = "discarded"
)

// Suggestion é a sugestão da IA e o destino dela. Guarda o texto original, a
// versão do prompt e do modelo; não tem nome nem código de aluno.
type Suggestion struct {
	ID         string
	TenantID   string
	ClassID    string
	Subject    string
	SkillCodes []string
	Plan       Plan
	// Model e Prompt identificam quem escreveu.
	Model  string
	Prompt string

	RequestedBy string
	CreatedAt   time.Time

	Decision       Decision
	DecidedBy      string
	DecidedAt      *time.Time
	InterventionID string
}

// Decide registra o destino. Uma vez decidida, não muda.
func (s *Suggestion) Decide(d Decision, by, interventionID string, now time.Time) error {
	if s.Decision != DecisionPending {
		return lessonplan.Conflict("esta sugestão já teve uma decisão")
	}
	at := now
	s.Decision, s.DecidedBy, s.DecidedAt, s.InterventionID = d, by, &at, interventionID
	return nil
}
