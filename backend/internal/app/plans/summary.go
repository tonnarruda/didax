package plans

import (
	"context"
	"fmt"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// PlanSummary resume o plano para o Tuco (P3.4): o essencial para conversar
// sobre ele, sem mandar o plano inteiro. Quem não vê o plano recebe not_found.
func (s *Service) PlanSummary(ctx context.Context, actor lessonplan.Actor, planID string) (string, error) {
	p, err := s.load(ctx, actor, planID, lessonplan.CapView)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Título: %s\n", p.Info.Title)
	fmt.Fprintf(&b, "Disciplina: %s · Ano/série: %s", p.Info.Subject, p.Info.Grade)
	if p.Info.DurationMinutes > 0 {
		fmt.Fprintf(&b, " · Duração: %d min", p.Info.DurationMinutes)
	}
	b.WriteString("\n")
	if a := p.Adaptation; a != nil {
		fmt.Fprintf(&b, "Versão adaptada para %s.\n", lessonplan.AdaptationLabel(a.Action))
	}
	if q := p.Sequence; q != nil {
		fmt.Fprintf(&b, "Aula %d de %d da unidade \"%s\" do plano anual.\n", q.Position, q.Total, q.UnitTitle)
	}
	c := p.Content
	if p.Kind.OrLesson() == lessonplan.KindAnnual && c.Annual != nil {
		for _, per := range c.Annual.Periods {
			titles := make([]string, 0, len(per.Units))
			for _, u := range per.Units {
				titles = append(titles, fmt.Sprintf("%s (%d aulas)", u.Title, u.Lessons))
			}
			fmt.Fprintf(&b, "%s: %s\n", per.Name, strings.Join(titles, "; "))
		}
		return b.String(), nil
	}
	if len(c.Objectives) > 0 {
		b.WriteString("Objetivos:\n")
		for _, o := range c.Objectives {
			fmt.Fprintf(&b, "- %s\n", o)
		}
	}
	if len(c.Skills) > 0 {
		codes := make([]string, 0, len(c.Skills))
		for _, sk := range c.Skills {
			codes = append(codes, sk.Code)
		}
		fmt.Fprintf(&b, "Habilidades BNCC: %s\n", strings.Join(codes, ", "))
	}
	if c.Methodology != "" {
		fmt.Fprintf(&b, "Metodologia: %s\n", c.Methodology)
	}
	if len(c.Stages) > 0 {
		b.WriteString("Etapas:\n")
		for i, st := range c.Stages {
			fmt.Fprintf(&b, "%d. %s (%d min): %s", i+1, st.Name, st.DurationMinutes, st.Description)
			if st.TeacherScript != "" {
				fmt.Fprintf(&b, " | Professor: %s", st.TeacherScript)
			}
			b.WriteString("\n")
		}
	}
	if len(c.Assessment) > 0 {
		fmt.Fprintf(&b, "Avaliação: %s\n", strings.Join(c.Assessment, "; "))
	}
	if c.Homework != "" {
		fmt.Fprintf(&b, "Tarefa de casa: %s\n", c.Homework)
	}
	return b.String(), nil
}
