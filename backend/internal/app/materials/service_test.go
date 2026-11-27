package materials_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/materials"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func TestCRUDGenerateHandoffEExport(t *testing.T) {
	svc := materials.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	created, err := svc.Create(context.Background(), actor, material.Input{Title: "Frações", Type: material.TypeSlides})
	if err != nil {
		t.Fatal(err)
	}
	title := "Frações equivalentes"
	if _, err = svc.Update(context.Background(), actor, created.ID, material.Patch{Title: &title}); err != nil {
		t.Fatal(err)
	}
	if values, err := svc.List(context.Background(), actor, materials.ListFilter{Type: material.TypeSlides}); err != nil || len(values) != 1 {
		t.Fatalf("List() = %+v, %v", values, err)
	}
	generated, err := svc.Generate(context.Background(), actor, materials.GenerateInput{Title: "Água", Type: material.TypeWorksheet, Subject: "Ciências", Grade: "5º ano"})
	if err != nil || generated.Origin != material.OriginAI {
		t.Fatalf("Generate() = %+v, %v", generated, err)
	}
	handoff, err := svc.CreateFromHandoff(context.Background(), actor, materials.HandoffSeed{SourcePlanID: "p_1", Title: "Água", Outline: []string{"Ciclo"}})
	if err != nil || handoff.SourcePlanID != "p_1" {
		t.Fatalf("handoff = %+v, %v", handoff, err)
	}
	exported, err := svc.ExportHTML(context.Background(), actor, created.ID)
	if err != nil || !strings.Contains(string(exported.Body), "Frações equivalentes") {
		t.Fatalf("export = %+v, %v", exported, err)
	}
	if err := svc.Delete(context.Background(), actor, created.ID); err != nil {
		t.Fatal(err)
	}
}

func TestCoordinatorListsTenantMaterials(t *testing.T) {
	svc := materials.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	ctx := context.Background()
	ana := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	coord := lessonplan.Actor{UserID: "usr_coord", TenantID: "sch_a", Role: lessonplan.RoleCoordinator}

	created, err := svc.Create(ctx, ana, material.Input{Title: "Slides Ana", Type: material.TypeSlides})
	if err != nil {
		t.Fatal(err)
	}
	items, err := svc.List(ctx, coord, materials.ListFilter{})
	if err != nil || len(items) != 1 {
		t.Fatalf("List(coord) = %+v, %v", items, err)
	}
	got, err := svc.Get(ctx, coord, created.ID)
	if err != nil || got.Title != "Slides Ana" {
		t.Fatalf("Get(coord) = %+v, %v", got, err)
	}
	if _, err := svc.Create(ctx, coord, material.Input{Title: "X", Type: material.TypeSlides}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("Create(coord) = %v", err)
	}
}

func TestCreateFromHandoffEIdempotentePorChave(t *testing.T) {
	svc := materials.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	seed := materials.HandoffSeed{
		SourcePlanID: "p_1", Title: "Água", Type: material.TypeSlides, Outline: []string{"Ciclo"},
		IdempotencyKey: "idem_slides",
	}

	first, err := svc.CreateFromHandoff(context.Background(), actor, seed)
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.CreateFromHandoff(context.Background(), actor, seed)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != second.ID {
		t.Fatalf("esperava mesmo material, veio %q e %q", first.ID, second.ID)
	}
	otherType, err := svc.CreateFromHandoff(context.Background(), actor, materials.HandoffSeed{
		SourcePlanID: "p_1", Title: "Água", Type: material.TypeWorksheet, Outline: []string{"Ciclo"},
		IdempotencyKey: "idem_ws",
	})
	if err != nil {
		t.Fatal(err)
	}
	if otherType.ID == first.ID {
		t.Fatal("tipos/chaves diferentes não devem colidir")
	}
	retrySamePlan, err := svc.CreateFromHandoff(context.Background(), actor, materials.HandoffSeed{
		SourcePlanID: "p_1", Title: "Água 2", Type: material.TypeSlides, Outline: []string{"Novo"},
		IdempotencyKey: "idem_slides_2",
	})
	if err != nil {
		t.Fatal(err)
	}
	if retrySamePlan.ID == first.ID {
		t.Fatal("nova chave deve criar material novo mesmo com o mesmo plano")
	}
}

