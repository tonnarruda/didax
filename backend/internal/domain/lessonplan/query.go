package lessonplan

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"
)

// Limites de paginação — FR-21.
const (
	DefaultLimit = 20
	MaxLimit     = 100
)

// Query são os filtros de listagem — FR-19 a FR-21.
type Query struct {
	Subject      string
	Grade        string
	ClassID      string
	Year         int
	Statuses     []Status
	Origin       Origin
	Kind         Kind // FR-46: aula ou anual; vazio lista os dois
	FavoriteOnly bool
	SharedOnly   bool
	// AwaitingReview restringe à fila de aprovação: rascunhos enviados para
	// revisão e ainda não devolvidos nem aprovados.
	AwaitingReview bool
	// Returned restringe aos rascunhos do próprio ator que a coordenação
	// devolveu e que ele ainda não reenviou.
	Returned bool
	Text     string
	Limit    int
	Cursor   *Cursor
}

// Normalize apara os campos e aplica os padrões.
//
// Sem status explícito, a listagem esconde lixeira e arquivados: são estados que
// o professor tirou da frente de propósito.
func (q Query) Normalize() Query {
	out := q
	out.Subject = strings.TrimSpace(q.Subject)
	out.Grade = strings.TrimSpace(q.Grade)
	out.ClassID = strings.TrimSpace(q.ClassID)
	out.Text = strings.TrimSpace(q.Text)

	if len(out.Statuses) == 0 {
		out.Statuses = []Status{StatusDraft, StatusPublished}
	}
	if out.Limit <= 0 {
		out.Limit = DefaultLimit
	}
	if out.Limit > MaxLimit {
		out.Limit = MaxLimit
	}
	return out
}

// Validate verifica os filtros.
func (q Query) Validate() error {
	var v validation
	for n, s := range q.Statuses {
		if !s.Valid() {
			v.add(indexed("status", n), "invalid")
		}
	}
	if q.Origin != "" && !q.Origin.Valid() {
		v.add("origin", "invalid")
	}
	if q.Kind != "" && !q.Kind.Valid() {
		v.add("kind", "invalid")
	}
	if q.Year != 0 && (q.Year < 1900 || q.Year > 2200) {
		v.add("year", "out_of_range")
	}
	v.require(len([]rune(q.Text)) <= maxTitleLen, "q", "too_long")
	v.require(q.Limit >= 1 && q.Limit <= MaxLimit, "limit", "out_of_range")
	return v.result("filtros inválidos")
}

// SearchTokens converte o texto de busca nos termos que devem casar em
// search_terms — FR-20.
//
// Um termo que se pareça com código BNCC (letras seguidas de dígitos, como
// EF09HI03) é procurado em maiúsculas e sem tokenização, porque é assim que ele
// foi materializado. O resto é tokenizado como prosa.
func (q Query) SearchTokens() []string {
	if q.Text == "" {
		return nil
	}
	raw := strings.FieldsFunc(q.Text, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\n' || r == ','
	})

	seen := map[string]struct{}{}
	var out []string
	push := func(t string) {
		if t == "" {
			return
		}
		if _, dup := seen[t]; dup {
			return
		}
		seen[t] = struct{}{}
		out = append(out, t)
	}

	for _, w := range raw {
		if looksLikeBNCCCode(w) {
			push(strings.ToUpper(w))
			continue
		}
		for _, tok := range tokenize(w) {
			push(tok)
		}
	}
	return out
}

// looksLikeBNCCCode reconhece códigos no formato da BNCC: pelo menos duas letras
// e pelo menos dois dígitos, sem espaço (EF09HI03, EM13MAT302).
func looksLikeBNCCCode(s string) bool {
	letters, digits := 0, 0
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z'):
			letters++
		default:
			return false
		}
	}
	return letters >= 2 && digits >= 2
}

// Cursor é a posição de paginação. Empata por ID para que a ordenação seja
// total: dois planos salvos no mesmo instante não se perdem entre páginas.
type Cursor struct {
	UpdatedAt time.Time `json:"u"`
	ID        string    `json:"i"`
}

// Encode serializa o cursor de forma opaca ao cliente.
func (c Cursor) Encode() string {
	b, err := json.Marshal(c)
	if err != nil {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// DecodeCursor lê um cursor recebido do cliente.
func DecodeCursor(s string) (*Cursor, error) {
	if s == "" {
		return nil, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, Invalid("cursor inválido", FieldError{Field: "cursor", Reason: "malformed"})
	}
	var c Cursor
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, Invalid("cursor inválido", FieldError{Field: "cursor", Reason: "malformed"})
	}
	if c.ID == "" || c.UpdatedAt.IsZero() {
		return nil, Invalid("cursor inválido", FieldError{Field: "cursor", Reason: "incomplete"})
	}
	return &c, nil
}

// Page é o resultado paginado da listagem.
type Page struct {
	Items      []*Plan
	Total      int64
	NextCursor string
}
