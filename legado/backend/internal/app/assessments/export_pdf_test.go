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
	for _, want := range []string{"Prova de Frações", "Matemática · 5º ano", "Aluno(a):", "1. Quanto é 1/2 + 1/4?", "A) 1/4", "B) 3/4", "2 pontos", "Habilidade BNCC: EF05MA03", "Verdadeiro", "3. Descreva"} {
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
	for _, unwanted := range []string{"Aluno(a):", "pontos", "EF05MA03"} {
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

// Caderno do aluno: cabeçalho preenchido, instruções de onde responder,
// questões na ordem do aluno e a discursiva apontando para o quadro dela.
func TestPDFDoCadernoNaOrdemDoAluno(t *testing.T) {
	value := samplePDFAssessment(1) // 1: MCQ, 2: V/F, 3: discursiva
	d := buildAssessmentPDF(value, ExportOptions{
		Format: ExportPDF, Layout: LayoutOneColumn, IncludeHeader: true, IncludePoints: true, Booklet: true,
		SchoolName: "Escola Demo", StudentName: "Ana Beatriz", ClassName: "6º ano A", Order: []int{2, 0, 1},
	})
	text := drawnText(d.Drawn())
	for _, want := range []string{
		"Escola Demo", "Aluno(a): Ana Beatriz", "Turma: 6º ano A", "Como responder",
		"folha de respostas com QR", "página Respostas discursivas", "A ordem das questões deste caderno é só sua",
		"1. Descreva uma situação", "Responda no quadro da questão 1", "2. Quanto é 1/2 + 1/4?", "3. Toda fração",
		"3 questões · 6 pontos",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("caderno sem %q\n%s", want, text)
		}
	}
	// Falsificação: a ordem original não pode aparecer (questão 1 = MCQ).
	if strings.Contains(text, "1. Quanto é") {
		t.Fatalf("caderno embaralhado saiu na ordem da prova\n%s", text)
	}
}

// Ordem inválida (repetida ou de outro tamanho) cai na ordem da prova, sem
// perder nem repetir questão; prova sem caderno não leva instruções e a
// discursiva ganha linhas.
func TestPDFOrdemInvalidaEProvaSemIdentificacao(t *testing.T) {
	value := samplePDFAssessment(1)
	for _, order := range [][]int{{0, 0, 1}, {1, 0}, {0, 1, 9}} {
		text := drawnText(buildAssessmentPDF(value, ExportOptions{Format: ExportPDF, Layout: LayoutOneColumn, Order: order}).Drawn())
		if !strings.Contains(text, "1. Quanto é") || !strings.Contains(text, "3. Descreva") {
			t.Fatalf("ordem %v não caiu na ordem da prova\n%s", order, text)
		}
	}
	text := drawnText(buildAssessmentPDF(value, ExportOptions{Format: ExportPDF, Layout: LayoutOneColumn, IncludeHeader: true}).Drawn())
	if strings.Contains(text, "Como responder") || strings.Contains(text, "Responda no quadro") {
		t.Fatalf("prova sem caderno mostrou instruções do caderno\n%s", text)
	}
	if !strings.Contains(text, "Aluno(a): ____") {
		t.Fatalf("prova sem identificação deveria ter a linha do nome\n%s", text)
	}
}

func TestPointsText(t *testing.T) {
	for in, want := range map[float64]string{1: "1 ponto", 1.5: "1,5 pontos", 2: "2 pontos", 0.25: "0,25 pontos"} {
		if got := pointsText(in); got != want {
			t.Errorf("pointsText(%v) = %q, quero %q", in, got, want)
		}
	}
}
