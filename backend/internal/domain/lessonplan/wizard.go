package lessonplan

import "strings"

// WizardInput é o contexto coletado no formulário de geração por IA — FR-04.
//
// Disciplina, série e assunto (theme) são obrigatórios. Os demais campos
// refinam o resultado: habilidades BNCC sugeridas, objetos de conhecimento,
// objetivos de aprendizagem, duração, metodologia, idioma, anexos (metadados)
// e flag de busca na web.
type WizardInput struct {
	Subject            string
	Grade              string
	Theme              string
	Skills             []BNCCRef
	KnowledgeObjects   string
	LearningObjectives string
	DurationMinutes    int
	Methodology        Methodology
	Language           Language
	Attachments        []Attachment
	WebSearch          bool
}

// Attachment é um arquivo referenciado como conteúdo extra do wizard.
// Nesta iteração só metadados entram no prompt — não há upload.
type Attachment struct {
	Name string
	URL  string
}

// Normalize apara espaços e aplica os padrões das opções opcionais.
func (w WizardInput) Normalize() WizardInput {
	out := w
	out.Subject = strings.TrimSpace(w.Subject)
	out.Grade = strings.TrimSpace(w.Grade)
	out.Theme = strings.TrimSpace(w.Theme)
	out.KnowledgeObjects = strings.TrimSpace(w.KnowledgeObjects)
	out.LearningObjectives = strings.TrimSpace(w.LearningObjectives)
	if out.DurationMinutes == 0 {
		out.DurationMinutes = 50
	}
	if out.Language == "" {
		out.Language = LanguagePTBR
	}
	out.Skills = normalizeSkills(w.Skills)
	out.Attachments = normalizeAttachments(w.Attachments)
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
	v.require(len([]rune(w.KnowledgeObjects)) <= maxTextLen, "knowledge_objects", "too_long")
	v.require(len([]rune(w.LearningObjectives)) <= maxTextLen, "learning_objectives", "too_long")

	v.require(w.DurationMinutes > 0, "duration_minutes", "must_be_positive")
	v.require(w.DurationMinutes <= maxDurationMinute, "duration_minutes", "too_large")
	v.require(w.Methodology == "" || w.Methodology.Valid(), "methodology", "invalid")
	v.require(w.Language.Valid(), "language", "invalid")

	v.require(len(w.Skills) <= maxBNCCRefs, "skills", "too_many")
	for n, s := range w.Skills {
		path := indexed("skills", n)
		v.require(strings.TrimSpace(s.Code) != "", path+".code", "required")
		v.require(len([]rune(s.Code)) <= maxBNCCCodeLen, path+".code", "too_long")
		v.require(len([]rune(s.Description)) <= maxListItemLen, path+".description", "too_long")
	}

	v.require(len(w.Attachments) <= maxListItems, "attachments", "too_many")
	for n, a := range w.Attachments {
		path := indexed("attachments", n)
		v.require(strings.TrimSpace(a.Name) != "", path+".name", "required")
		v.require(len([]rune(a.Name)) <= maxTitleLen, path+".name", "too_long")
		v.require(len([]rune(a.URL)) <= maxTextLen, path+".url", "too_long")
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

// AttachmentNames devolve os nomes dos anexos, para o prompt.
func (w WizardInput) AttachmentNames() []string {
	if len(w.Attachments) == 0 {
		return nil
	}
	out := make([]string, 0, len(w.Attachments))
	for _, a := range w.Attachments {
		out = append(out, a.Name)
	}
	return out
}

func normalizeSkills(in []BNCCRef) []BNCCRef {
	if len(in) == 0 {
		return nil
	}
	out := make([]BNCCRef, 0, len(in))
	seen := make(map[string]struct{}, len(in))
	for _, s := range in {
		code := strings.TrimSpace(s.Code)
		desc := strings.TrimSpace(s.Description)
		key := strings.ToUpper(code) + "\x00" + desc
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, BNCCRef{Code: code, Description: desc})
	}
	return out
}

func normalizeAttachments(in []Attachment) []Attachment {
	if len(in) == 0 {
		return nil
	}
	out := make([]Attachment, 0, len(in))
	for _, a := range in {
		out = append(out, Attachment{
			Name: strings.TrimSpace(a.Name),
			URL:  strings.TrimSpace(a.URL),
		})
	}
	return out
}

func cloneSkills(in []BNCCRef) []BNCCRef {
	if in == nil {
		return nil
	}
	out := make([]BNCCRef, len(in))
	copy(out, in)
	return out
}

func cloneAttachments(in []Attachment) []Attachment {
	if in == nil {
		return nil
	}
	out := make([]Attachment, len(in))
	copy(out, in)
	return out
}
