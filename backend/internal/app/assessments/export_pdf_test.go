package assessments

import (
	"os"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

func samplePDFAssessment(n int) *assessment.Assessment {
	value := &assessment.Assessment{Title: "Prova de Frações", Subject: "Matemática", Grade: "5º ano"}
	for i := 0; i < n; i++ {
		value.Items = append(value.Items,
			assessment.AssessmentItem{Prompt: "Quanto é 1/2 + 1/4? Explique como chegou à resposta, com um desenho se ajudar.", Type: question.TypeMCQ,
				Choices: []string{"1/4", "3/4", "1", "2/6"}, Answer: "3/4", Points: 2, SkillCodes: []string{"EF05MA03"}},
			assessment.AssessmentItem{Prompt: "Toda fração com numerador igual ao denominador vale 1.", Type: question.TypeTrueFalse, Answer: "true", Points: 1},
			assessment.AssessmentItem{Prompt: "Descreva uma situação do cotidiano em que você usa frações.", Type: question.TypeOpen, Answer: "Resposta pessoal", Points: 3},
		)
	}
	return value
}

func drawnText(lines []string) string { return strings.Join(lines, "\n") }

func TestPDFDaProvaComOpcoes(t *testing.T) {
	value := samplePDFAssessment(1)
	d := buildAssessmentPDF(value, ExportOptions{Format: ExportPDF, IncludeHeader: true, Layout: LayoutOneColumn, IncludePoints: true, IncludeSource: true})
	text := drawnText(d.Drawn())
	for _, want := range []string{"Prova de Frações", "Matemática · 5º ano", "Aluno(a):", "1. Quanto é 1/2 + 1/4?", "A) 1/4", "B) 3/4", "(2 pts)", "EF05MA03", "Verdadeiro", "3. Descreva"} {
		if !strings.Contains(text, want) {
			t.Fatalf("PDF sem %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "Gabarito") {
		t.Fatal("PDF sem gabarito pedido mostrou o gabarito")
	}
	if d.Pages() != 1 {
		t.Fatalf("páginas = %d, quero 1", d.Pages())
	}
	out, err := d.Bytes()
	if err != nil || !strings.HasPrefix(string(out), "%PDF-") {
		t.Fatalf("Bytes() = %.8q, %v", out, err)
	}
}

func TestPDFDaProvaSemOpcoesComGabarito(t *testing.T) {
	value := samplePDFAssessment(1)
	d := buildAssessmentPDF(value, ExportOptions{Format: ExportPDF, Layout: LayoutOneColumn, IncludeAnswerKey: true})
	text := drawnText(d.Drawn())
	for _, unwanted := range []string{"Aluno(a):", "pts)", "EF05MA03"} {
		if strings.Contains(text, unwanted) {
			t.Fatalf("PDF mostrou %q sem a opção", unwanted)
		}
	}
	if !strings.Contains(text, "Gabarito") || !strings.Contains(text, "2. Verdadeiro") || !strings.Contains(text, "1. 3/4") {
		t.Fatalf("gabarito incompleto:\n%s", text)
	}
	if d.Pages() != 2 {
		t.Fatalf("gabarito deve ir para página própria: páginas = %d", d.Pages())
	}
}

// Duas colunas ocupam menos páginas que uma, e prova longa pagina sem perder
// questão.
func TestPDFDaProvaColunasEPaginacao(t *testing.T) {
	value := samplePDFAssessment(10) // 30 questões
	one := buildAssessmentPDF(value, ExportOptions{Format: ExportPDF, Layout: LayoutOneColumn, IncludeHeader: true})
	two := buildAssessmentPDF(value, ExportOptions{Format: ExportPDF, Layout: LayoutTwoColumn, IncludeHeader: true})
	if one.Pages() < 3 || two.Pages() >= one.Pages() {
		t.Fatalf("páginas: uma coluna = %d, duas = %d", one.Pages(), two.Pages())
	}
	for _, d := range []interface{ Drawn() []string }{one, two} {
		if text := drawnText(d.Drawn()); !strings.Contains(text, "30. Descreva") {
			t.Fatal("última questão não saiu no PDF")
		}
	}
	if dir := os.Getenv("PDF_SAMPLES"); dir != "" {
		for name, d := range map[string]interface{ Bytes() ([]byte, error) }{"prova-1col.pdf": one, "prova-2col.pdf": two} {
			b, _ := d.Bytes()
			_ = os.WriteFile(dir+"/"+name, b, 0o644)
		}
		b, _ := buildAssessmentPDF(samplePDFAssessment(2), ExportOptions{Format: ExportPDF, Layout: LayoutOneColumn, IncludeHeader: true, IncludePoints: true, IncludeSource: true, IncludeAnswerKey: true}).Bytes()
		_ = os.WriteFile(dir+"/prova-completa.pdf", b, 0o644)
	}
}

func TestSlugSoASCII(t *testing.T) {
	for in, want := range map[string]string{"Prova de Frações": "prova-de-fracoes", "Avaliação 5º ano": "avaliacao-5-ano", "!!!": "prova"} {
		if got := slug(in); got != want {
			t.Errorf("slug(%q) = %q, quero %q", in, got, want)
		}
	}
}
