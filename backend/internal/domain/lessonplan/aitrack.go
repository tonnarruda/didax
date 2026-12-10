package lessonplan

import (
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/aiquality"
)

// StartAITrack começa o acompanhamento de qualidade do plano gerado pela IA
// (F2-10): feature é a funcionalidade que gerou (plano_gerar, plano_anual,
// plano_sequencia), a mesma do custo.
func (p *Plan) StartAITrack(feature string, now time.Time) {
	p.AITrack = aiquality.New(feature, PlanUnits(p.Content), now)
}

// PlanUnits divide o plano nas unidades que o professor revisa, cada uma
// com a sua impressão: cada objetivo, o conteúdo programático, a
// metodologia, cada etapa do roteiro, cada atividade, cada critério de
// avaliação, a tarefa de casa e, no plano anual, cada unidade de cada
// período. Habilidades BNCC, recursos e anotações ficam de fora: são listas
// de apoio, não o texto que a IA escreveu para a aula.
func PlanUnits(c Content) []string {
	var out []string
	add := func(kind string, parts ...string) {
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		if strings.Join(parts, "") == "" {
			return
		}
		out = append(out, aiquality.Fingerprint(append([]string{kind}, parts...)...))
	}
	for _, o := range c.Objectives {
		add("objetivo", o)
	}
	add("conteudo", c.Syllabus)
	add("metodologia", c.Methodology)
	for _, s := range c.Stages {
		add("etapa", s.Name, strconv.Itoa(s.DurationMinutes), s.Description, s.TeacherScript, s.StudentAction)
	}
	for _, a := range c.Activities {
		add("atividade", a.Title, strconv.Itoa(a.DurationMinutes), a.Description)
	}
	for _, a := range c.Assessment {
		add("avaliacao", a)
	}
	add("tarefa", c.Homework)
	if c.Annual != nil {
		for _, per := range c.Annual.Periods {
			for _, u := range per.Units {
				add("unidade", per.Name, u.Title, strings.Join(u.Contents, "\x1e"), u.Methodology, strconv.Itoa(u.Lessons))
			}
		}
	}
	return out
}
