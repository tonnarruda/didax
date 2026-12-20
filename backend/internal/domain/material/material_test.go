package material

import (
	"testing"
	"time"
)

func TestNewRequiresTitleAndType(t *testing.T) {
	now := time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)
	if _, err := New("id", "t", "u", Input{Type: TypeWorksheet}, OriginManual, now); err == nil {
		t.Fatal("título vazio deveria falhar")
	}
	if _, err := New("id", "t", "u", Input{Title: "Frações", Type: "video"}, OriginManual, now); err == nil {
		t.Fatal("tipo inválido deveria falhar")
	}
	item, err := New("id", "t", "u", Input{Title: "  Frações  ", Type: TypeWorksheet, Body: "Leia o texto."}, OriginManual, now)
	if err != nil {
		t.Fatal(err)
	}
	if item.Title != "Frações" || item.Status != StatusDraft || item.Origin != OriginManual {
		t.Fatalf("material = %+v", item)
	}
}

func TestSlidesBecomeBodyAndStudentHidesNotes(t *testing.T) {
	now := time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)
	item, err := New("id", "t", "u", Input{
		Title: "Aula", Type: TypeSlides,
		Slides: []Slide{{Title: "Capa", Bullets: []string{"Frações"}, Notes: "Fale com a turma."}},
	}, OriginAI, now)
	if err != nil {
		t.Fatal(err)
	}
	if item.Body == "" || item.Slides[0].Notes != "Fale com a turma." {
		t.Fatalf("slides = %+v body=%q", item.Slides, item.Body)
	}
	seen := item.StudentView()
	if seen.Slides[0].Notes != "" || seen.SourcePlanID != "" {
		t.Fatalf("aluno viu nota do professor: %+v", seen)
	}
}

func TestPublishRequiresClassAndContent(t *testing.T) {
	now := time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)
	item, err := New("id", "t", "u", Input{Title: "Folha", Type: TypeWorksheet, Body: "Exercício"}, OriginManual, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := item.Publish(now); err == nil {
		t.Fatal("publicar sem turma deveria falhar")
	}
	item.ClassIDs = []string{"c1"}
	item.Body = ""
	if err := item.Publish(now); err == nil {
		t.Fatal("publicar sem conteúdo deveria falhar")
	}
	item.Body = "Exercício"
	if err := item.Publish(now); err != nil {
		t.Fatal(err)
	}
	if item.Status != StatusPublished {
		t.Fatalf("status = %s", item.Status)
	}
	if err := item.Publish(now); err == nil {
		t.Fatal("republicar deveria falhar")
	}
}

func TestSlideKeepsLayoutAndStudentHidesNotes(t *testing.T) {
	now := time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)
	item, err := New("id", "t", "u", Input{
		Title: "Aula", Type: TypeSlides, Theme: "escuro",
		Slides: []Slide{{
			Layout: "quote", Title: "Citação", Quote: "Fico", Source: "Drummond", Notes: "Leia em voz alta.",
		}},
	}, OriginManual, now)
	if err != nil {
		t.Fatal(err)
	}
	if item.Theme != "escuro" || item.Slides[0].Layout != "quote" || item.Slides[0].Quote != "Fico" {
		t.Fatalf("layout perdido: %+v", item)
	}
	if item.Body == "" {
		t.Fatal("slide só com citação deveria gerar corpo")
	}
	seen := item.StudentView()
	if seen.Slides[0].Notes != "" || seen.Slides[0].Quote != "Fico" {
		t.Fatalf("aluno viu nota ou perdeu citação: %+v", seen.Slides[0])
	}
}
