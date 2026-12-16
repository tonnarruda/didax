package lessonplan

import "strings"

// WizardInput é o contexto coletado no formulário de geração por IA — FR-04.
//
// Disciplina, série e assunto (theme) são obrigatórios. Os demais campos
// refinam o resultado: habilidades BNCC sugeridas, objetos de conhecimento,
// objetivos de aprendizagem, duração, metodologia, idioma, anexos (metadados)
// e flag de busca na web.
type WizardInput struct {
	Subject string
	Grade   string
	// SchoolStage é a etapa de ensino (Infantil, Fundamental, Médio). Vazia,
	// é deduzida da série em Normalize.
	SchoolStage        SchoolStage
	Theme              string
	Skills             []BNCCRef
	KnowledgeObjects   string
	LearningObjectives string
	DurationMinutes    int
	Methodology        Methodology
	Language           Language
	Attachments        []Attachment
	// WebSearch é aceito por compatibilidade, mas não entra no prompt: não
	// há ferramenta de busca ligada à geração.
	WebSearch bool
	// ClassIDs são as turmas a que o plano gerado fica vinculado (opcional).
	ClassIDs []string

	// Kind é o tipo de plano a gerar: aula (padrão) ou anual (FR-38).
	Kind Kind
	// Base é de onde o plano parte: do zero (padrão) ou de um resumo de
	// livro (FR-45). BookSummary é o texto colado; BookFileName é o nome do
	// PDF opcional. O conteúdo do PDF vem em BookFile e nunca é gravado.
	Base         Base
	BookTitle    string
	BookSummary  string
	BookFileName string
	BookFile     *BookFile

	// Só no plano anual: divisão do ano e aulas por semana (FR-39). TermPeriods
	// vem do calendário escolar da escola, quando cadastrado (FR-44): nomes e
	// datas reais dos períodos. Não é enviado pelo cliente.
	//
	// PeriodNumber 0 é o plano do ano inteiro; com PeriodKind vazio, a divisão
	// é a do calendário da escola (resolvida no serviço). n > 0 é o plano de um
	// período só: o n-ésimo bimestre, trimestre ou semestre.
	PeriodKind     PeriodKind
	PeriodNumber   int
	LessonsPerWeek int
	TermPeriods    []AnnualPeriod
	// RequiredSkills são as habilidades da série que o plano do ano inteiro
	// precisa cobrir (QA IA-PROFESSOR A-11). Preenchidas pelo serviço a partir
	// do catálogo; não vêm do cliente nem são gravadas.
	RequiredSkills []BNCCRef

	// P2.3: material de referência do plano de aula (PDF ou imagem). Vai só
	// para a IA; nunca é gravado, como o PDF do livro.
	RefFile     *BookFile
	RefFileName string
}

// Base é o ponto de partida da geração.
type Base string

const (
	BaseScratch Base = "zero"
	BaseBook    Base = "livro"
)

func (b Base) Valid() bool { return b == BaseScratch || b == BaseBook }

// BookFile é o PDF do resumo do livro, usado só na chamada à IA.
type BookFile struct {
	ContentType string
	Data        []byte
}

// Limites da base livro.
const (
	maxBookSummaryLen = 60_000 // ~40 páginas de texto: acima disso, envie o PDF
	MaxBookFileBytes  = 12 << 20
)

// IsAnnual informa se o pedido é de plano com períodos: o do ano inteiro ou
// o de um período só.
func (w WizardInput) IsAnnual() bool { return w.Kind == KindAnnual }

// IsSinglePeriod informa se o pedido é do plano de um período só.
func (w WizardInput) IsSinglePeriod() bool { return w.IsAnnual() && w.PeriodNumber > 0 }

// PeriodName é o nome padrão do período pedido ("2º bimestre"); vazio no ano.
func (w WizardInput) PeriodName() string {
	if !w.IsSinglePeriod() {
		return ""
	}
	return DefaultPeriodName(w.PeriodKind, w.PeriodNumber)
}

// FromBook informa se o plano parte de um resumo de livro.
func (w WizardInput) FromBook() bool { return w.Base == BaseBook }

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
	out.SchoolStage = SchoolStageOrInfer(SchoolStage(strings.ToUpper(strings.TrimSpace(string(w.SchoolStage)))), out.Grade)
	out.Theme = strings.TrimSpace(w.Theme)
	out.KnowledgeObjects = strings.TrimSpace(w.KnowledgeObjects)
	out.LearningObjectives = strings.TrimSpace(w.LearningObjectives)
	out.Kind = w.Kind.OrLesson()
	if out.Base == "" {
		out.Base = BaseScratch
	}
	out.BookTitle = strings.TrimSpace(w.BookTitle)
	out.BookSummary = strings.TrimSpace(w.BookSummary)
	out.BookFileName = strings.TrimSpace(w.BookFileName)
	if out.IsAnnual() {
		// O plano anual não tem duração de aula: conta aulas previstas.
		out.DurationMinutes = 0
		if out.LessonsPerWeek == 0 {
			out.LessonsPerWeek = 2
		}
	} else if out.DurationMinutes == 0 {
		out.DurationMinutes = 50
	}
	if out.Language == "" {
		out.Language = LanguagePTBR
	}
	out.Skills = normalizeSkills(w.Skills)
	out.Attachments = normalizeAttachments(w.Attachments)
	out.ClassIDs = normalizeIDs(w.ClassIDs)
	return out
}

