package material_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
)

func TestNewUpdatePublish(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	value, err := material.New("mat_1", "sch_a", "usr_ana", material.Input{
		Title: " Frações ", Type: material.TypeSlides, Subject: "Matemática", Outline: []string{" Conceito "},
	}, material.OriginManual, now)
	if err != nil {
		t.Fatal(err)
	}
	if value.Title != "Frações" || value.Status != material.StatusDraft {
		t.Fatalf("material = %+v", value)
	}
	title := "Frações equivalentes"
	if err := value.Update(material.Patch{Title: &title}, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := value.Publish(now.Add(2 * time.Hour)); err != nil {
		t.Fatal(err)
	}
	if value.Status != material.StatusPublished {
		t.Fatalf("status = %q", value.Status)
	}
}

func TestNewRejeitaDadosInvalidos(t *testing.T) {
	tests := []material.Input{
		{},
		{Title: "X", Type: "invalid"},
	}
	for _, input := range tests {
		if _, err := material.New("mat_1", "sch_a", "usr_ana", input, material.OriginManual, time.Now()); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Fatalf("New(%+v) = %v", input, err)
		}
	}
}

func TestUpdateAllFields(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	value, _ := material.New("mat_1", "sch_a", "usr_ana", material.Input{
		Title: "A", Type: material.TypeSlides,
	}, material.OriginManual, now)
	title := "B"
	typ := material.TypeWorksheet
	subject := "Mat"
	grade := "5º"
	classIDs := []string{"cls_1"}
	outline := []string{"Intro"}
	body := "Conteúdo"
	status := material.StatusArchived
	if err := value.Update(material.Patch{
		Title: &title, Type: &typ, Subject: &subject, Grade: &grade,
		ClassIDs: &classIDs, Outline: &outline, Body: &body, Status: &status,
	}, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if value.Title != title || value.Type != typ || value.Status != status {
		t.Fatalf("Update() = %+v", value)
	}
}

func TestPublishConflict(t *testing.T) {
	now := time.Now().UTC()
	value, _ := material.New("mat_1", "sch_a", "usr_ana", material.Input{Title: "X", Type: material.TypeSlides}, material.OriginManual, now)
	_ = value.Publish(now)
	if err := value.Publish(now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("Publish() = %v", err)
	}
}

func TestUpdateRejectsInvalidStatus(t *testing.T) {
	now := time.Now().UTC()
	value, _ := material.New("mat_1", "sch_a", "usr_ana", material.Input{Title: "X", Type: material.TypeSlides}, material.OriginManual, now)
	bad := material.Status("invalid")
	if err := value.Update(material.Patch{Status: &bad}, now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Update() = %v", err)
	}
}

// MAT-S3 e MAT-S4: slide vazio é descartado e o body vem dos slides.
func TestSlidesNormalizaEDerivaBody(t *testing.T) {
	now := time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC)
	value, err := material.New("mat_s", "sch_a", "usr_ana", material.Input{
		Title: "Frações", Type: material.TypeSlides, Body: "texto antigo",
		Slides: []material.Slide{
			{Title: " Abertura ", Bullets: []string{" O que é fração ", " "}, Notes: " Pergunte "},
			{Title: " ", Bullets: []string{""}, Notes: ""},
			{Title: "Exemplos", Bullets: []string{"Pizza", "Barra de chocolate"}},
		},
	}, material.OriginManual, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(value.Slides) != 2 || value.Slides[0].Title != "Abertura" || len(value.Slides[0].Bullets) != 1 || value.Slides[0].Notes != "Pergunte" {
		t.Fatalf("slides = %+v", value.Slides)
	}
	want := "Abertura\n- O que é fração\n\nExemplos\n- Pizza\n- Barra de chocolate"
	if value.Body != want {
		t.Fatalf("body = %q; quero %q", value.Body, want)
	}

	// MAT-S2: editar os slides refaz o body; a nota não entra no texto.
	edited := []material.Slide{{Title: "Só um", Bullets: []string{"Tópico"}, Notes: "fala"}}
	if err := value.Update(material.Patch{Slides: &edited}, now); err != nil {
		t.Fatal(err)
	}
	if value.Body != "Só um\n- Tópico" || len(value.Slides) != 1 {
		t.Fatalf("depois do patch: body = %q, slides = %+v", value.Body, value.Slides)
	}
}

// MAT-S3: no máximo MaxSlides slides.
func TestSlidesLimite(t *testing.T) {
	slides := make([]material.Slide, material.MaxSlides+1)
	for i := range slides {
		slides[i] = material.Slide{Title: "s"}
	}
	_, err := material.New("mat_x", "sch_a", "usr_ana", material.Input{Title: "Muitos", Type: material.TypeSlides, Slides: slides}, material.OriginManual, time.Now())
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("err = %v; quero validação", err)
	}
}

