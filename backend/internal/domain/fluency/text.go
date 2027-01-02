package fluency

import (
	"strings"
	"time"
	"unicode"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// TextStatus é o ciclo de vida do texto de curadoria.
type TextStatus string

const (
	TextDraft     TextStatus = "draft"
	TextPublished TextStatus = "published"
)

// MaterialKind distingue texto corrido de lista de palavras.
type MaterialKind string

const (
	MaterialText  MaterialKind = "text"
	MaterialWords MaterialKind = "words"
)

// NormalizeKind trata kind vazio como texto, para sessões e bancos antigos.
func NormalizeKind(kind MaterialKind) MaterialKind {
	if kind == MaterialWords {
		return MaterialWords
	}
	return MaterialText
}

// Text é o banco versionado (PRD §7.3 fluency_texts).
type Text struct {
	ID               string       `json:"id" bson:"_id"`
	TenantID         string       `json:"tenant_id" bson:"tenant_id"`
	Grade            int          `json:"grade" bson:"grade"`
	BNCCCodes        []string     `json:"bncc_codes" bson:"bncc_codes"`
	Version          int          `json:"version" bson:"version"`
	Status           TextStatus   `json:"status" bson:"status"`
	Title            string       `json:"title,omitempty" bson:"title,omitempty"`
	Kind             MaterialKind `json:"kind,omitempty" bson:"kind,omitempty"`
	Body             string       `json:"body" bson:"body"`
	WordCount        int          `json:"word_count" bson:"word_count"`
	CurrentVersionID string       `json:"current_version_id,omitempty" bson:"current_version_id,omitempty"`
	CreatedAt        time.Time    `json:"created_at" bson:"created_at"`
}

// TextVersion é o recorte imutável usado numa sessão.
type TextVersion struct {
	TextVersionID string       `json:"text_version_id" bson:"_id"`
	TextID        string       `json:"text_id" bson:"text_id"`
	TenantID      string       `json:"tenant_id" bson:"tenant_id"`
	Grade         int          `json:"grade" bson:"grade"`
	BNCCCodes     []string     `json:"bncc_codes" bson:"bncc_codes"`
	Version       int          `json:"version" bson:"version"`
	Title         string       `json:"title,omitempty" bson:"title,omitempty"`
	Kind          MaterialKind `json:"kind,omitempty" bson:"kind,omitempty"`
	Body          string       `json:"body" bson:"body"`
	WordCount     int          `json:"word_count" bson:"word_count"`
	PublishedAt   time.Time    `json:"published_at" bson:"published_at"`
}

// TextInput cria um rascunho.
type TextInput struct {
	ID        string
	TenantID  string
	Grade     int
	BNCCCodes []string
	Title     string
	Body      string
	Kind      MaterialKind
}

// NewText valida e cria o rascunho com a contagem oficial de palavras.
func NewText(in TextInput, now time.Time) (*Text, error) {
	if strings.TrimSpace(in.ID) == "" || strings.TrimSpace(in.TenantID) == "" {
		return nil, lessonplan.Invalid("texto sem identificação", lessonplan.FieldError{Field: "id", Reason: "required"})
	}
	if in.Grade < 1 || in.Grade > 5 {
		return nil, lessonplan.Invalid("o módulo atende do 1º ao 5º ano", lessonplan.FieldError{Field: "grade", Reason: "out_of_range"})
	}
	kind := NormalizeKind(in.Kind)
	body, wordCount, err := materialBody(kind, in.Body)
	if err != nil {
		return nil, err
	}
	codes := compactCodes(in.BNCCCodes)
	if len(codes) == 0 {
		return nil, lessonplan.Invalid("informe ao menos um código BNCC", lessonplan.FieldError{Field: "bncc_codes", Reason: "required"})
	}
	if err := validateBNCCForGrade(in.Grade, codes); err != nil {
		return nil, err
	}
	return &Text{
		ID: in.ID, TenantID: in.TenantID, Grade: in.Grade,
		BNCCCodes: codes, Title: strings.TrimSpace(in.Title), Kind: kind,
		Status: TextDraft, Body: body, WordCount: wordCount, CreatedAt: now,
	}, nil
}

func materialBody(kind MaterialKind, raw string) (string, int, error) {
	if kind == MaterialWords {
		words, err := ParseWordList(raw)
		if err != nil {
			return "", 0, err
		}
		return strings.Join(words, "\n"), len(words), nil
	}
	body := strings.TrimSpace(raw)
	if body == "" {
		return "", 0, lessonplan.Invalid("o texto não pode ser vazio", lessonplan.FieldError{Field: "body", Reason: "required"})
	}
	return body, CountWords(body), nil
}

// ParseWordList separa palavras por linha, vírgula, ponto e vírgula ou espaço.
func ParseWordList(body string) ([]string, error) {
	fields := strings.FieldsFunc(body, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n' || r == '\r' || unicode.IsSpace(r)
	})
	out := make([]string, 0, len(fields))
	for _, w := range fields {
		w = strings.TrimSpace(w)
		if w == "" {
			continue
		}
		out = append(out, w)
	}
	if len(out) == 0 {
		return nil, lessonplan.Invalid("a lista de palavras não pode ser vazia", lessonplan.FieldError{Field: "words", Reason: "required"})
	}
	return out, nil
}

