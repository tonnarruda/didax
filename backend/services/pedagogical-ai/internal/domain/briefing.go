package domain

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/tonnarruda/didax/backend/shared/errs"
)

// Limites do plano e do assistente: os da main (lessonplan/content.go, wizard.go, annual.go).
const (
	MaxTitleLen        = 300
	MaxTextLen         = 20_000
	MaxListItems       = 200
	MaxListItemLen     = 2_000
	MaxStages          = 50
	MaxActivities      = 100
	MaxBNCCRefs        = 50
	MaxBNCCCodeLen     = 40
	MaxDurationMinutes = 60 * 24 // uma aula não passa de um dia
	DefaultDuration    = 50
	MaxBookSummaryLen  = 60_000
	MaxFileBytes       = 12 << 20
	MaxClarifications  = 3
	MaxLessonsPerWeek  = 40
	DefaultLessonsWeek = 2
	MaxAnnualPeriods   = 6
	MaxUnitsPerPeriod  = 20
	MaxUnitContents    = 50
	MaxLessonsPerUnit  = 400
	MaxSkillsPerUnit   = 30
)

// Kind é o tipo do plano.
type Kind string

// Tipos de plano.
const (
	KindLesson Kind = "LESSON"
	KindAnnual Kind = "ANNUAL"
)

// Valid diz se k é um tipo conhecido.
func (k Kind) Valid() bool { return k == KindLesson || k == KindAnnual }

// Base é o ponto de partida da geração.
type Base string

// Bases.
const (
	BaseScratch Base = "SCRATCH"
	BaseBook    Base = "BOOK"
)

// Valid diz se b é uma base conhecida.
func (b Base) Valid() bool { return b == BaseScratch || b == BaseBook }

// Methodology são as metodologias do assistente da main (vazio = a critério do planejador).
type Methodology string

// Metodologias (valores da main).
const (
	MethodologyLecture         Methodology = "aula_expositiva"
	MethodologyFlippedClass    Methodology = "sala_invertida"
	MethodologyProjectBased    Methodology = "abp"
	MethodologyGamification    Methodology = "gamificacao"
	MethodologyBlendedLearning Methodology = "ensino_hibrido"
	MethodologyProblemBased    Methodology = "aprendizagem_problemas"
	MethodologyHandsOn         Methodology = "mao_na_massa"
	MethodologyFiveE           Methodology = "modelo_5e"
	MethodologyInquiry         Methodology = "investigacao"
	MethodologyCaseStudy       Methodology = "estudo_caso"
)

var methodologies = map[Methodology][2]string{ // rótulo e orientação para a IA (textos da main)
	"":                         {"a critério do planejador", ""},
	MethodologyLecture:         {"aula expositiva", "exposição curta intercalada com perguntas à turma; o professor conduz, os alunos respondem e registram"},
	MethodologyFlippedClass:    {"sala invertida", "o contato inicial com o conteúdo é antes da aula (tarefa prévia); a aula é para resolver dúvidas e aplicar"},
	MethodologyProjectBased:    {"aprendizagem baseada em projetos", "um produto final concreto guia a aula; as etapas avançam o projeto e terminam com algo entregue ou apresentado"},
	MethodologyGamification:    {"gamificação", "regras, desafios e pontuação organizam a participação; o jogo serve ao objetivo de aprendizagem"},
	MethodologyBlendedLearning: {"ensino híbrido", "alterna momentos com tecnologia e momentos presenciais, como estações por rotação"},
	MethodologyProblemBased:    {"aprendizagem baseada em problemas", "a aula começa por um problema real e aberto; os alunos investigam e propõem soluções antes da sistematização"},
	MethodologyHandsOn:         {"atividade prática (mão na massa)", "a maior parte do tempo é manipulação de material concreto ou experimento; o conceito sai da prática"},
	MethodologyFiveE:           {"modelo 5E", "use exatamente cinco etapas, nesta ordem e com estes nomes: Engajar, Explorar, Explicar, Elaborar, Avaliar"},
	MethodologyInquiry:         {"aprendizagem por investigação", "parte de uma pergunta investigável; os alunos levantam hipóteses, coletam evidências e concluem"},
	MethodologyCaseStudy:       {"estudo de caso", "a turma analisa um caso real ou verossímil, discute perspectivas e aplica os conceitos para decidir"},
}

// Valid diz se m é uma metodologia conhecida (ou vazia).
func (m Methodology) Valid() bool { _, ok := methodologies[m]; return ok }

// Label é o rótulo em português, usado no prompt.
func (m Methodology) Label() string { return methodologies[m][0] }

// Guidance diz à IA como a metodologia molda as etapas; vazio quando o nome basta.
func (m Methodology) Guidance() string { return methodologies[m][1] }

// Language é o idioma do material gerado.
type Language string

// Idiomas (valores da main).
const (
	LanguagePTBR Language = "pt-BR"
	LanguageEN   Language = "en"
	LanguageES   Language = "es"
)

