// Package saeb carrega as matrizes de referência do Saeb alinhadas à BNCC
// (SPEC-022 B2, SA-01) e permite busca por disciplina e série.
//
// O Saeb avalia fins de ciclo: a matriz do 2º ano cobre o 1º e o 2º; a do 5º,
// do 3º ao 5º; a do 9º, do 6º ao 9º. Por isso a série da questão é levada ao
// ano da matriz (CycleGrade) antes de filtrar. Ensino Médio não tem matriz
// alinhada à BNCC publicada pelo Inep.
//
// Só Matemática tem código oficial do Inep (5N1.1). Nas demais áreas o código
// é do Didax, derivado da posição oficial na matriz (OfficialCode = false).
package saeb

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"unicode"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Matrix identifica a versão da matriz. Só existe uma hoje; o campo fica para
// que outra versão entre como dado, sem migração.
const Matrix = "saeb-bncc"

// Descriptor é uma habilidade (descritor) da matriz do Saeb.
type Descriptor struct {
	Code          string   `json:"code"`
	Matrix        string   `json:"matrix"`
	Grade         int      `json:"grade"`
	Area          string   `json:"area"`
	Component     string   `json:"component"`
	ComponentName string   `json:"component_name"`
	KnowledgeAxis string   `json:"knowledge_axis"`
	CognitiveAxis string   `json:"cognitive_axis,omitempty"`
	Description   string   `json:"description"`
	Examples      []string `json:"examples,omitempty"`
	OfficialCode  bool     `json:"official_code"`
	Source        string   `json:"source"`
	SourcePage    int      `json:"source_page,omitempty"`
}

// Query filtra a busca.
type Query struct {
	Q       string // código ou palavra-chave
	Subject string // disciplina do Didax (Matemática, Português, Ciências…)
	Grade   string // série do Didax (4º ano); vira o ano da matriz
	Limit   int
}

// Catalog é um índice em memória sobre saeb.json.
type Catalog struct {
	items  []Descriptor
	byCode map[string]Descriptor
}

// DefaultPaths são os caminhos de saeb.json a partir da raiz do backend ou do
// repositório.
var DefaultPaths = []string{"data/saeb.json", "backend/data/saeb.json"}

// Load lê o JSON de descritores do caminho informado.
func Load(path string) (*Catalog, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var items []Descriptor
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}
	return New(items), nil
}

// LoadFirst carrega o primeiro caminho que existir e devolve qual foi.
func LoadFirst(paths ...string) (*Catalog, string, error) {
	var last error
	for _, path := range paths {
		cat, err := Load(path)
		if err == nil {
			return cat, path, nil
		}
		last = err
	}
	return nil, "", fmt.Errorf("carregar saeb.json: %w", last)
}

// New monta o catálogo (útil em teste).
func New(items []Descriptor) *Catalog {
	by := make(map[string]Descriptor, len(items))
	for _, d := range items {
		by[NormalizeCode(d.Code)] = d
	}
	return &Catalog{items: items, byCode: by}
}

// NormalizeCode tira espaços e põe em maiúsculas. Ponto e hífen ficam: sem
// eles "5N1.11" e "5N11.1" seriam o mesmo código.
func NormalizeCode(code string) string {
	var b strings.Builder
	for _, r := range code {
		if unicode.IsSpace(r) {
			continue
		}
		b.WriteRune(unicode.ToUpper(r))
	}
	return b.String()
}

// Lookup busca o descritor pelo código, tolerando caixa e espaços.
func (c *Catalog) Lookup(code string) (Descriptor, bool) {
	if c == nil {
		return Descriptor{}, false
	}
	d, ok := c.byCode[NormalizeCode(code)]
	return d, ok
}

// SkillDescription implementa ports.SkillCatalog: a mesma checagem de código
// que a BNCC usa serve ao Saeb.
func (c *Catalog) SkillDescription(code string) (string, string, bool) {
	d, ok := c.Lookup(code)
	return d.Code, d.Description, ok
}

// Items devolve todos os descritores.
func (c *Catalog) Items() []Descriptor {
	if c == nil {
		return nil
	}
	out := make([]Descriptor, len(c.items))
	copy(out, c.items)
	return out
}

// Len devolve o tamanho do catálogo.
func (c *Catalog) Len() int {
	if c == nil {
		return 0
	}
	return len(c.items)
}