// FilterBNCCForGrade fica só com os códigos oficiais do ano, sem repetir.
func FilterBNCCForGrade(grade int, codes []string) []string {
	out := make([]string, 0, len(codes))
	seen := map[string]bool{}
	for _, code := range compactCodes(codes) {
		if seen[code] || !bnccAllowed(grade, code) {
			continue
		}
		seen[code] = true
		out = append(out, code)
	}
	return out
}

func validateBNCCForGrade(grade int, codes []string) error {
	for _, code := range codes {
		if !bnccAllowed(grade, code) {
			return lessonplan.Invalid("código BNCC fora do ano do texto", lessonplan.FieldError{Field: "bncc_codes", Reason: "out_of_range"})
		}
	}
	return nil
}

func bnccAllowed(grade int, code string) bool {
	switch grade {
	case 1:
		return code == "EF12LP01" || inRange(code, "EF01LP", 1, 8)
	case 2:
		return code == "EF12LP01" || inRange(code, "EF02LP", 1, 4)
	case 3, 4, 5:
		return inRange(code, "EF35LP", 1, 5)
	}
	return false
}

func inRange(code, prefix string, from, to int) bool {
	if len(code) != len(prefix)+2 || code[:len(prefix)] != prefix {
		return false
	}
	n := int(code[len(prefix)]-'0')*10 + int(code[len(prefix)+1]-'0')
	return n >= from && n <= to
}

func compactCodes(in []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, c := range in {
		c = strings.ToUpper(strings.TrimSpace(c))
		if c == "" || seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
	}
	return out
}

// CountWords é a contagem oficial: sequências de letras ou números.
func CountWords(body string) int {
	n := 0
	inWord := false
	for _, r := range body {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			if !inWord {
				n++
				inWord = true
			}
			continue
		}
		inWord = false
	}
	return n
}

// Revise troca o corpo do rascunho. Texto publicado gera nova versão no Publish.
func (t *Text) Revise(body string, bncc []string) error {
	normalized, wordCount, err := materialBody(NormalizeKind(t.Kind), body)
	if err != nil {
		return err
	}
	codes := compactCodes(bncc)
	if len(codes) == 0 {
		return lessonplan.Invalid("informe ao menos um código BNCC", lessonplan.FieldError{Field: "bncc_codes", Reason: "required"})
	}
	if err := validateBNCCForGrade(t.Grade, codes); err != nil {
		return err
	}
	t.Body = normalized
	t.WordCount = wordCount
	t.BNCCCodes = codes
	t.Status = TextDraft
	return nil
}

// Publish congela a versão atual com um text_version_id imutável.
func (t *Text) Publish(versionID string, now time.Time) (*TextVersion, error) {
	if strings.TrimSpace(versionID) == "" {
		return nil, lessonplan.Invalid("text_version_id é obrigatório", lessonplan.FieldError{Field: "text_version_id", Reason: "required"})
	}
	t.Version++
	t.Status = TextPublished
	t.CurrentVersionID = versionID
	return &TextVersion{
		TextVersionID: versionID, TextID: t.ID, TenantID: t.TenantID, Grade: t.Grade,
		BNCCCodes: append([]string{}, t.BNCCCodes...), Version: t.Version,
		Title: t.Title, Kind: NormalizeKind(t.Kind), Body: t.Body, WordCount: t.WordCount, PublishedAt: now,
	}, nil
}

// MutateBody recusa alteração de versão já publicada.
func (v *TextVersion) MutateBody(string) error {
	return lessonplan.Conflict("text_version_id publicado é imutável")
}