var languageLabels = map[Language]string{LanguagePTBR: "Português do Brasil", LanguageEN: "English", LanguageES: "Español"}

// Valid diz se l é um idioma conhecido.
func (l Language) Valid() bool { _, ok := languageLabels[l]; return ok }

// Label é o nome do idioma no prompt.
func (l Language) Label() string { return languageLabels[l] }

// PeriodKind é a divisão do ano no plano anual.
type PeriodKind string

// Divisões do ano.
const (
	PeriodBimester  PeriodKind = "BIMESTRE"
	PeriodTrimester PeriodKind = "TRIMESTRE"
	PeriodSemester  PeriodKind = "SEMESTRE"
)

// Valid diz se p é uma divisão conhecida.
func (p PeriodKind) Valid() bool {
	return p == PeriodBimester || p == PeriodTrimester || p == PeriodSemester
}

// Count é o número de períodos do ano: 4 bimestres, 3 trimestres ou 2 semestres.
func (p PeriodKind) Count() int {
	switch p {
	case PeriodTrimester:
		return 3
	case PeriodSemester:
		return 2
	}
	return 4
}

// Label é o nome do período no singular ("bimestre").
func (p PeriodKind) Label() string { return strings.ToLower(string(p)) }

// DefaultPeriodName é o nome do n-ésimo período (1-based): "1º bimestre".
func DefaultPeriodName(kind PeriodKind, n int) string { return strconv.Itoa(n) + "º " + kind.Label() }

// Clarification é uma pergunta do esclarecimento com a resposta escolhida (FR-66).
type Clarification struct {
	Question string
	Answer   string
}

// File é um arquivo enviado com o briefing. Vai ao modelo e nunca é gravado (FR-64).
type File struct {
	Name        string
	ContentType string // detectado pelos bytes, nunca pelo nome
	Data        []byte
}

// DetectContentType reconhece pelos bytes os tipos aceitos: PDF, PNG, JPEG e WEBP.
// Outro conteúdo → "".
func DetectContentType(data []byte) string {
	switch {
	case bytes.HasPrefix(data, []byte("%PDF")):
		return "application/pdf"
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		return "image/png"
	case bytes.HasPrefix(data, []byte("\xff\xd8\xff")):
		return "image/jpeg"
	case len(data) >= 12 && bytes.Equal(data[:4], []byte("RIFF")) && bytes.Equal(data[8:12], []byte("WEBP")):
		return "image/webp"
	}
	return ""
}

// Briefing é o que o professor preenche no assistente (FR-63). Os arquivos não
// são gravados: o briefing guardado no plano tem só o nome deles.
type Briefing struct {
	ClassGroupID       string
	SubjectID          string
	Kind               Kind
	Base               Base
	Theme              string
	PreferredSkills    []string
	KnowledgeObjects   string
	LearningObjectives string
	DurationMinutes    int
	Methodology        Methodology
	Language           Language
	Clarifications     []Clarification
	BookSummary        string
	PeriodKind         PeriodKind
	PeriodNumber       int
	LessonsPerWeek     int
	BookFile           *File
	ReferenceFile      *File
}

// IsAnnual diz se o pedido é de plano anual (do ano ou de um período).
func (b Briefing) IsAnnual() bool { return b.Kind == KindAnnual }

// FromBook diz se o plano parte de um livro.
func (b Briefing) FromBook() bool { return b.Base == BaseBook }

// Normalize apara espaços e aplica os padrões da main: tipo aula, base do zero,
// idioma pt-BR, 50 min na aula e 2 aulas por semana no anual (que não tem duração).
func (b Briefing) Normalize() Briefing {
	t := strings.TrimSpace
	out := b
	out.Theme, out.KnowledgeObjects, out.LearningObjectives, out.BookSummary =
		t(b.Theme), t(b.KnowledgeObjects), t(b.LearningObjectives), t(b.BookSummary)
	out.PeriodKind = PeriodKind(strings.ToUpper(t(string(b.PeriodKind))))
	if out.Kind == "" {
		out.Kind = KindLesson
	}
	if out.Base == "" {
		out.Base = BaseScratch
	}
	if out.Language == "" {
		out.Language = LanguagePTBR
	}
	if out.IsAnnual() {
		out.DurationMinutes = 0
		if out.LessonsPerWeek == 0 {
			out.LessonsPerWeek = DefaultLessonsWeek
		}
	} else if out.DurationMinutes == 0 {
		out.DurationMinutes = DefaultDuration
	}
	out.PreferredSkills = nil
	seen := map[string]bool{}
	for _, c := range b.PreferredSkills {
		c = strings.ToUpper(t(c))
		if c != "" && !seen[c] {
			seen[c] = true
			out.PreferredSkills = append(out.PreferredSkills, c)
		}
	}
	out.Clarifications = nil
	for _, c := range b.Clarifications {
		c.Question, c.Answer = t(c.Question), t(c.Answer)
		out.Clarifications = append(out.Clarifications, c)
	}
	for _, f := range []*File{out.BookFile, out.ReferenceFile} {
		if f != nil {
			f.ContentType = DetectContentType(f.Data)
		}
	}
	return out
}