// Validate verifica o wizard.
func (w WizardInput) Validate() error {
	var v validation

	v.require(w.Subject != "", "subject", "required")
	v.require(len([]rune(w.Subject)) <= maxTitleLen, "subject", "too_long")
	v.require(w.Grade != "", "grade", "required")
	v.require(len([]rune(w.Grade)) <= maxTitleLen, "grade", "too_long")
	v.require(w.SchoolStage == "" || w.SchoolStage.Valid(), "school_stage", "invalid")
	// O plano anual cobre o ano todo: o assunto vira foco opcional. Com base
	// no livro, o assunto também é opcional (o livro diz do que se trata).
	v.require(w.Theme != "" || w.IsAnnual() || w.FromBook(), "theme", "required")
	v.require(len([]rune(w.Theme)) <= maxTitleLen, "theme", "too_long")
	v.require(w.Kind.Valid(), "kind", "invalid")
	v.require(w.Base.Valid(), "base", "invalid")
	v.require(len([]rune(w.BookTitle)) <= maxTitleLen, "book_title", "too_long")
	v.require(len([]rune(w.BookSummary)) <= maxBookSummaryLen, "book_summary", "too_long")
	v.require(len([]rune(w.BookFileName)) <= maxTitleLen, "book_file", "too_long")
	if w.FromBook() {
		v.require(w.BookSummary != "" || w.BookFile != nil, "book_summary", "required")
	} else {
		v.require(w.BookSummary == "" && w.BookFile == nil, "book_summary", "requires_book_base")
	}
	if w.RefFile != nil {
		v.require(!w.IsAnnual(), "reference_file", "only_for_lesson")
		v.require(len(w.RefFile.Data) > 0, "reference_file", "empty")
		v.require(len(w.RefFile.Data) <= MaxBookFileBytes, "reference_file", "too_large")
		switch w.RefFile.ContentType {
		case "application/pdf", "image/png", "image/jpeg", "image/webp":
		default:
			v.add("reference_file", "unsupported_type")
		}
	}
	if w.BookFile != nil {
		v.require(len(w.BookFile.Data) > 0, "book_file", "empty")
		v.require(len(w.BookFile.Data) <= MaxBookFileBytes, "book_file", "too_large")
		v.require(w.BookFile.ContentType == "application/pdf", "book_file", "must_be_pdf")
	}
	v.require(len([]rune(w.KnowledgeObjects)) <= maxTextLen, "knowledge_objects", "too_long")
	v.require(len([]rune(w.LearningObjectives)) <= maxTextLen, "learning_objectives", "too_long")

	if w.IsAnnual() {
		// Ano inteiro sem divisão escolhida segue o calendário da escola; o
		// plano de um período precisa dizer de que tipo é o período.
		v.require(w.PeriodKind.Valid() || (w.PeriodKind == "" && w.PeriodNumber == 0), "period_kind", "invalid")
		v.require(w.PeriodNumber >= 0, "period_number", "out_of_range")
		v.require(!w.PeriodKind.Valid() || w.PeriodNumber <= w.PeriodKind.Count(), "period_number", "out_of_range")
		v.require(w.LessonsPerWeek >= 1, "lessons_per_week", "must_be_positive")
		v.require(w.LessonsPerWeek <= maxLessonsPerWeek, "lessons_per_week", "too_large")
	} else {
		v.require(w.DurationMinutes > 0, "duration_minutes", "must_be_positive")
		v.require(w.DurationMinutes <= maxDurationMinute, "duration_minutes", "too_large")
		v.require(w.PeriodKind == "" && w.PeriodNumber == 0 && w.LessonsPerWeek == 0, "period_kind", "only_for_annual")
	}
	v.require(w.Methodology == "" || w.Methodology.Valid(), "methodology", "invalid")
	v.require(w.Language.Valid(), "language", "invalid")

	v.require(len(w.Skills) <= maxBNCCRefs, "skills", "too_many")
	for n, s := range w.Skills {
		path := indexed("skills", n)
		v.require(strings.TrimSpace(s.Code) != "", path+".code", "required")
		v.require(len([]rune(s.Code)) <= maxBNCCCodeLen, path+".code", "too_long")
		v.require(len([]rune(s.Description)) <= maxListItemLen, path+".description", "too_long")
	}

	v.require(len(w.ClassIDs) <= maxClassIDs, "class_ids", "too_many")
	for n, id := range w.ClassIDs {
		v.require(id != "", indexed("class_ids", n), "blank")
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
	switch {
	case w.IsAnnual():
		t := "Plano anual"
		if w.IsSinglePeriod() {
			t = "Plano do " + w.PeriodName()
		}
		if w.Subject != "" {
			t += " · " + w.Subject
		}
		if w.Grade != "" {
			t += " · " + w.Grade
		}
		return t
	case w.Theme != "":
		return w.Theme
	case w.BookTitle != "":
		return w.BookTitle
	}
	return "Plano de aula"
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

// normalizeIDs apara espaços e remove repetidos, mantendo a ordem. IDs em
// branco ficam para a validação acusar.
func normalizeIDs(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, id := range in {
		id = strings.TrimSpace(id)
		if id != "" {
			if _, dup := seen[id]; dup {
				continue
			}
			seen[id] = struct{}{}
		}
		out = append(out, id)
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
