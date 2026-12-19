package materials

import (
	"os"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/material"
)

func pdfSampleSlides(theme material.Theme) *material.Material {
	return &material.Material{ID: "mat_1", Title: "Frações", Type: material.TypeSlides, Theme: theme, Slides: []material.Slide{
		{Layout: material.LayoutCover, Title: "Frações no cotidiano", Bullets: []string{"5º ano · Matemática"}, Notes: "fala secreta da capa"},
		{Layout: material.LayoutBullets, Kicker: "Revisão", Title: "O que é fração", Bullets: []string{"Parte de um todo", "Numerador e denominador"}},
		{Layout: material.LayoutCards, Title: "Três passos", Items: []material.SlideItem{{Label: "Dividir", Text: "Em partes iguais"}, {Label: "Contar", Text: "Quantas partes"}, {Label: "Escrever", Text: "A fração"}}},
		{Layout: material.LayoutCompare, Title: "Metade x quarto", Items: []material.SlideItem{{Label: "1/2", Text: "Duas partes"}, {Label: "1/4", Text: "Quatro partes"}}},
		{Layout: material.LayoutQuote, Title: "Para pensar", Quote: "A matemática é a música da razão.", Source: "J. J. Sylvester"},
		{Layout: material.LayoutQuiz, Title: "Quanto é 1/2 de 8?", Bullets: []string{"2", "4", "6"}, Answer: 2},
		{Layout: material.LayoutBullets, Title: "Slide longo", Bullets: []string{strings.Repeat("Texto comprido que precisa encolher para caber no slide. ", 12), strings.Repeat("Mais texto. ", 30)}},
	}}
}

func TestPDFDosSlides(t *testing.T) {
	value := pdfSampleSlides(material.ThemeDark)
	d := buildSlidesPDF(value)
	if d.Pages() != len(value.Slides) {
		t.Fatalf("páginas = %d, quero uma por slide (%d)", d.Pages(), len(value.Slides))
	}
	text := strings.Join(d.Drawn(), "\n")
	for _, want := range []string{"Frações no cotidiano", "REVISÃO", "• Parte de um todo", "Dividir", "Em partes iguais", "1/4", "“A matemática é a música da razão.”", "— J. J. Sylvester", "A) 2", "B) 4", "1 / 7", "7 / 7"} {
		if !strings.Contains(text, want) {
			t.Fatalf("PDF sem %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "fala secreta") {
		t.Fatal("nota do professor foi para o PDF")
	}
	if dir := os.Getenv("PDF_SAMPLES"); dir != "" {
		b, _ := d.Bytes()
		_ = os.WriteFile(dir+"/slides-escuro.pdf", b, 0o644)
		b, _ = buildSlidesPDF(pdfSampleSlides("")).Bytes()
		_ = os.WriteFile(dir+"/slides-classico.pdf", b, 0o644)
		b, _ = buildDocumentPDF(&material.Material{Title: "Ficha de frações", Outline: []string{"Metades", "Quartos"}, Body: "Exercício 1: pinte metade.\n\nExercício 2: pinte um quarto."}).Bytes()
		_ = os.WriteFile(dir+"/material-doc.pdf", b, 0o644)
	}
}

func TestPDFDoMaterialSemSlides(t *testing.T) {
	d := buildDocumentPDF(&material.Material{Title: "Ficha de frações", Outline: []string{"Metades"}, Body: "Exercício 1.\n\nExercício 2."})
	text := strings.Join(d.Drawn(), "\n")
	for _, want := range []string{"Ficha de frações", "• Metades", "Exercício 1.", "Exercício 2."} {
		if !strings.Contains(text, want) {
			t.Fatalf("PDF sem %q\n%s", want, text)
		}
	}
}

func TestFileSlug(t *testing.T) {
	for in, want := range map[string]string{"Frações: ação & reação!": "fracoes-acao-reacao", "   ": "material", "Slides 5º ano": "slides-5-ano"} {
		if got := fileSlug(in); got != want {
			t.Errorf("fileSlug(%q) = %q, quero %q", in, got, want)
		}
	}
}
