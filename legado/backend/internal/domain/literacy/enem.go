package literacy

import (
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Redação ENEM (SPEC-023 Fase 2): banco de temas, trilha por série e
// recomendações por competência.

// Topic é um tema do banco (PRD §7.8). TenantID vazio = tema DIDAX.
type Topic struct {
	ID              string
	TenantID        string
	Theme           string
	Context         string
	Area            string
	Grades          []Grade
	MotivatingTexts []MotivatingText
	Source          string
	Year            int
	Difficulty      string // facil, media, dificil
	SkillCodes      []string
	Provisional     bool
	CreatedBy       string
	CreatedAt       time.Time
}

// TopicInput é o que a escola informa ao criar um tema.
type TopicInput struct {
	Theme           string
	Context         string
	Area            string
	Grades          []Grade
	MotivatingTexts []MotivatingText
	Source          string
	Difficulty      string
}

// NewTopic cria um tema da escola.
func NewTopic(id, tenantID, by string, in TopicInput, now time.Time) (*Topic, error) {
	t := &Topic{ID: id, TenantID: tenantID, Theme: strings.TrimSpace(in.Theme), Context: strings.TrimSpace(in.Context),
		Area: strings.TrimSpace(in.Area), Grades: in.Grades, MotivatingTexts: in.MotivatingTexts, Source: strings.TrimSpace(in.Source),
		Year: now.Year(), Difficulty: in.Difficulty, CreatedBy: by, CreatedAt: now}
	var fields []lessonplan.FieldError
	if t.Theme == "" {
		fields = append(fields, lessonplan.FieldError{Field: "theme", Reason: "required"})
	}
	if len(t.Grades) == 0 {
		t.Grades = []Grade{"EF9", "EM1", "EM2", "EM3"}
	}
	for _, g := range t.Grades {
		if EnemModeFor(g) == "" {
			fields = append(fields, lessonplan.FieldError{Field: "grades", Reason: "invalid"})
		}
	}
	switch t.Difficulty {
	case "", "facil", "media", "dificil":
	default:
		fields = append(fields, lessonplan.FieldError{Field: "difficulty", Reason: "invalid"})
	}
	if len(t.MotivatingTexts) > MaxMotivatingTexts {
		fields = append(fields, lessonplan.FieldError{Field: "motivating_texts", Reason: "too_many"})
	}
	if len(fields) > 0 {
		return nil, lessonplan.Invalid("tema inválido", fields...)
	}
	return t, nil
}

// Global diz se o tema é DIDAX.
func (t *Topic) Global() bool { return t.TenantID == "" }

// FitsGrade diz se o tema serve para a série.
func (t *Topic) FitsGrade(g Grade) bool {
	for _, x := range t.Grades {
		if x == g {
			return true
		}
	}
	return false
}

// ToPrompt monta a proposta em rascunho a partir do tema ("Usar tema").
func (t *Topic) ToPrompt(grade Grade, rubricID string) PromptInput {
	texts := append([]MotivatingText(nil), t.MotivatingTexts...)
	instr := "A partir da leitura dos textos motivadores e com base nos conhecimentos construídos ao longo de sua formação, " +
		"redija texto dissertativo-argumentativo em modalidade escrita formal da língua portuguesa sobre o tema \"" + t.Theme +
		"\", apresentando proposta de intervenção que respeite os direitos humanos. Selecione, organize e relacione, de forma " +
		"coerente e coesa, argumentos e fatos para defesa de seu ponto de vista."
	if grade == "EF9" {
		instr = "Leia os textos de apoio e escreva um texto dissertativo-argumentativo sobre o tema \"" + t.Theme + "\". " +
			"Apresente o seu ponto de vista, defenda-o com argumentos e termine propondo uma solução para o problema."
	}
	return PromptInput{Title: t.Theme, Theme: t.Theme, Description: t.Context, Grade: grade, Genre: GenreDissertativoArg,
		Instructions: instr, MinWords: 250, MaxWords: 450, SkillCodes: append([]string(nil), t.SkillCodes...),
		RubricID: rubricID, MotivatingTexts: texts}
}

// EnemFocus é o foco de cada série na trilha (PRD §7.2, RF-014).
var EnemFocus = map[Grade][]string{
	"EF9": {"Compreensão de temas sociais", "Identificação de problemas", "Construção de ponto de vista", "Introdução e tese",
		"Desenvolvimento de argumentos", "Organização de parágrafos e conclusão", "Introdução às cinco competências"},
	"EM1": {"Interpretação da proposta", "Tese", "Argumentação", "Estrutura", "Coesão", "Repertório sociocultural", "Proposta de intervenção inicial"},
	"EM2": {"Repertório produtivo", "Argumentação aprofundada", "Seleção de informações", "Articulação de argumentos", "Coesão avançada",
		"Proposta de intervenção", "Revisão e simulados"},
	"EM3": {"Simulados completos", "Temas sociais", "Produção no tempo de prova", "Avaliação por competência", "Gestão do tempo",
		"Análise de desempenho", "Plano de melhoria"},
}

// EnemPoint é uma correção ENEM publicada, para a evolução (RF-021).
type EnemPoint struct {
	ResultID    string
	ActivityID  string
	Title       string
	Total       int
	Competency  map[string]int // c1..c5 → pontos
	Levels      map[string]string
	PublishedAt time.Time
}

// Recommendation é uma recomendação por competência (PRD §8.3, RF-022):
// habilidade, evidência, justificativa, atividade e objetivo.
type Recommendation struct {
	Competency    string
	Skill         string
	Evidence      string
	Justification string
	Activity      string
	Goal          string
}

type recTemplate struct{ skill, activity, goal string }

// recCatalog: o que propor quando a competência está fraca (média até 120).
var recCatalog = map[string]recTemplate{
	"c1": {"Domínio da norma padrão", "Revise a última redação marcando concordância, acentuação e pontuação; reescreva os três períodos com mais desvios.", "Reduzir os desvios gramaticais e de convenções da escrita."},
	"c2": {"Compreensão do tema e repertório", "Antes de escrever, reescreva o tema com suas palavras e liste dois repertórios (lei, dado oficial, obra, conceito) que se ligam a ele.", "Desenvolver o tema sem tangenciar e com repertório pertinente e produtivo."},
	"c3": {"Projeto de texto e argumentação", "Monte um esquema antes da redação: tese, dois argumentos com justificativa e a conclusão. Confira se cada parágrafo defende a tese.", "Organizar argumentos consistentes em defesa de um ponto de vista."},
	"c4": {"Coesão e articulação", "Liste os conectivos usados na última redação e substitua os repetidos; garanta um elemento de ligação entre cada parágrafo.", "Articular períodos e parágrafos com recursos coesivos variados."},
	"c5": {"Proposta de intervenção", "Reescreva a conclusão com os cinco elementos: ação, agente, meio ou modo, efeito e um detalhamento.", "Elaborar proposta de intervenção completa e articulada à discussão."},
}

// Recommend devolve até duas recomendações para as competências mais fracas
// nas últimas correções (até três), só se a média ficou em 120 ou menos.
func Recommend(points []EnemPoint, names map[string]string) []Recommendation {
	if len(points) == 0 {
		return []Recommendation{}
	}
	last := points
	if len(last) > 3 {
		last = last[len(last)-3:]
	}
	type avg struct {
		key string
		v   float64
	}
	var avgs []avg
	for _, k := range []string{"c1", "c2", "c3", "c4", "c5"} {
		sum := 0
		for _, p := range last {
			sum += p.Competency[k]
		}
		avgs = append(avgs, avg{k, float64(sum) / float64(len(last))})
	}
	sort.SliceStable(avgs, func(i, j int) bool { return avgs[i].v < avgs[j].v })
	out := []Recommendation{}
	for _, a := range avgs {
		if len(out) == 2 || a.v > 120 {
			break
		}
		t := recCatalog[a.key]
		name := names[a.key]
		if name == "" {
			name = strings.ToUpper(a.key)
		}
		out = append(out, Recommendation{Competency: a.key, Skill: t.skill,
			Evidence:      "Média de " + itoa(int(a.v+0.5)) + " pontos em " + name + " nas " + itoa(len(last)) + " últimas redações corrigidas.",
			Justification: name + " é a competência com menor pontuação recente.", Activity: t.activity, Goal: t.goal})
	}
	return out
}

// Matches diz se o tema casa com a busca livre, sem acento nem caixa.
func (t *Topic) Matches(query string) bool {
	q := fold(query)
	return q == "" || strings.Contains(fold(t.Theme), q) || strings.Contains(fold(t.Context), q) || strings.Contains(fold(t.Area), q)
}

// WeakestCompetencies são as competências com menos pontos na redação, na ordem da
// matriz (empates entram todas). Vazio quando todas têm os mesmos pontos: não há
// competência mais fraca a apontar.
func WeakestCompetencies(p EnemPoint) []string {
	keys := []string{}
	min, max, seen := 0, 0, 0
	for _, k := range []string{"c1", "c2", "c3", "c4", "c5"} {
		v, ok := p.Competency[k]
		if !ok {
			continue
		}
		if seen == 0 || v < min {
			min = v
		}
		if seen == 0 || v > max {
			max = v
		}
		seen++
	}
	if seen == 0 || min == max {
		return keys
	}
	for _, k := range []string{"c1", "c2", "c3", "c4", "c5"} {
		if v, ok := p.Competency[k]; ok && v == min {
			keys = append(keys, k)
		}
	}
	return keys
}
