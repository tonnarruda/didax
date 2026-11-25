package material_test

import (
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