func runes(s string) int { return len([]rune(s)) }

// Validate aplica as regras do assistente da main (FR-63, FR-64). Chame depois de Normalize.
func (b Briefing) Validate() error {
	var f errs.Fields
	f.Check(b.ClassGroupID != "", "classGroupId", errs.ReasonRequired)
	f.Check(b.SubjectID != "", "subjectId", errs.ReasonRequired)
	f.Check(b.Kind.Valid(), "kind", errs.ReasonNotAllowed)
	f.Check(b.Base.Valid(), "base", errs.ReasonNotAllowed)
	// No anual e no livro, o tema é opcional (o ano ou o livro dizem do que se trata).
	f.Check(b.Theme != "" || b.IsAnnual() || b.FromBook(), "theme", errs.ReasonRequired)
	f.Check(runes(b.Theme) <= MaxTitleLen, "theme", errs.ReasonTooLong)
	f.Check(runes(b.KnowledgeObjects) <= MaxTextLen, "knowledgeObjects", errs.ReasonTooLong)
	f.Check(runes(b.LearningObjectives) <= MaxTextLen, "learningObjectives", errs.ReasonTooLong)
	f.Check(runes(b.BookSummary) <= MaxBookSummaryLen, "bookSummary", errs.ReasonTooLong)
	f.Check(b.Methodology.Valid(), "methodology", errs.ReasonNotAllowed)
	f.Check(b.Language.Valid(), "language", errs.ReasonNotAllowed)
	f.Check(len(b.PreferredSkills) <= MaxBNCCRefs, "preferredSkills", "too_many")
	for i, c := range b.PreferredSkills {
		f.Check(runes(c) <= MaxBNCCCodeLen, "preferredSkills["+strconv.Itoa(i)+"]", errs.ReasonTooLong)
	}
	f.Check(len(b.Clarifications) <= MaxClarifications, "clarifications", "too_many")
	for i, c := range b.Clarifications {
		p := "clarifications[" + strconv.Itoa(i) + "]"
		f.Check(c.Question != "" && runes(c.Question) <= MaxListItemLen, p+".question", errs.ReasonInvalid)
		f.Check(c.Answer != "" && runes(c.Answer) <= MaxListItemLen, p+".answer", errs.ReasonInvalid)
	}
	if b.FromBook() {
		f.Check(b.BookSummary != "" || b.BookFile != nil, "bookSummary", errs.ReasonRequired)
	} else {
		f.Check(b.BookSummary == "" && b.BookFile == nil, "bookSummary", "requires_book_base")
	}
	if b.BookFile != nil {
		checkFile(&f, "bookFile", b.BookFile, "application/pdf")
	}
	if b.ReferenceFile != nil {
		f.Check(!b.IsAnnual(), "referenceFile", "only_for_lesson")
		checkFile(&f, "referenceFile", b.ReferenceFile, "application/pdf", "image/png", "image/jpeg", "image/webp")
	}
	if b.IsAnnual() {
		f.Check(b.PeriodKind.Valid(), "periodKind", errs.ReasonRequired)
		f.Check(b.PeriodNumber >= 0 && (!b.PeriodKind.Valid() || b.PeriodNumber <= b.PeriodKind.Count()), "periodNumber", errs.ReasonOutOfRange)
		f.Check(b.LessonsPerWeek >= 1 && b.LessonsPerWeek <= MaxLessonsPerWeek, "lessonsPerWeek", errs.ReasonOutOfRange)
	} else {
		f.Check(b.DurationMinutes >= 1 && b.DurationMinutes <= MaxDurationMinutes, "durationMinutes", errs.ReasonOutOfRange)
		f.Check(b.PeriodKind == "" && b.PeriodNumber == 0 && b.LessonsPerWeek == 0, "periodKind", "only_for_annual")
	}
	return f.Err()
}

func checkFile(f *errs.Fields, field string, file *File, allowed ...string) {
	switch {
	case len(file.Data) == 0:
		f.Add(field, "empty")
	case len(file.Data) > MaxFileBytes:
		f.Add(field, "too_large")
	default:
		ok := false
		for _, a := range allowed {
			ok = ok || file.ContentType == a
		}
		f.Check(ok, field, "unsupported_type")
	}
}

// Stored é o briefing como fica gravado no plano: sem os bytes dos arquivos.
func (b Briefing) Stored() Briefing {
	out := b
	for _, ref := range []**File{&out.BookFile, &out.ReferenceFile} {
		if *ref != nil {
			*ref = &File{Name: (*ref).Name, ContentType: (*ref).ContentType}
		}
	}
	return out
}