func TestPublishMaterial(t *testing.T) {
	svc := materials.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	ctx := context.Background()
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	created, err := svc.Create(ctx, actor, material.Input{Title: "Slides", Type: material.TypeSlides})
	if err != nil {
		t.Fatal(err)
	}
	published, err := svc.Publish(ctx, actor, created.ID)
	if err != nil || published.Status != material.StatusPublished {
		t.Fatalf("Publish() = %+v, %v", published, err)
	}
	if _, err := svc.Publish(ctx, actor, created.ID); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("segunda publicação = %v", err)
	}
}

func TestPublishForbiddenForCoordinator(t *testing.T) {
	svc := materials.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	ctx := context.Background()
	ana := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	coord := lessonplan.Actor{UserID: "usr_coord", TenantID: "sch_a", Role: lessonplan.RoleCoordinator}
	created, err := svc.Create(ctx, ana, material.Input{Title: "X", Type: material.TypeSlides})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Publish(ctx, coord, created.ID); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("Publish(coord) = %v", err)
	}
}

func TestGetNotFoundForOtherOwner(t *testing.T) {
	svc := materials.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	ctx := context.Background()
	ana := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	bruno := lessonplan.Actor{UserID: "usr_bruno", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	created, err := svc.Create(ctx, ana, material.Input{Title: "Privado", Type: material.TypeSlides})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Get(ctx, bruno, created.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("Get() = %v", err)
	}
}

func TestGenerateNilAI(t *testing.T) {
	svc := materials.New(memrepo.New(), nil, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	_, err := svc.Generate(context.Background(), actor, materials.GenerateInput{Title: "X", Type: material.TypeSlides, Subject: "Mat", Grade: "5º ano"})
	if lessonplan.CodeOf(err) != lessonplan.CodeAIUnavailable {
		t.Fatalf("Generate() = %v", err)
	}
}

func TestCoordinatorCannotUpdateOrDelete(t *testing.T) {
	svc := materials.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	ctx := context.Background()
	ana := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	coord := lessonplan.Actor{UserID: "usr_coord", TenantID: "sch_a", Role: lessonplan.RoleCoordinator}
	created, err := svc.Create(ctx, ana, material.Input{Title: "X", Type: material.TypeSlides})
	if err != nil {
		t.Fatal(err)
	}
	title := "Y"
	if _, err := svc.Update(ctx, coord, created.ID, material.Patch{Title: &title}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("Update(coord) = %v", err)
	}
	if err := svc.Delete(ctx, coord, created.ID); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("Delete(coord) = %v", err)
	}
}

func TestUpdateRejectsInvalidPatch(t *testing.T) {
	svc := materials.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	ctx := context.Background()
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	created, err := svc.Create(ctx, actor, material.Input{Title: "X", Type: material.TypeSlides})
	if err != nil {
		t.Fatal(err)
	}
	empty := ""
	if _, err := svc.Update(ctx, actor, created.ID, material.Patch{Title: &empty}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Update() = %v", err)
	}
}

func TestExportHTMLNotFound(t *testing.T) {
	svc := materials.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	if _, err := svc.ExportHTML(context.Background(), actor, "mat_inexistente"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("ExportHTML() = %v", err)
	}
}

type materialAIErr struct{ ai.Fake }

func (materialAIErr) GenerateMaterials(context.Context, ports.MaterialGeneration) (material.Input, error) {
	return material.Input{}, lessonplan.AIUnavailable(nil)
}

func TestGenerateAIError(t *testing.T) {
	svc := materials.New(memrepo.New(), materialAIErr{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	_, err := svc.Generate(context.Background(), actor, materials.GenerateInput{Title: "X", Type: material.TypeSlides, Subject: "Mat", Grade: "5º ano"})
	if lessonplan.CodeOf(err) != lessonplan.CodeAIUnavailable {
		t.Fatalf("Generate() = %v", err)
	}
}

// MAT-S1 e MAT-S5: geração de slides devolve slides, e a exportação tem uma
// página por slide, sem as notas do professor.
func TestGenerateSlidesEExportaUmaPaginaPorSlide(t *testing.T) {
	svc := materials.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	generated, err := svc.Generate(context.Background(), actor, materials.GenerateInput{
		Title: "Frações", Type: material.TypeSlides, Subject: "Matemática", Grade: "5º ano",
		Outline: []string{"Conceito", "Exemplos"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(generated.Slides) != 3 || generated.Body == "" {
		t.Fatalf("slides = %+v, body = %q", generated.Slides, generated.Body)
	}
	exported, err := svc.ExportHTML(context.Background(), actor, generated.ID)
	if err != nil {
		t.Fatal(err)
	}
	page := string(exported.Body)
	if got := strings.Count(page, `<section class="slide"`); got != 3 {
		t.Fatalf("seções = %d; quero 3", got)
	}
	if !strings.Contains(page, "size:A4 landscape") || !strings.Contains(page, "break-after:page") {
		t.Fatal("exportação sem página paisagem por slide")
	}
	if strings.Contains(page, generated.Slides[0].Notes) {
		t.Fatal("as notas do professor vazaram para a exportação")
	}
}

// MAT-G1: material sem slides preserva as quebras de linha na exportação.
func TestExportTextoPreservaQuebras(t *testing.T) {
	svc := materials.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	created, err := svc.Create(context.Background(), actor, material.Input{Title: "Lista", Type: material.TypeWorksheet, Body: "1. Primeira\n2. Segunda"})
	if err != nil {
		t.Fatal(err)
	}
	exported, err := svc.ExportHTML(context.Background(), actor, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(exported.Body), "white-space:pre-wrap") || !strings.Contains(string(exported.Body), "1. Primeira\n2. Segunda") {
		t.Fatalf("export = %s", exported.Body)
	}
}

// Exportação desenha cada layout, aplica o tema e não entrega o gabarito.
func TestExportSlidesComLayoutsETema(t *testing.T) {
	svc := materials.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	created, err := svc.Create(context.Background(), actor, material.Input{
		Title: "Independência", Type: material.TypeSlides, Theme: material.ThemeDark,
		Slides: []material.Slide{
			{Layout: material.LayoutCover, Kicker: "História", Title: "Independência do Brasil", Bullets: []string{"6º ano"}},
			{Layout: material.LayoutCards, Title: "Etapas", Items: []material.SlideItem{{Label: "1808", Text: "A corte chega ao Rio"}}},
			{Layout: material.LayoutQuote, Quote: "Fico", Source: "D. Pedro"},
			{Layout: material.LayoutQuiz, Title: "Quando?", Bullets: []string{"1808", "1822"}, Answer: 2, Notes: "A resposta é 1822"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	exported, err := svc.ExportHTML(context.Background(), actor, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	page := string(exported.Body)
	for _, want := range []string{
		`data-layout="cover"`, `<p class="kicker">História</p>`, `<h1>Independência do Brasil</h1>`,
		`<span class="num">1</span><strong>1808</strong>`, `<blockquote>Fico</blockquote>`,
		`<ol class="quiz"><li>1808</li><li>1822</li></ol>`, "--bg:#14182b",
	} {
		if !strings.Contains(page, want) {
			t.Fatalf("exportação sem %q", want)
		}
	}
	if strings.Contains(page, "A resposta é 1822") || strings.Contains(page, "correct") {
		t.Fatal("gabarito ou notas vazaram para a exportação")
	}
}

// spyMaterialAI conta as chamadas e guarda o último briefing.
type spyMaterialAI struct {
	calls int
	last  ports.MaterialGeneration
	err   error
}

func (s *spyMaterialAI) GenerateMaterials(_ context.Context, in ports.MaterialGeneration) (material.Input, error) {
	s.calls++
	s.last = in
	if s.err != nil {
		return material.Input{}, s.err
	}
	return material.Input{
		Title: "título da IA", Type: material.TypeSlides, Outline: []string{"Tópico da IA"},
		Slides: []material.Slide{
			{Layout: material.LayoutCover, Title: "Água"},
			{Layout: material.LayoutQuiz, Title: "Onde chove?", Bullets: []string{"Mar", "Nuvem"}, Answer: 2},
		},
	}, nil
}

// Handoff de slides gera com IA, usando o plano como base, e o retry com a
// mesma chave não chama a IA de novo. Folha de atividades não chama a IA.
func TestHandoffDeSlidesGeraComIA(t *testing.T) {
	spy := &spyMaterialAI{}
	svc := materials.New(memrepo.New(), spy, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	seed := materials.HandoffSeed{
		SourcePlanID: "p_1", Title: "Água", Type: material.TypeSlides, Subject: "Ciências", Grade: "5º ano",
		Body: "Conteúdo do plano sobre o ciclo da água", IdempotencyKey: "idem_1",
	}
	first, err := svc.CreateFromHandoff(context.Background(), actor, seed)
	if err != nil {
		t.Fatal(err)
	}
	if spy.calls != 1 || spy.last.Context != seed.Body || spy.last.Title != "Água" || spy.last.Type != "slides" {
		t.Fatalf("chamadas = %d, briefing = %+v", spy.calls, spy.last)
	}
	if len(first.Slides) != 2 || first.Slides[1].Layout != material.LayoutQuiz || first.Slides[1].Answer != 2 {
		t.Fatalf("slides = %+v", first.Slides)
	}
	if first.Title != "Água" || first.SourcePlanID != "p_1" || first.Origin != material.OriginAI {
		t.Fatalf("material = %+v", first)
	}
	if len(first.Outline) != 1 || first.Outline[0] != "Tópico da IA" {
		t.Fatalf("roteiro vazio do plano deveria vir da IA: %v", first.Outline)
	}

	again, err := svc.CreateFromHandoff(context.Background(), actor, seed)
	if err != nil || again.ID != first.ID || spy.calls != 1 {
		t.Fatalf("retry: err = %v, id = %q, chamadas = %d", err, again.ID, spy.calls)
	}

	ws, err := svc.CreateFromHandoff(context.Background(), actor, materials.HandoffSeed{
		SourcePlanID: "p_1", Title: "Água", Type: material.TypeWorksheet, Body: "texto", IdempotencyKey: "idem_ws",
	})
	if err != nil || spy.calls != 1 || len(ws.Slides) != 0 || ws.Body != "texto" {
		t.Fatalf("folha: err = %v, chamadas = %d, material = %+v", err, spy.calls, ws)
	}
}

// Falha da IA no handoff não cria material pela metade.
func TestHandoffDeSlidesFalhaDaIA(t *testing.T) {
	spy := &spyMaterialAI{err: lessonplan.AIUnavailable(nil)}
	repo := memrepo.New()
	svc := materials.New(repo, spy, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	_, err := svc.CreateFromHandoff(context.Background(), actor, materials.HandoffSeed{
		SourcePlanID: "p_1", Title: "Água", Type: material.TypeSlides, IdempotencyKey: "idem_f",
	})
	if lessonplan.CodeOf(err) != lessonplan.CodeOf(lessonplan.AIUnavailable(nil)) {
		t.Fatalf("err = %v; quero IA indisponível", err)
	}
	list, err := svc.List(context.Background(), actor, materials.ListFilter{})
	if err != nil || len(list) != 0 {
		t.Fatalf("material criado mesmo com falha: %v, %d", err, len(list))
	}
}
