package lessonplan

import "strings"

// WizardInput é o contexto coletado nas etapas 1 a 8 do wizard — FR-04, PRD §7.
//
// Disciplina, série e tema são obrigatórios: sem eles a IA não tem o suficiente
// para produzir um plano alinhado à BNCC. Os demais campos refinam o resultado.
type WizardInput struct {
	Subject         string
	Grade           string
	Theme           string
	Objective       string
	DurationMinutes int
	Methodology     Methodology
	ClassLevel      ClassLevel
	Resources       []ClassResource
}

// Normalize apara espaços e aplica os padrões das etapas opcionais.
func (w WizardInput) Normalize() WizardInput {
	out := w
	out.Subject = strings.TrimSpace(w.Subject)
	out.Grade = strings.TrimSpace(w.Grade)
	out.Theme = strings.TrimSpace(w.Theme)
	out.Objective = strings.TrimSpace(w.Objective)
	if out.DurationMinutes == 0 {
		out.DurationMinutes = 50 // uma aula, o exemplo do PRD §7 etapa 5
	}
	if out.ClassLevel == "" {
		out.ClassLevel = ClassLevelAdequate
	}
	if out.Methodology == "" {
		out.Methodology = MethodologyLecture
	}
	out.Resources = dedupeResources(w.Resources)
	return out
}

// Validate verifica o wizard.
func (w WizardInput) Validate() error {
	var v validation

	v.require(w.Subject != "", "subject", "required")
	v.require(len([]rune(w.Subject)) <= maxTitleLen, "subject", "too_long")
	v.require(w.Grade != "", "grade", "required")
	v.require(len([]rune(w.Grade)) <= maxTitleLen, "grade", "too_long")
	v.require(w.Theme != "", "theme", "required")
	v.require(len([]rune(w.Theme)) <= maxTitleLen, "theme", "too_long")
	v.require(len([]rune(w.Objective)) <= maxTextLen, "objective", "too_long")

	v.require(w.DurationMinutes > 0, "duration_minutes", "must_be_positive")
	v.require(w.DurationMinutes <= maxDurationMinute, "duration_minutes", "too_large")
	v.require(w.Methodology.Valid(), "methodology", "invalid")
	v.require(w.ClassLevel.Valid(), "class_level", "invalid")

	for n, r := range w.Resources {
		if !r.Valid() {
			v.add(indexed("resources", n), "invalid")
		}
	}

	return v.result("dados do wizard inválidos")
}

// SuggestedTitle é o título do plano quando a IA não devolve um.
func (w WizardInput) SuggestedTitle() string {
	if w.Theme == "" {
		return "Plano de aula"
	}
	return w.Theme
}

// ResourceLabels devolve os rótulos legíveis dos recursos, para o prompt.
func (w WizardInput) ResourceLabels() []string {
	if len(w.Resources) == 0 {
		return nil
	}
	out := make([]string, 0, len(w.Resources))
	for _, r := range w.Resources {
		out = append(out, r.Label())
	}
	return out
}

func dedupeResources(in []ClassResource) []ClassResource {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[ClassResource]struct{}, len(in))
	out := make([]ClassResource, 0, len(in))
	for _, r := range in {
		if _, dup := seen[r]; dup {
			continue
		}
		seen[r] = struct{}{}
		out = append(out, r)
	}
	return out
}

func cloneResources(in []ClassResource) []ClassResource {
	if in == nil {
		return nil
	}
	out := make([]ClassResource, len(in))
	copy(out, in)
	return out
}
