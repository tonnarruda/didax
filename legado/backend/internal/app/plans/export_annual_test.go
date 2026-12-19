package plans

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// FR-41: o plano anual exporta períodos, unidades, aulas e avaliação nos três
// formatos, sem os títulos de aula ("Desenvolvimento da aula").
func TestExportAnnualPlan(t *testing.T) {
	t.Parallel()
	p := &lessonplan.Plan{
		ID: "p", Kind: lessonplan.KindAnnual, Info: lessonplan.Info{Title: "Plano anual de Matemática", Subject: "Matemática", Grade: "5º ano"},
		Content: lessonplan.Content{
			Objectives: []string{"Dominar frações"},
			Annual: &lessonplan.Annual{PeriodKind: lessonplan.PeriodBimester, LessonsPerWeek: 3, Periods: []lessonplan.AnnualPeriod{{
				Name: "1º bimestre", Start: "2026-02-01", End: "2026-04-15", Assessment: []string{"Prova <escrita>"},
				Units: []lessonplan.AnnualUnit{{Title: "Frações", Contents: []string{"Equivalência"}, Lessons: 12,
					Skills: []lessonplan.BNCCRef{{Code: "EF05MA03"}}, Methodology: "Material concreto"}},
			}}},
		},
	}

	md := renderMarkdown(p, exportHead{})
	for _, want := range []string{"- **Organização:** 1 bimestre · 3 aulas por semana · 12 aulas previstas", "## 1º bimestre (de 01/02/2026 a 15/04/2026)",
		"### Frações (12 aulas)", "- Equivalência", "Habilidades BNCC: EF05MA03", "**Avaliação do período**"} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown sem %q:\n%s", want, md)
		}
	}
	if strings.Contains(md, "Desenvolvimento da aula") || strings.Contains(md, "Tempo previsto") {
		t.Errorf("markdown do anual com títulos de aula:\n%s", md)
	}

	h := renderHTML(p, exportHead{})
	if !strings.Contains(h, `<section class="period">`) || !strings.Contains(h, "Prova &lt;escrita&gt;") || !strings.Contains(h, "12 aulas") {
		t.Errorf("html do anual:\n%s", h)
	}

	raw, _ := json.Marshal(newExportDoc(p, exportHead{}))
	var doc map[string]any
	_ = json.Unmarshal(raw, &doc)
	annual := doc["content"].(map[string]any)["annual"].(map[string]any)
	if doc["kind"] != "anual" || annual["total_lessons"] != float64(12) {
		t.Errorf("json = kind %v annual %v", doc["kind"], annual)
	}
}
