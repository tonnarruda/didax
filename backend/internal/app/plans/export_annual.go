package plans

import (
	"fmt"
	"html"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Exportação do plano anual (FR-41): a mesma estrutura do editor — um bloco
// por período, com as unidades, as aulas previstas e a avaliação.

type exportAnnual struct {
	PeriodKind     string               `json:"period_kind"`
	PeriodNumber   int                  `json:"period_number,omitempty"`
	LessonsPerWeek int                  `json:"lessons_per_week"`
	TotalLessons   int                  `json:"total_lessons"`
	Periods        []exportAnnualPeriod `json:"periods"`
}

type exportAnnualPeriod struct {
	Name       string             `json:"name"`
	Start      string             `json:"start,omitempty"`
	End        string             `json:"end,omitempty"`
	Units      []exportAnnualUnit `json:"units"`
	Assessment []string           `json:"assessment"`
}

type exportAnnualUnit struct {
	Title       string      `json:"title"`
	Contents    []string    `json:"contents"`
	Skills      []exportRef `json:"skills"`
	Lessons     int         `json:"lessons"`
	Methodology string      `json:"methodology,omitempty"`
}

func newExportAnnual(a *lessonplan.Annual) *exportAnnual {
	if a == nil {
		return nil
	}
	out := &exportAnnual{PeriodKind: string(a.PeriodKind), PeriodNumber: a.PeriodNumber, LessonsPerWeek: a.LessonsPerWeek, TotalLessons: a.TotalLessons(), Periods: []exportAnnualPeriod{}}
	for _, p := range a.Periods {
		ep := exportAnnualPeriod{Name: p.Name, Start: p.Start, End: p.End, Units: []exportAnnualUnit{}, Assessment: orEmpty(p.Assessment)}
		for _, u := range p.Units {
			ep.Units = append(ep.Units, exportAnnualUnit{
				Title: u.Title, Contents: orEmpty(u.Contents), Skills: toRefs(u.Skills), Lessons: u.Lessons, Methodology: u.Methodology,
			})
		}
		out.Periods = append(out.Periods, ep)
	}
	return out
}

// brDate converte AAAA-MM-DD em DD/MM/AAAA; outro formato passa como veio.
func brDate(iso string) string {
	if len(iso) != 10 || iso[4] != '-' || iso[7] != '-' {
		return iso
	}
	return iso[8:10] + "/" + iso[5:7] + "/" + iso[0:4]
}

func periodRange(p lessonplan.AnnualPeriod) string {
	if p.Start == "" || p.End == "" {
		return ""
	}
	return fmt.Sprintf("de %s a %s", brDate(p.Start), brDate(p.End))
}

func annualSummary(a *lessonplan.Annual) string {
	s := fmt.Sprintf("%d %s", len(a.Periods), a.PeriodKind.Label())
	if len(a.Periods) != 1 {
		s += "s"
	}
	if a.IsSinglePeriod() {
		s = lessonplan.DefaultPeriodName(a.PeriodKind, a.PeriodNumber)
	}
	if a.LessonsPerWeek > 0 {
		s += fmt.Sprintf(" · %d aulas por semana", a.LessonsPerWeek)
	}
	if t := a.TotalLessons(); t > 0 {
		s += fmt.Sprintf(" · %d aulas previstas", t)
	}
	return s
}

func lessonsLabel(n int) string {
	if n == 1 {
		return "1 aula"
	}
	return fmt.Sprintf("%d aulas", n)
}

func mdAnnual(b *strings.Builder, a *lessonplan.Annual) {
	if a == nil {
		return
	}
	mdField(b, "Organização", annualSummary(a))
	b.WriteString("\n")
	for _, p := range a.Periods {
		if r := periodRange(p); r != "" {
			fmt.Fprintf(b, "## %s (%s)\n\n", p.Name, r)
		} else {
			fmt.Fprintf(b, "## %s\n\n", p.Name)
		}
		for _, u := range p.Units {
			if u.Lessons > 0 {
				fmt.Fprintf(b, "### %s (%s)\n\n", u.Title, lessonsLabel(u.Lessons))
			} else {
				fmt.Fprintf(b, "### %s\n\n", u.Title)
			}
			for _, c := range u.Contents {
				fmt.Fprintf(b, "- %s\n", c)
			}
			if len(u.Contents) > 0 {
				b.WriteString("\n")
			}
			if len(u.Skills) > 0 {
				codes := make([]string, 0, len(u.Skills))
				for _, s := range u.Skills {
					codes = append(codes, s.Code)
				}
				fmt.Fprintf(b, "Habilidades BNCC: %s\n\n", strings.Join(codes, ", "))
			}
			if u.Methodology != "" {
				fmt.Fprintf(b, "Metodologia: %s\n\n", normalizeNewlines(u.Methodology))
			}
		}
		if len(p.Assessment) > 0 {
			b.WriteString("**Avaliação do período**\n\n")
			for _, x := range p.Assessment {
				fmt.Fprintf(b, "- %s\n", x)
			}
			b.WriteString("\n")
		}
	}
}

func htmlAnnual(b *strings.Builder, a *lessonplan.Annual) {
	if a == nil {
		return
	}
	esc := html.EscapeString
	for _, p := range a.Periods {
		b.WriteString(`<section class="period">` + "\n")
		fmt.Fprintf(b, "<h2>%s", esc(p.Name))
		if r := periodRange(p); r != "" {
			fmt.Fprintf(b, ` <span class="dur">%s</span>`, esc(r))
		}
		b.WriteString("</h2>\n")
		for _, u := range p.Units {
			b.WriteString(`<article class="stage">` + "\n")
			fmt.Fprintf(b, "<h3>%s", esc(u.Title))
			if u.Lessons > 0 {
				fmt.Fprintf(b, ` <span class="dur">%s</span>`, esc(lessonsLabel(u.Lessons)))
			}
			b.WriteString("</h3>\n")
			if len(u.Contents) > 0 {
				b.WriteString("<ul>\n")
				for _, c := range u.Contents {
					b.WriteString("<li>" + esc(c) + "</li>\n")
				}
				b.WriteString("</ul>\n")
			}
			if len(u.Skills) > 0 {
				codes := make([]string, 0, len(u.Skills))
				for _, s := range u.Skills {
					codes = append(codes, esc(s.Code))
				}
				b.WriteString("<p><strong>Habilidades BNCC:</strong> " + strings.Join(codes, ", ") + "</p>\n")
			}
			if u.Methodology != "" {
				b.WriteString("<p><strong>Metodologia:</strong> " + htmlInlineBreaks(u.Methodology) + "</p>\n")
			}
			b.WriteString("</article>\n")
		}
		if len(p.Assessment) > 0 {
			b.WriteString("<h3>Avaliação do período</h3>\n<ul>\n")
			for _, x := range p.Assessment {
				b.WriteString("<li>" + esc(x) + "</li>\n")
			}
			b.WriteString("</ul>\n")
		}
		b.WriteString("</section>\n")
	}
}
