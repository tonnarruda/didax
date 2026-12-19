// Package bncc carrega o catálogo de habilidades da BNCC e permite busca
// filtrada por disciplina/série — usado pelo wizard de geração (FR-04).
package bncc

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Skill é uma habilidade (ou competência) do catálogo BNCC.
type Skill struct {
	Code          string `json:"code"`
	Stage         string `json:"stage,omitempty"`
	Description   string `json:"description"`
	SourcePage    int    `json:"source_page,omitempty"`
	Years         string `json:"years,omitempty"`
	YearsLabel    string `json:"years_label,omitempty"`
	Component     string `json:"component,omitempty"`
	ComponentName string `json:"component_name,omitempty"`
	Area          string `json:"area,omitempty"`
	AreaName      string `json:"area_name,omitempty"`
	AgeGroup      string `json:"age_group,omitempty"`
	Field         string `json:"field,omitempty"`
	FieldName     string `json:"field_name,omitempty"`
}

// Query filtra a busca do catálogo.
type Query struct {
	Q string // código ou palavra-chave (opcional se Subject+Grade preenchidos)
	// Stage é a etapa: EI, EF ou EM. Vazia, sai da série. Na Educação
	// Infantil a busca traz todos os objetivos da etapa, sem filtrar por
	// série nem disciplina: a BNCC do Infantil não tem nenhuma das duas.
	Stage   string
	Subject string // disciplina do wizard (ex.: Matemática)
	Grade   string // série do wizard (ex.: 4º ano, 1º ano EM)
	Limit   int
}

// Catalog é um índice em memória sobre bncc.json.
type Catalog struct {
	items  []Skill
	byCode map[string]Skill
}

// Load lê o JSON de habilidades do caminho informado.
func Load(path string) (*Catalog, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var items []Skill
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}
	return New(items), nil
}

// DefaultPaths são os caminhos de bncc.json a partir da raiz do backend ou do
// repositório.
var DefaultPaths = []string{"data/bncc.json", "backend/data/bncc.json"}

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
	return nil, "", fmt.Errorf("carregar bncc.json: %w", last)
}

// New monta o catálogo a partir das habilidades (útil em teste).
func New(items []Skill) *Catalog {
	by := make(map[string]Skill, len(items))
	for _, s := range items {
		by[NormalizeCode(s.Code)] = s
	}
	return &Catalog{items: items, byCode: by}
}

// NormalizeCode deixa só letras e números, em maiúsculas: "(ef05ma03)" e
// "EF05MA03 " viram "EF05MA03".
func NormalizeCode(code string) string {
	var b strings.Builder
	for _, r := range code {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToUpper(r))
		}
	}
	return b.String()
}

// Lookup busca a habilidade pelo código, tolerando caixa e pontuação.
func (c *Catalog) Lookup(code string) (Skill, bool) {
	if c == nil {
		return Skill{}, false
	}
	s, ok := c.byCode[NormalizeCode(code)]
	return s, ok
}

// SkillDescription implementa a checagem de BNCC do serviço de planos: devolve
// o código oficial e a descrição da habilidade, se ela existir.
func (c *Catalog) SkillDescription(code string) (string, string, bool) {
	s, ok := c.Lookup(code)
	return s.Code, s.Description, ok
}

// Items devolve todas as habilidades (para seed no banco).
func (c *Catalog) Items() []Skill {
	if c == nil {
		return nil
	}
	out := make([]Skill, len(c.items))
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

// Search devolve até Limit itens. Com Subject/Grade, restringe ao componente
// e à série. Com Q vazio e filtros preenchidos, lista habilidades daquele
// recorte (pré-carga do wizard).
func (c *Catalog) Search(q Query) []Skill {
	if c == nil {
		return nil
	}
	limit := q.Limit
	if limit <= 0 {
		limit = 20
	}
	needle := fold(strings.TrimSpace(q.Q))
	subject := fold(q.Subject)
	grade := strings.TrimSpace(q.Grade)

	if needle == "" && subject == "" && grade == "" && q.Stage == "" {
		return nil
	}
	sc := resolveScope(q.Stage, subject, grade)

	out := make([]Skill, 0, limit)
	for _, s := range c.items {
		if !sc.match(s) {
			continue
		}
		if needle != "" {
			if !strings.Contains(fold(s.Code), needle) && !strings.Contains(fold(s.Description), needle) {
				continue
			}
		}
		out = append(out, s)
		// No Infantil, junta tudo antes de cortar: o grupo da série vem
		// primeiro e pode estar no fim do catálogo.
		if len(out) >= limit && sc.group == "" {
			break
		}
	}
	sc.firstGroup(out)
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

// scope é o recorte do catálogo pedido pela busca.
type scope struct {
	stage   string // EI, EF, EM ou vazio (sem etapa: só a disciplina filtra)
	group   string // só no Infantil: grupo etário da série, que vem primeiro
	year    int
	gradeOK bool // série reconhecida (EF/EM com ano)
	comp    string
	subject string
}

// resolveScope monta o recorte. stage explícito vence a série; sem ele, a
// etapa sai da série ("Infantil 5" é Educação Infantil, não 5º ano).
func resolveScope(stage, subjectFolded, grade string) scope {
	st := lessonplan.SchoolStageOrInfer(lessonplan.SchoolStage(strings.ToUpper(strings.TrimSpace(stage))), grade)
	if st == lessonplan.SchoolStageInfantil {
		return scope{stage: "EI", group: lessonplan.InfantilAgeGroup(grade)}
	}
	gStage, year, ok := parseGrade(grade)
	switch st {
	case lessonplan.SchoolStageFundamental, lessonplan.SchoolStageMedio:
		gStage = string(st)
		// Médio sem ano é a etapa inteira; Fundamental sem ano filtra só
		// pela etapa (e pela disciplina, se houver).
		ok = year > 0 || st == lessonplan.SchoolStageMedio
	default:
		if !ok {
			gStage = ""
		}
	}
	return scope{stage: gStage, year: year, gradeOK: ok, comp: componentFor(subjectFolded, gStage), subject: subjectFolded}
}

// unknownSubject diz que a disciplina pedida não existe no catálogo. Na
// Educação Infantil a disciplina não conta.
func (sc scope) unknownSubject() bool {
	return sc.stage != "EI" && sc.subject != "" && sc.comp == ""
}

// firstGroup põe primeiro os objetivos do grupo etário da série (Infantil 5
// → EI03), mantendo a ordem do catálogo dentro de cada parte. Os outros
// grupos continuam na lista: a etapa inteira vale.
func (sc scope) firstGroup(items []Skill) {
	if sc.group == "" {
		return
	}
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].AgeGroup == sc.group && items[j].AgeGroup != sc.group
	})
}