// Layouts: limpa campos que o layout não usa, mantém blocos preenchidos e
// zera gabarito fora das alternativas.
func TestSlidesLayoutsNormaliza(t *testing.T) {
	now := time.Now()
	value, err := material.New("mat_l", "sch_a", "usr_ana", material.Input{
		Title: "Independência", Type: material.TypeSlides, Theme: material.ThemeDark,
		Slides: []material.Slide{
			{Title: "Sem layout", Bullets: []string{"tópico"}},
			{Layout: material.LayoutCards, Title: "Etapas", Bullets: []string{"some"}, Items: []material.SlideItem{{Label: " 1808 ", Text: " Corte chega "}, {}, {Label: "1822", Text: "Independência"}}},
			{Layout: material.LayoutQuote, Quote: " Uma frase ", Source: "Autor", Bullets: []string{"some"}},
			{Layout: material.LayoutQuiz, Title: "Pergunta?", Bullets: []string{"A", "B"}, Answer: 3},
			{Layout: material.LayoutQuiz, Title: "Outra?", Bullets: []string{"A", "B", "C"}, Answer: 2},
		},
	}, material.OriginManual, now)
	if err != nil {
		t.Fatal(err)
	}
	s := value.Slides
	if s[0].Layout != material.LayoutBullets {
		t.Fatalf("layout vazio = %q; quero bullets", s[0].Layout)
	}
	if len(s[1].Items) != 2 || s[1].Items[0].Label != "1808" || s[1].Items[0].Text != "Corte chega" || s[1].Bullets != nil {
		t.Fatalf("cards = %+v", s[1])
	}
	if s[2].Quote != "Uma frase" || s[2].Source != "Autor" || s[2].Bullets != nil {
		t.Fatalf("quote = %+v", s[2])
	}
	if s[3].Answer != 0 || s[4].Answer != 2 {
		t.Fatalf("gabaritos = %d, %d; quero 0 e 2", s[3].Answer, s[4].Answer)
	}
	if value.Theme != material.ThemeDark {
		t.Fatalf("tema = %q", value.Theme)
	}
	for _, want := range []string{"- 1808: Corte chega", "\u201cUma frase\u201d \u2014 Autor", "Outra?\n- A\n- B\n- C"} {
		if !strings.Contains(value.Body, want) {
			t.Fatalf("body sem %q:\n%s", want, value.Body)
		}
	}
}

func TestSlidesLayoutETemaInvalidos(t *testing.T) {
	cases := map[string]material.Input{
		"slides[0].layout": {Title: "X", Type: material.TypeSlides, Slides: []material.Slide{{Layout: "carrossel", Title: "a"}}},
		"theme":            {Title: "X", Type: material.TypeSlides, Theme: "neon"},
		"slides[0].items":  {Title: "X", Type: material.TypeSlides, Slides: []material.Slide{{Layout: material.LayoutCards, Items: make([]material.SlideItem, material.MaxSlideItems+1)}}},
	}
	for field, in := range cases {
		if field == "slides[0].items" {
			for i := range in.Slides[0].Items {
				in.Slides[0].Items[i] = material.SlideItem{Label: "x"}
			}
		}
		_, err := material.New("mat_x", "sch_a", "usr_ana", in, material.OriginManual, time.Now())
		if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Fatalf("%s: err = %v; quero validação", field, err)
		}
		var e *lessonplan.Error
		if !errors.As(err, &e) || !strings.Contains(fmt.Sprint(e.Fields), field) {
			t.Fatalf("%s: err = %+v", field, err)
		}
	}
}

// Tema clássico é o padrão e é gravado vazio; o patch troca o tema.
func TestTemaPatch(t *testing.T) {
	now := time.Now()
	value, _ := material.New("mat_t", "sch_a", "usr_ana", material.Input{Title: "X", Type: material.TypeSlides, Theme: material.ThemeClassic}, material.OriginManual, now)
	if value.Theme != "" {
		t.Fatalf("clássico gravado como %q", value.Theme)
	}
	sky := material.ThemeSky
	if err := value.Update(material.Patch{Theme: &sky}, now); err != nil || value.Theme != material.ThemeSky {
		t.Fatalf("patch: err = %v, tema = %q", err, value.Theme)
	}
	title := "Y"
	if err := value.Update(material.Patch{Title: &title}, now); err != nil || value.Theme != material.ThemeSky {
		t.Fatalf("patch sem tema apagou o tema: %q", value.Theme)
	}
}