// Search devolve até Limit descritores. Sem nenhum filtro, nada volta.
// Disciplina ou série que o Saeb não avalia (Ensino Religioso, Ensino Médio)
// também não devolvem nada: o seletor não deve oferecer descritor ali.
func (c *Catalog) Search(q Query) []Descriptor {
	if c == nil {
		return nil
	}
	limit := q.Limit
	if limit <= 0 {
		limit = 20
	}
	needle := fold(strings.TrimSpace(q.Q))
	subject := strings.TrimSpace(q.Subject)
	grade := strings.TrimSpace(q.Grade)
	if needle == "" && subject == "" && grade == "" {
		return nil
	}
	var comps map[string]bool
	if subject != "" {
		comps = ComponentsFor(subject)
		if len(comps) == 0 {
			return nil
		}
	}
	year := 0
	if grade != "" {
		if year = CycleGrade(grade); year == 0 {
			return nil
		}
	}
	out := make([]Descriptor, 0, limit)
	for _, d := range c.items {
		if comps != nil && !comps[d.Component] {
			continue
		}
		if year != 0 && d.Grade != year {
			continue
		}
		if needle != "" && !strings.Contains(fold(d.Code), needle) &&
			!strings.Contains(fold(d.Description), needle) &&
			!strings.Contains(fold(d.KnowledgeAxis), needle) {
			continue
		}
		out = append(out, d)
		if len(out) >= limit {
			break
		}
	}
	return out
}

// CycleGrade leva a série do Didax ao ano da matriz do Saeb que a cobre:
// 1º e 2º → 2; 3º ao 5º → 5; 6º ao 9º → 9. Ensino Médio, Infantil ou série
// não reconhecida → 0.
func CycleGrade(grade string) int {
	if lessonplan.SchoolStageOf(grade) != lessonplan.SchoolStageFundamental {
		return 0
	}
	g := fold(grade)
	n := 0
	for _, r := range g {
		if r >= '0' && r <= '9' {
			n = n*10 + int(r-'0')
			continue
		}
		if n > 0 {
			break
		}
	}
	switch {
	case n >= 1 && n <= 2:
		return 2
	case n >= 3 && n <= 5:
		return 5
	case n >= 6 && n <= 9:
		return 9
	}
	return 0
}

// ComponentsFor devolve os componentes do Saeb que a disciplina do Didax
// cobre. História e Geografia caem em Ciências Humanas, que o Saeb avalia
// como uma área só.
func ComponentsFor(subject string) map[string]bool {
	switch fold(strings.TrimSpace(subject)) {
	case "matematica":
		return map[string]bool{"MT": true}
	case "portugues", "lingua portuguesa":
		return map[string]bool{"LP": true}
	case "arte", "artes":
		return map[string]bool{"AR": true}
	case "educacao fisica":
		return map[string]bool{"EF": true}
	case "ingles", "lingua inglesa":
		return map[string]bool{"LI": true}
	case "ciencias", "ciencias da natureza":
		return map[string]bool{"CN": true}
	case "historia", "geografia", "ciencias humanas":
		return map[string]bool{"CH": true}
	}
	return nil
}

func fold(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range strings.ToLower(s) {
		switch r {
		case 'á', 'à', 'â', 'ã':
			r = 'a'
		case 'é', 'ê':
			r = 'e'
		case 'í':
			r = 'i'
		case 'ó', 'ô', 'õ':
			r = 'o'
		case 'ú', 'ü':
			r = 'u'
		case 'ç':
			r = 'c'
		case 'º', 'ª':
			r = ' '
		}
		if unicode.IsSpace(r) {
			b.WriteByte(' ')
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// maxOptionExamples limita os exemplos que vão à IA em cada célula de
// Ciências da Natureza: o bastante para ela entender a célula sem encher o
// prompt.
const maxOptionExamples = 4

// SaebOptions implementa ports.SaebSearcher: os descritores do recorte, com
// alguns exemplos do Inep quando o descritor é uma célula da matriz (CN).
func (c *Catalog) SaebOptions(subject, grade string) []ports.SkillOption {
	found := c.Search(Query{Subject: subject, Grade: grade, Limit: 200})
	out := make([]ports.SkillOption, 0, len(found))
	for _, d := range found {
		desc := d.Description
		if len(d.Examples) > 0 {
			ex := d.Examples
			if len(ex) > maxOptionExamples {
				ex = ex[:maxOptionExamples]
			}
			desc += ". Exemplos: " + strings.Join(ex, " / ")
		}
		out = append(out, ports.SkillOption{Code: d.Code, Description: desc})
	}
	return out
}