func (sc scope) match(s Skill) bool {
	if sc.stage != "" && s.Stage != sc.stage {
		return false
	}
	return matchScope(s, sc.stage, sc.year, sc.gradeOK, sc.comp, sc.subject)
}

func matchScope(s Skill, stage string, year int, gradeOK bool, comp, subject string) bool {
	if subject != "" && comp != "" {
		switch s.Stage {
		case "EM":
			if !strings.EqualFold(s.Area, comp) {
				return false
			}
		case "EF":
			if !strings.EqualFold(s.Component, comp) {
				return false
			}
		default:
			return false
		}
	}
	if gradeOK {
		if stage == "EM" {
			return s.Stage == "EM"
		}
		if s.Stage != "EF" {
			return false
		}
		return yearsMatch(s.Years, year)
	}
	return true
}

// parseGrade interpreta o rótulo do wizard.
// "4º ano" → EF, 4 · "1º ano EM" → EM, 1.
func parseGrade(grade string) (stage string, year int, ok bool) {
	g := fold(grade)
	if g == "" {
		return "", 0, false
	}
	em := strings.Contains(g, " em") || strings.HasSuffix(g, "em") || strings.Contains(g, "medio") || strings.Contains(g, "médio")
	// Extrai o primeiro número.
	var num strings.Builder
	for _, r := range g {
		if r >= '0' && r <= '9' {
			num.WriteRune(r)
		} else if num.Len() > 0 {
			break
		}
	}
	if num.Len() == 0 {
		if em {
			return "EM", 0, true
		}
		return "", 0, false
	}
	y, err := strconv.Atoi(num.String())
	if err != nil || y < 1 || y > 9 {
		if em {
			return "EM", 0, true
		}
		return "", 0, false
	}
	if em {
		return "EM", y, true
	}
	return "EF", y, true
}

func componentFor(subjectFolded, stage string) string {
	if subjectFolded == "" {
		return ""
	}
	if stage == "EM" {
		if c, ok := emSubject[subjectFolded]; ok {
			return c
		}
	}
	if c, ok := efSubject[subjectFolded]; ok {
		return c
	}
	// Sem estágio definido: tenta EF, depois EM.
	if c, ok := efSubject[subjectFolded]; ok {
		return c
	}
	return emSubject[subjectFolded]
}

var efSubject = map[string]string{
	"matematica":        "MA",
	"portugues":         "LP",
	"lingua portuguesa": "LP",
	"historia":          "HI",
	"ciencias":          "CI",
	"geografia":         "GE",
	"ingles":            "LI",
	"lingua inglesa":    "LI",
	"arte":              "AR",
	"educacao fisica":   "EF",
	"biologia":          "CI",
	"ensino religioso":  "ER",
}

var emSubject = map[string]string{
	"matematica":        "MAT",
	"portugues":         "LP",
	"lingua portuguesa": "LP",
	"historia":          "CHS",
	"ciencias":          "CNT",
	"geografia":         "CHS",
	"ingles":            "LGG",
	"lingua inglesa":    "LGG",
	"arte":              "LGG",
	"educacao fisica":   "LGG",
	"biologia":          "CNT",
}

// yearsMatch verifica se o código de anos da BNCC cobre o ano pedido.
// "04" → só 4º; "15" → 1º ao 5º; "69" → 6º ao 9º; "12" → 1º e 2º.
// Códigos com zero à esquerda são ano único; os demais são faixas.
func yearsMatch(years string, year int) bool {
	years = strings.TrimSpace(years)
	if years == "" || year < 1 {
		return false
	}
	if years == pad2(year) {
		return true
	}
	if len(years) != 2 || years[0] == '0' {
		return false
	}
	a := int(years[0] - '0')
	b := int(years[1] - '0')
	if a < 1 || b < 1 {
		return false
	}
	if a > b {
		a, b = b, a
	}
	return year >= a && year <= b
}

func pad2(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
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
		}
		if unicode.IsSpace(r) {
			b.WriteByte(' ')
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
