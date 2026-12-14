package plans

import (
	"os"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func pdfSamplePlan(stages int) *lessonplan.Plan {
	p := &lessonplan.Plan{Info: lessonplan.Info{Title: "Frações no cotidiano", Subject: "Matemática", Grade: "5º ano", DurationMinutes: 50}}
	p.Content = lessonplan.Content{
		Objectives:  []string{"Comparar frações com o mesmo denominador", "Resolver problemas com metades e quartos"},
		Skills:      []lessonplan.BNCCRef{{Code: "EF05MA03", Description: "Identificar e representar frações"}},
		Syllabus:    "Frações equivalentes.\n\nComparação de frações.",
		Methodology: "Aula expositiva dialogada com material concreto.",
		Resources:   []string{"Folhas coloridas", "Tesoura"},
		Assessment:  []string{"Participação", "Lista corrigida"},
		Activities:  []lessonplan.Activity{{Title: "Dobradura", DurationMinutes: 10, Description: "Dobrar a folha em partes iguais"}},
		Homework:    "Lista 3, exercícios 1 a 5.",
		Notes:       "Separar o material antes da aula.",
	}
	for i := 0; i < stages; i++ {
		p.Content.Stages = append(p.Content.Stages, lessonplan.Stage{
			Name: "Etapa da pizza", DurationMinutes: 10,
			Description:   strings.Repeat("Os alunos dividem a pizza em partes iguais e registram a fração no caderno. ", 4),
			TeacherScript: "Pergunte: se eu comer 2 de 8 pedaços, que fração comi?",
			StudentAction: "Respondem e desenham.", Skills: []string{"EF05MA03"},
		})
	}
	return p
}

func TestPDFDoPlanoDeAula(t *testing.T) {
	d := buildPlanPDF(pdfSamplePlan(2), exportHead{})
	text := strings.Join(d.Drawn(), "\n")
	for _, want := range []string{
		"Frações no cotidiano", "Disciplina: Matemática", "Tempo previsto: 50 minutos",
		"Objetivos", "• Comparar frações", "EF05MA03 — Identificar", "Conteúdo programático", "Metodologia",
		"Desenvolvimento da aula", "Etapa da pizza  ·  10 min", "Professor: Pergunte", "Alunos: Respondem",
		"Recursos", "Avaliação", "Atividades", "Dobradura (10 min) — Dobrar", "Tarefa de casa", "Observações",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("PDF sem %q\n%s", want, text)
		}
	}
	// Ordem das seções igual à do HTML.
	order := []string{"Objetivos", "Habilidades BNCC", "Conteúdo programático", "Desenvolvimento da aula", "Recursos", "Atividades", "Tarefa de casa"}
	last := -1
	for _, h := range order {
		i := strings.Index(text, h)
		if i < last {
			t.Fatalf("seção %q fora de ordem", h)
		}
		last = i
	}
	long := buildPlanPDF(pdfSamplePlan(20), exportHead{})
	if long.Pages() < 3 || !strings.Contains(strings.Join(long.Drawn(), "\n"), "Observações") {
		t.Fatalf("plano longo: %d páginas", long.Pages())
	}
	if dir := os.Getenv("PDF_SAMPLES"); dir != "" {
		b, _ := buildPlanPDF(pdfSamplePlan(4), exportHead{}).Bytes()
		_ = os.WriteFile(dir+"/plano.pdf", b, 0o644)
		b, _ = buildPlanPDF(pdfSampleAnnual(), exportHead{}).Bytes()
		_ = os.WriteFile(dir+"/plano-anual.pdf", b, 0o644)
	}
}

func pdfSampleAnnual() *lessonplan.Plan {
	p := &lessonplan.Plan{Kind: lessonplan.KindAnnual, Info: lessonplan.Info{Title: "Matemática 5º ano · 2027", Subject: "Matemática", Grade: "5º ano"}}
	p.Content.Annual = &lessonplan.Annual{PeriodKind: lessonplan.PeriodKind("bimestre"), Periods: []lessonplan.AnnualPeriod{{
		Name: "1º bimestre", Start: "2027-02-01", End: "2027-04-15",
		Units:      []lessonplan.AnnualUnit{{Title: "Frações", Lessons: 8, Contents: []string{"Metades", "Quartos"}, Skills: []lessonplan.BNCCRef{{Code: "EF05MA03"}}, Methodology: "Material concreto"}},
		Assessment: []string{"Prova bimestral"},
	}}}
	return p
}

func TestPDFDoPlanoAnual(t *testing.T) {
	text := strings.Join(buildPlanPDF(pdfSampleAnnual(), exportHead{}).Drawn(), "\n")
	for _, want := range []string{"1º bimestre", "Frações  ·  8 aulas", "• Metades", "Habilidades BNCC: EF05MA03", "Metodologia: Material concreto", "Avaliação do período", "• Prova bimestral"} {
		if !strings.Contains(text, want) {
			t.Fatalf("PDF anual sem %q\n%s", want, text)
		}
	}
}

func TestPDFIdentificaAEscola(t *testing.T) {
	text := strings.Join(buildPlanPDF(pdfSamplePlan(1), exportHead{School: "Colégio Sol"}).Drawn(), "\n")
	title, school, subject := strings.Index(text, "Frações no cotidiano"), strings.Index(text, "Escola: Colégio Sol"), strings.Index(text, "Disciplina: Matemática")
	if school < title || school > subject {
		t.Fatalf("PDF sem a escola no quadro, antes da disciplina\n%s", text)
	}
	if strings.Contains(strings.Join(buildPlanPDF(pdfSamplePlan(1), exportHead{}).Drawn(), "\n"), "Colégio") {
		t.Fatal("PDF sem escola desenhou uma escola")
	}
}

func TestPDFMostraATurmaDepoisDaEscola(t *testing.T) {
	text := strings.Join(buildPlanPDF(pdfSamplePlan(1), exportHead{School: "Colégio Sol", Classes: []string{"5º A", "5º B"}}).Drawn(), "\n")
	school, class, subject := strings.Index(text, "Escola: Colégio Sol"), strings.Index(text, "Turmas: 5º A, 5º B"), strings.Index(text, "Disciplina:")
	if school < 0 || class < school || class > subject {
		t.Fatalf("PDF sem as turmas entre escola e disciplina\n%s", text)
	}
}
