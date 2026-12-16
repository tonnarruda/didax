package plans_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/analytics"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

var uuidRE = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// Testes dos casos de uso. Cada teste referencia o ID do requisito, do critério
// de aceite (AC-*) ou do caso de teste (TC-*) de specs/002-plano-aula/spec.md.

const (
	tenant      = "sch_a"
	otherTenant = "sch_b"
)

type harness struct {
	t      *testing.T
	svc    *plans.Service
	repo   *memrepo.Repo
	ai     *ai.Fake
	events *analytics.Recorder
	clock  *sys.FixedClock

	ana   lessonplan.Actor // professora, dona dos planos
	bruno lessonplan.Actor // outro professor
	coord lessonplan.Actor // coordenadora
	root  lessonplan.Actor // administrador
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	repo := memrepo.New()
	fake := &ai.Fake{}
	events := analytics.NewRecorder()
	clock := &sys.FixedClock{T: time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)}

	svc := plans.New(repo, fake, events, clock, &sys.SeqIDGen{}, plans.Options{
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		Handoffs: repo,
	})
	svc.SetSchedule(repo, repo)

	return &harness{
		t: t, svc: svc, repo: repo, ai: fake, events: events, clock: clock,
		ana:   lessonplan.Actor{UserID: "usr_ana", Name: "Prof. Ana", Role: lessonplan.RoleProfessor, TenantID: tenant, ClassIDs: []string{"cls_9a"}},
		bruno: lessonplan.Actor{UserID: "usr_bruno", Name: "Prof. Bruno", Role: lessonplan.RoleProfessor, TenantID: tenant, ClassIDs: []string{"cls_8b"}},
		coord: lessonplan.Actor{UserID: "usr_coord", Name: "Coord. Célia", Role: lessonplan.RoleCoordinator, TenantID: tenant},
		root:  lessonplan.Actor{UserID: "usr_root", Name: "Admin", Role: lessonplan.RoleAdmin, TenantID: tenant},
	}
}

func (h *harness) ctx() context.Context { return context.Background() }

// createPlan cria um plano de rascunho da Ana, já com conteúdo utilizável.
func (h *harness) createPlan() *lessonplan.Plan {
	h.t.Helper()
	p, err := h.svc.Create(h.ctx(), h.ana, plans.CreateInput{
		Info: lessonplan.Info{
			Title: "Revolução Francesa", Subject: "História", Grade: "9º ano",
			ClassIDs: []string{"cls_9a"}, DurationMinutes: 100,
		},
		Content: lessonplan.Content{
			Objectives:  []string{"Identificar as causas"},
			Syllabus:    "Antigo Regime e crise fiscal",
			Methodology: "Aula expositiva dialogada",
			Stages: []lessonplan.Stage{
				{Name: "Introdução", DurationMinutes: 20, Description: "Levantar repertório"},
				{Name: "Desenvolvimento", DurationMinutes: 60, Description: "Exposição"},
			},
		},
	})
	if err != nil {
		h.t.Fatalf("Create: %v", err)
	}
	return p
}

// submit faz a Ana (dona) enviar o rascunho para aprovação. Rascunho não
// enviado fica oculto da coordenação, então qualquer cenário em que a
// coordenadora age sobre o plano passa por aqui antes.
func (h *harness) submit(id string) {
	h.t.Helper()
	if _, err := h.svc.SubmitForReview(h.ctx(), h.ana, id); err != nil {
		h.t.Fatalf("SubmitForReview: %v", err)
	}
}

func wantCode(t *testing.T, err error, want lessonplan.Code) {
	t.Helper()
	if err == nil {
		t.Fatalf("esperava erro %s, veio nil", want)
	}
	if got := lessonplan.CodeOf(err); got != want {
		t.Fatalf("código = %s, quer %s (erro: %v)", got, want, err)
	}
}

func wizard() lessonplan.WizardInput {
	return lessonplan.WizardInput{
		Subject: "Matemática", Grade: "9º ano", Theme: "Frações",
		KnowledgeObjects: "Operar com frações heterogêneas",
		DurationMinutes:  50,
		Methodology:      lessonplan.MethodologyFlippedClass,
		Language:         lessonplan.LanguagePTBR,
		Skills: []lessonplan.BNCCRef{
			{Code: "EF09MA05", Description: "Frações"},
		},
		Attachments: []lessonplan.Attachment{{Name: "slides.pdf"}},
		WebSearch:   false,
	}
}

// ------------------------------------------------------------ AC-01, TC-F01 --

func TestCreateManual(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()

	if !uuidRE.MatchString(p.ID) {
		t.Errorf("id = %q, quer UUID v4", p.ID)
	}
	if p.Status != lessonplan.StatusDraft {
		t.Errorf("status = %q, quer draft (ST-01)", p.Status)
	}
	if p.Origin != lessonplan.OriginManual {
		t.Errorf("origin = %q, quer manual", p.Origin)
	}
	if p.Version != 1 {
		t.Errorf("version = %d, quer 1", p.Version)
	}
	if p.OwnerID != h.ana.UserID {
		t.Errorf("owner = %q", p.OwnerID)
	}

	// FR-14 — a criação já grava a versão 1.
	versions, err := h.svc.Versions(h.ctx(), h.ana, p.ID)
	if err != nil {
		t.Fatalf("Versions: %v", err)
	}
	if len(versions) != 1 || versions[0].Number != 1 || versions[0].Reason != lessonplan.ReasonCreated {
		t.Errorf("histórico inicial = %+v", versions)
	}

	// FR-35 — lesson.created.
	if !h.events.Has("lesson.created") {
		t.Errorf("eventos = %v, quer lesson.created", h.events.Names())
	}
}

func TestCreateRequiresTitle(t *testing.T) {
	h := newHarness(t)
	_, err := h.svc.Create(h.ctx(), h.ana, plans.CreateInput{})
	wantCode(t, err, lessonplan.CodeValidation)
}

// -------------------------------------------------------------------- BR-01 --

func TestCreateDeniedForCoordinator(t *testing.T) {
	// BR-01, PM-01, TC-N05 — coordenador não cria planos.
	h := newHarness(t)
	_, err := h.svc.Create(h.ctx(), h.coord, plans.CreateInput{
		Info: lessonplan.Info{Title: "x"},
	})
	wantCode(t, err, lessonplan.CodeForbidden)
}

// ------------------------------------------------- AC-02, AC-03, TC-F02 -----

func TestGenerateWithAI(t *testing.T) {
	h := newHarness(t)
	p, err := h.svc.Generate(h.ctx(), h.ana, wizard())
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	if p.Origin != lessonplan.OriginAI {
		t.Errorf("origin = %q, quer ai", p.Origin)
	}
	if p.Status != lessonplan.StatusDraft {
		t.Errorf("status = %q, quer draft", p.Status)
	}
	if p.Info.Title != "Frações" {
		t.Errorf("title = %q, quer o tema do wizard", p.Info.Title)
	}
	if p.Info.Subject != "Matemática" || p.Info.Grade != "9º ano" {
		t.Errorf("info do wizard não propagou: %+v", p.Info)
	}

	// AC-03 — competências e habilidades da BNCC vêm preenchidas.
	if len(p.Content.Competencies) == 0 {
		t.Error("AC-03: competências BNCC vazias")
	}
	if len(p.Content.Skills) == 0 {
		t.Error("AC-03: habilidades BNCC vazias")
	}
	if len(p.Content.Stages) == 0 {
		t.Error("plano gerado sem etapas")
	}

	// FR-04 — o wizard é preservado.
	if p.WizardInput == nil || p.WizardInput.Theme != "Frações" {
		t.Errorf("wizard não preservado: %+v", p.WizardInput)
	}

	// FR-20 — o tema entra no índice de busca.
	found := false
	for _, term := range p.SearchTerms {
		if term == "frações" {
			found = true
		}
	}
	if !found {
		t.Errorf("tema não indexado: %v", p.SearchTerms)
	}

	// FR-35 — lesson.created e lesson.generated_ai.
	if !h.events.Has("lesson.created") || !h.events.Has("lesson.generated_ai") {
		t.Errorf("eventos = %v", h.events.Names())
	}
}

func TestGenerateLinksClasses(t *testing.T) {
	// O plano gerado nasce vinculado às turmas escolhidas no wizard: é isso que
	// o põe no filtro por turma e no relatório de cobertura BNCC.
	h := newHarness(t)
	w := wizard()
	w.ClassIDs = []string{" cls_9a ", "cls_9b", "cls_9a"}
	p, err := h.svc.Generate(h.ctx(), h.ana, w)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if got := p.Info.ClassIDs; len(got) != 2 || got[0] != "cls_9a" || got[1] != "cls_9b" {
		t.Fatalf("class_ids = %v, quer [cls_9a cls_9b]", got)
	}

	// Falsificação: sem turma no wizard, o plano não ganha turma nenhuma.
	p2, err := h.svc.Generate(h.ctx(), h.ana, wizard())
	if err != nil {
		t.Fatalf("Generate sem turma: %v", err)
	}
	if len(p2.Info.ClassIDs) != 0 {
		t.Fatalf("class_ids = %v, quer vazio", p2.Info.ClassIDs)
	}
}

func TestGenerateValidatesWizard(t *testing.T) {
	// FR-04 — disciplina, série e tema são obrigatórios.
	h := newHarness(t)
	for name, w := range map[string]lessonplan.WizardInput{
		"sem disciplina":       {Grade: "9º ano", Theme: "Frações"},
		"sem série":            {Subject: "Matemática", Theme: "Frações"},
		"sem tema":             {Subject: "Matemática", Grade: "9º ano"},
		"metodologia inválida": {Subject: "M", Grade: "9", Theme: "F", Methodology: "telepatia"},
		"turma em branco":      {Subject: "M", Grade: "9", Theme: "F", ClassIDs: []string{"  "}},
	} {
		if _, err := h.svc.Generate(h.ctx(), h.ana, w); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Errorf("%s: quer validation_failed, veio %v", name, lessonplan.CodeOf(err))
		}
	}
}

// -------------------------------------------------------------------- TC-N01 --

func TestGenerateAIUnavailableLeavesNoTrace(t *testing.T) {
	// TC-N01, FR-34 — falha da IA não cria plano e é marcada como retentável.
	h := newHarness(t)
	h.ai.Err = ai.ErrUnavailable

	_, err := h.svc.Generate(h.ctx(), h.ana, wizard())
	wantCode(t, err, lessonplan.CodeAIUnavailable)

	var domainErr *lessonplan.Error
	if errors.As(err, &domainErr) && !domainErr.Retryable {
		t.Error("ai_unavailable deveria ser retentável")
	}

	page, err := h.svc.List(h.ctx(), h.ana, lessonplan.Query{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(page.Items) != 0 {
		t.Errorf("falha da IA deixou %d plano(s) criado(s)", len(page.Items))
	}
}

// -------------------------------------------------------------------- TC-N02 --

func TestGenerateAITimeout(t *testing.T) {
	// TC-N02 — timeout durante a geração cai em ai_unavailable.
	h := newHarness(t)
	h.ai.Delay = 2 * time.Second

	ctx, cancel := context.WithTimeout(h.ctx(), time.Millisecond)
	defer cancel()

	_, err := h.svc.Generate(ctx, h.ana, wizard())
	wantCode(t, err, lessonplan.CodeAIUnavailable)
}

// -------------------------------------------------------------------- TC-N03 --

func TestGenerateWithoutBNCCIsRejected(t *testing.T) {
	// TC-N03, BR-03 — resposta sem BNCC é rejeitada como saída inválida.
	h := newHarness(t)
	h.ai.OmitBNCC = true

	_, err := h.svc.Generate(h.ctx(), h.ana, wizard())
	wantCode(t, err, lessonplan.CodeAIInvalidOutput)

	page, _ := h.svc.List(h.ctx(), h.ana, lessonplan.Query{})
	if len(page.Items) != 0 {
		t.Error("saída inválida da IA não deveria criar plano")
	}
}

// QA IA-PROFESSOR A-01: a saída inválida é intermitente; a geração tenta de
// novo uma vez e cria o plano se a segunda vier boa.
func TestGenerateRetriesOnceOnInvalidOutput(t *testing.T) {
	h := newHarness(t)
	h.ai.OmitBNCCFirst = 1

	p, err := h.svc.Generate(h.ctx(), h.ana, wizard())
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if p == nil || len(p.Content.Skills) == 0 {
		t.Fatal("plano da segunda tentativa deveria ter BNCC")
	}
	if h.ai.GenerateCalls != 2 {
		t.Errorf("chamadas à IA = %d, quer 2", h.ai.GenerateCalls)
	}
}

// Três saídas inválidas seguidas: desiste, sem quarta chamada e sem plano.
func TestGenerateGivesUpAfterThreeInvalidOutputs(t *testing.T) {
	h := newHarness(t)
	h.ai.OmitBNCCFirst = 5

	_, err := h.svc.Generate(h.ctx(), h.ana, wizard())
	wantCode(t, err, lessonplan.CodeAIInvalidOutput)
	if h.ai.GenerateCalls != 3 {
		t.Errorf("chamadas à IA = %d, quer 3", h.ai.GenerateCalls)
	}
	page, _ := h.svc.List(h.ctx(), h.ana, lessonplan.Query{})
	if len(page.Items) != 0 {
		t.Error("saída inválida da IA não deveria criar plano")
	}
}

// A indisponibilidade não é repetida: volta na primeira chamada.
func TestGenerateDoesNotRetryUnavailable(t *testing.T) {
	h := newHarness(t)
	h.ai.Err = ai.ErrUnavailable

	_, err := h.svc.Generate(h.ctx(), h.ana, wizard())
	wantCode(t, err, lessonplan.CodeAIUnavailable)
	if h.ai.GenerateCalls != 1 {
		t.Errorf("chamadas à IA = %d, quer 1", h.ai.GenerateCalls)
	}
}

// ----------------------------------------------- AC-04, TC-F03, TC-F04 ------

func TestUpdateIsPartialAndVersions(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()

	dur := 150
	updated, err := h.svc.Update(h.ctx(), h.ana, p.ID, plans.UpdateInput{
		ExpectedVersion: 1,
		Patch:           lessonplan.Patch{Info: &lessonplan.InfoPatch{DurationMinutes: &dur}},
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	if updated.Version != 2 {
		t.Errorf("version = %d, quer 2 (FR-14)", updated.Version)
	}
	if updated.Info.DurationMinutes != 150 {
		t.Errorf("duração = %d", updated.Info.DurationMinutes)
	}
	// FR-13 — o que não foi enviado permanece.
	if updated.Info.Title != "Revolução Francesa" || updated.Content.Syllabus == "" {
		t.Errorf("campos não enviados foram alterados: %+v", updated.Info)
	}
	if updated.Status != lessonplan.StatusDraft {
		t.Errorf("AC-04: editar não deveria sair do rascunho, status = %q", updated.Status)
	}

	if !h.events.Has("lesson.updated") || !h.events.Has("lesson.saved") {
		t.Errorf("eventos = %v", h.events.Names())
	}
}

func TestUpdateRequiresExpectedVersion(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	title := "novo"
	_, err := h.svc.Update(h.ctx(), h.ana, p.ID, plans.UpdateInput{
		Patch: lessonplan.Patch{Info: &lessonplan.InfoPatch{Title: &title}},
	})
	wantCode(t, err, lessonplan.CodeValidation)
}

// ------------------------------------------------------- AC-09, TC-N11 ------

func TestConcurrentUpdateIsRejected(t *testing.T) {
	// AC-09, FR-18, TC-N11 — a segunda escrita sobre a mesma versão é rejeitada.
	h := newHarness(t)
	p := h.createPlan()

	a, b := "primeira", "segunda"
	if _, err := h.svc.Update(h.ctx(), h.ana, p.ID, plans.UpdateInput{
		ExpectedVersion: 1,
		Patch:           lessonplan.Patch{Info: &lessonplan.InfoPatch{Title: &a}},
	}); err != nil {
		t.Fatalf("primeira escrita: %v", err)
	}

	_, err := h.svc.Update(h.ctx(), h.ana, p.ID, plans.UpdateInput{
		ExpectedVersion: 1, // desatualizado
		Patch:           lessonplan.Patch{Info: &lessonplan.InfoPatch{Title: &b}},
	})
	wantCode(t, err, lessonplan.CodeVersionConflict)

	current, _ := h.svc.Get(h.ctx(), h.ana, p.ID)
	if current.Info.Title != "primeira" {
		t.Errorf("título = %q, a escrita perdida sobrescreveu a primeira", current.Info.Title)
	}
}

// --------------------------------------------------- TC-N09, TC-N10 ---------

func TestUpdateBlockedByStatus(t *testing.T) {
	h := newHarness(t)
	title := "x"
	patch := lessonplan.Patch{Info: &lessonplan.InfoPatch{Title: &title}}

	// TC-N09 — arquivado é somente leitura (ST-06).
	archived := h.createPlan()
	if _, err := h.svc.Archive(h.ctx(), h.ana, archived.ID); err != nil {
		t.Fatalf("Archive: %v", err)
	}
	_, err := h.svc.Update(h.ctx(), h.ana, archived.ID, plans.UpdateInput{ExpectedVersion: 1, Patch: patch})
	wantCode(t, err, lessonplan.CodeConflict)

	// TC-N10 — lixeira bloqueia edição (ST-05).
	trashed := h.createPlan()
	if _, err := h.svc.Trash(h.ctx(), h.ana, trashed.ID); err != nil {
		t.Fatalf("Trash: %v", err)
	}
	_, err = h.svc.Update(h.ctx(), h.ana, trashed.ID, plans.UpdateInput{ExpectedVersion: 1, Patch: patch})
	wantCode(t, err, lessonplan.CodeConflict)
}

// ------------------------------------------------------- AC-05, TC-F05 ------

func TestPublish(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()

	_, err := h.svc.Publish(h.ctx(), h.ana, p.ID)
	wantCode(t, err, lessonplan.CodeForbidden)

	h.submit(p.ID)
	published, err := h.svc.Approve(h.ctx(), h.coord, p.ID)
	if err != nil {
		t.Fatalf("Approve: %v", err)
	}
	if published.Status != lessonplan.StatusPublished || published.PublishedAt == nil {
		t.Errorf("status = %q, publishedAt = %v", published.Status, published.PublishedAt)
	}
	if published.Version != 2 {
		t.Errorf("version = %d, quer 2 (o histórico registra a aprovação)", published.Version)
	}

	versions, _ := h.svc.Versions(h.ctx(), h.ana, p.ID)
	if len(versions) != 2 || versions[0].Reason != lessonplan.ReasonApproved {
		t.Errorf("histórico = %+v", versions)
	}

	var approved bool
	for _, e := range h.events.Events {
		if e.Name == "lesson.saved" && e.Props["action"] == "approved" {
			if e.Props["by_role"] != string(lessonplan.RoleCoordinator) {
				t.Errorf("by_role = %v, quer coordenador", e.Props["by_role"])
			}
			if e.Props["status"] != string(lessonplan.StatusPublished) {
				t.Errorf("status = %v, quer published", e.Props["status"])
			}
			approved = true
			break
		}
	}
	if !approved {
		t.Errorf("eventos = %+v, quer lesson.saved com action=approved", h.events.Events)
	}
}

func TestApproveByProfessorIsDenied(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	_, err := h.svc.Approve(h.ctx(), h.ana, p.ID)
	wantCode(t, err, lessonplan.CodeForbidden)
}

func TestApproveAlreadyPublishedIsConflict(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	h.submit(p.ID)
	if _, err := h.svc.Approve(h.ctx(), h.coord, p.ID); err != nil {
		t.Fatalf("Approve: %v", err)
	}
	_, err := h.svc.Approve(h.ctx(), h.coord, p.ID)
	wantCode(t, err, lessonplan.CodeConflict)
}

func TestApproveArchivedOrTrashedIsConflict(t *testing.T) {
	h := newHarness(t)

	archived := h.createPlan()
	if _, err := h.svc.Archive(h.ctx(), h.ana, archived.ID); err != nil {
		t.Fatalf("Archive: %v", err)
	}
	_, err := h.svc.Approve(h.ctx(), h.coord, archived.ID)
	wantCode(t, err, lessonplan.CodeConflict)

	trashed := h.createPlan()
	if _, err := h.svc.Trash(h.ctx(), h.ana, trashed.ID); err != nil {
		t.Fatalf("Trash: %v", err)
	}
	_, err = h.svc.Approve(h.ctx(), h.coord, trashed.ID)
	wantCode(t, err, lessonplan.CodeConflict)
}

// ------------------------------------------ AC-06, TC-F08, TC-F09, TC-N04 ---

func TestExportTrashedPlanIsConflict(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	if _, err := h.svc.Trash(h.ctx(), h.ana, p.ID); err != nil {
		t.Fatal(err)
	}
	_, err := h.svc.Export(h.ctx(), h.ana, p.ID, lessonplan.ExportMarkdown)
	wantCode(t, err, lessonplan.CodeConflict)
}

func TestShareTrashedPlanIsConflict(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	if _, err := h.svc.Trash(h.ctx(), h.ana, p.ID); err != nil {
		t.Fatal(err)
	}
	_, err := h.svc.Share(h.ctx(), h.ana, p.ID, plans.ShareInput{
		Target: lessonplan.ShareTargetUser, TargetID: h.bruno.UserID, Access: lessonplan.ShareAccessView,
	})
	wantCode(t, err, lessonplan.CodeConflict)
}

func TestExportFormats(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()

	for _, format := range []lessonplan.ExportFormat{
		lessonplan.ExportJSON, lessonplan.ExportMarkdown, lessonplan.ExportHTML,
	} {
		out, err := h.svc.Export(h.ctx(), h.ana, p.ID, format)
		if err != nil {
			t.Fatalf("Export(%s): %v", format, err)
		}
		if len(out.Body) == 0 {
			t.Errorf("Export(%s): corpo vazio", format)
		}
		if !strings.Contains(string(out.Body), "Revolução Francesa") {
			t.Errorf("Export(%s): não contém o título", format)
		}
		if out.Filename == "" || out.ContentType == "" {
			t.Errorf("Export(%s): metadados faltando (%q, %q)", format, out.Filename, out.ContentType)
		}
	}

	// O markdown precisa ter as seções do PRD §8.
	md, _ := h.svc.Export(h.ctx(), h.ana, p.ID, lessonplan.ExportMarkdown)
	for _, want := range []string{"# Revolução Francesa", "## Objetivos", "## Desenvolvimento da aula"} {
		if !strings.Contains(string(md.Body), want) {
			t.Errorf("markdown sem %q", want)
		}
	}

	// O HTML precisa escapar conteúdo — não podemos injetar tag via título.
	inject := "<script>alert(1)</script>"
	if _, err := h.svc.Update(h.ctx(), h.ana, p.ID, plans.UpdateInput{
		ExpectedVersion: 1,
		Patch:           lessonplan.Patch{Info: &lessonplan.InfoPatch{Title: &inject}},
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	htmlOut, _ := h.svc.Export(h.ctx(), h.ana, p.ID, lessonplan.ExportHTML)
	if strings.Contains(string(htmlOut.Body), "<script>") {
		t.Error("o HTML exportado não escapou o título")
	}

	if !h.events.Has("lesson.exported") {
		t.Errorf("eventos = %v, quer lesson.exported", h.events.Names())
	}
}

func TestExportUnsupportedFormat(t *testing.T) {
	// TC-N04 — docx e Google Docs estão fora de escopo (spec.md §9).
	h := newHarness(t)
	p := h.createPlan()
	for _, format := range []lessonplan.ExportFormat{"docx", "gdoc", ""} {
		_, err := h.svc.Export(h.ctx(), h.ana, p.ID, format)
		if lessonplan.CodeOf(err) != lessonplan.CodeUnsupportedExportFormat {
			t.Errorf("format %q: quer unsupported_export_format, veio %v", format, lessonplan.CodeOf(err))
		}
	}
}

func TestExportHTMLRendersNewlines(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()

	notes := "Preparação prévia: separar material.\\n\\nObjetos do cotidiano: trazer caixas.\n\nCuidados de linguagem."
	stages := []lessonplan.Stage{{
		Name:            "Introdução",
		DurationMinutes: 10,
		Description:     "Conversa inicial.\\nPerguntar o que já sabem.",
	}}
	if _, err := h.svc.Update(h.ctx(), h.ana, p.ID, plans.UpdateInput{
		ExpectedVersion: 1,
		Patch: lessonplan.Patch{
			Content: &lessonplan.ContentPatch{
				Notes:  &notes,
				Stages: &stages,
			},
		},
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}

	out, err := h.svc.Export(h.ctx(), h.ana, p.ID, lessonplan.ExportHTML)
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	body := string(out.Body)
	if strings.Contains(body, `\n`) {
		t.Fatalf("HTML ainda contém \\n literal:\n%s", body)
	}
	if !strings.Contains(body, "<br") && !strings.Contains(body, "</p>") {
		t.Fatal("HTML sem quebra de linha estruturada")
	}
	if !strings.Contains(body, "Preparação prévia") || !strings.Contains(body, "Objetos do cotidiano") {
		t.Fatal("conteúdo das notas ausente no HTML")
	}
}

// ------------------------------------------------------- AC-07, TC-F06 ------

func TestDuplicate(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	h.submit(p.ID)
	if _, err := h.svc.Approve(h.ctx(), h.coord, p.ID); err != nil {
		t.Fatal(err)
	}

	dup, err := h.svc.Duplicate(h.ctx(), h.ana, p.ID)
	if err != nil {
		t.Fatalf("Duplicate: %v", err)
	}
	if dup.ID == p.ID {
		t.Fatal("a cópia reusou o ID do original")
	}
	if dup.Status != lessonplan.StatusDraft {
		t.Errorf("status = %q, quer draft", dup.Status)
	}
	if dup.Origin != lessonplan.OriginDuplicate || dup.SourcePlanID != p.ID {
		t.Errorf("origem = %q, source = %q", dup.Origin, dup.SourcePlanID)
	}
	if dup.Version != 1 {
		t.Errorf("version = %d, quer 1 (a cópia começa do zero)", dup.Version)
	}
	if dup.Content.Syllabus != p.Content.Syllabus {
		t.Error("o conteúdo não foi copiado")
	}

	versions, _ := h.svc.Versions(h.ctx(), h.ana, dup.ID)
	if len(versions) != 1 || versions[0].Reason != lessonplan.ReasonDuplicated {
		t.Errorf("histórico da cópia = %+v", versions)
	}
	if !h.events.Has("lesson.duplicated") {
		t.Errorf("eventos = %v, quer lesson.duplicated", h.events.Names())
	}
}

func TestDuplicateByCoordinatorIsDenied(t *testing.T) {
	// Coordenador não cria planos — nem por duplicação.
	h := newHarness(t)
	p := h.createPlan()
	h.submit(p.ID) // visível à coordenação, para a negação ser por capacidade
	_, err := h.svc.Duplicate(h.ctx(), h.coord, p.ID)
	wantCode(t, err, lessonplan.CodeForbidden)
}

// --------------------------------- AC-08, TC-F07, TC-F15, TC-N07 ------------

func TestVersionHistory(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()

	// v2: muda a metodologia.
	m2 := "Sala invertida"
	if _, err := h.svc.Update(h.ctx(), h.ana, p.ID, plans.UpdateInput{
		ExpectedVersion: 1,
		Patch:           lessonplan.Patch{Content: &lessonplan.ContentPatch{Methodology: &m2}},
	}); err != nil {
		t.Fatalf("update v2: %v", err)
	}
	// v3: muda de novo.
	m3 := "Gamificação"
	if _, err := h.svc.Update(h.ctx(), h.ana, p.ID, plans.UpdateInput{
		ExpectedVersion: 2,
		Patch:           lessonplan.Patch{Content: &lessonplan.ContentPatch{Methodology: &m3}},
	}); err != nil {
		t.Fatalf("update v3: %v", err)
	}

	// FR-15 — listar, do mais recente para o mais antigo.
	versions, err := h.svc.Versions(h.ctx(), h.ana, p.ID)
	if err != nil {
		t.Fatalf("Versions: %v", err)
	}
	if len(versions) != 3 {
		t.Fatalf("len(versions) = %d, quer 3", len(versions))
	}
	if versions[0].Number != 3 || versions[2].Number != 1 {
		t.Errorf("ordem errada: %d..%d", versions[0].Number, versions[2].Number)
	}
	if versions[0].Author.UserID != h.ana.UserID {
		t.Errorf("autor = %q", versions[0].Author.UserID)
	}

	// FR-15 — recuperar uma versão específica.
	v2, err := h.svc.Version(h.ctx(), h.ana, p.ID, 2)
	if err != nil {
		t.Fatalf("Version(2): %v", err)
	}
	if v2.Content.Methodology != "Sala invertida" {
		t.Errorf("v2.methodology = %q", v2.Content.Methodology)
	}

	// FR-17 — comparar duas versões.
	diff, err := h.svc.DiffVersions(h.ctx(), h.ana, p.ID, 2, 3)
	if err != nil {
		t.Fatalf("DiffVersions: %v", err)
	}
	if len(diff.Changes) != 1 || diff.Changes[0].Field != "content.methodology" {
		t.Errorf("diff = %+v", diff.Changes)
	}

	// FR-16 — restaurar gera uma versão nova, não apaga o histórico.
	restored, err := h.svc.RestoreVersion(h.ctx(), h.ana, p.ID, 2)
	if err != nil {
		t.Fatalf("RestoreVersion: %v", err)
	}
	if restored.Content.Methodology != "Sala invertida" {
		t.Errorf("conteúdo restaurado = %q", restored.Content.Methodology)
	}
	if restored.Version != 4 {
		t.Errorf("version = %d, quer 4 (restaurar é uma alteração)", restored.Version)
	}

	after, _ := h.svc.Versions(h.ctx(), h.ana, p.ID)
	if len(after) != 4 {
		t.Errorf("len(versions) = %d, quer 4 — BR-04 proíbe apagar histórico", len(after))
	}
	if after[0].Reason != "restored:2" {
		t.Errorf("reason = %q, quer restored:2", after[0].Reason)
	}
	if !h.events.Has("lesson.version_restored") {
		t.Errorf("eventos = %v, quer lesson.version_restored", h.events.Names())
	}
}

func TestRestoreNonexistentVersion(t *testing.T) {
	// TC-N07 — restaurar versão inexistente.
	h := newHarness(t)
	p := h.createPlan()
	_, err := h.svc.RestoreVersion(h.ctx(), h.ana, p.ID, 99)
	wantCode(t, err, lessonplan.CodeNotFound)
}

func TestRestoreCurrentVersionConflicts(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	_, err := h.svc.RestoreVersion(h.ctx(), h.ana, p.ID, 1)
	wantCode(t, err, lessonplan.CodeConflict)
}

// ------------------------------------- AC-10, TC-F11, TC-F12, TC-N06 -------

func TestTrashRestoreAndPurge(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()

	// FR-24 — excluir envia para a lixeira.
	trashed, err := h.svc.Trash(h.ctx(), h.ana, p.ID)
	if err != nil {
		t.Fatalf("Trash: %v", err)
	}
	if trashed.Status != lessonplan.StatusTrashed || trashed.PurgeAfter == nil {
		t.Fatalf("status = %q, purgeAfter = %v", trashed.Status, trashed.PurgeAfter)
	}
	if !h.events.Has("lesson.deleted") {
		t.Errorf("eventos = %v, quer lesson.deleted", h.events.Names())
	}

	// Antes dos 30 dias nada é purgado.
	h.clock.Advance(29 * 24 * time.Hour)
	if n, err := h.svc.PurgeTrash(h.ctx(), 10); err != nil || n != 0 {
		t.Fatalf("purga no dia 29: n = %d, err = %v", n, err)
	}
	if _, err := h.svc.Get(h.ctx(), h.ana, p.ID); err != nil {
		t.Fatalf("plano deveria ser recuperável no dia 29: %v", err)
	}

	// FR-24 — restaurar da lixeira.
	restored, err := h.svc.Restore(h.ctx(), h.ana, p.ID)
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if restored.Status != lessonplan.StatusDraft || restored.PurgeAfter != nil {
		t.Errorf("status = %q, purgeAfter = %v", restored.Status, restored.PurgeAfter)
	}
	if !h.events.Has("lesson.restored") {
		t.Errorf("eventos = %v, quer lesson.restored", h.events.Names())
	}

	// FR-25 — depois de 30 dias na lixeira, o plano é purgado e as versões ficam.
	if _, err := h.svc.Trash(h.ctx(), h.ana, p.ID); err != nil {
		t.Fatalf("Trash de novo: %v", err)
	}
	h.clock.Advance(31 * 24 * time.Hour)

	n, err := h.svc.PurgeTrash(h.ctx(), 10)
	if err != nil {
		t.Fatalf("PurgeTrash: %v", err)
	}
	if n != 1 {
		t.Fatalf("purgados = %d, quer 1", n)
	}
	if _, err := h.svc.Get(h.ctx(), h.ana, p.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("plano purgado deveria ser not_found, veio %v", lessonplan.CodeOf(err))
	}

	// BR-04a — purgar apaga também o histórico. A regra original (BR-04) dizia
	// que o histórico nunca é apagado; ela vale para edição e exclusão para a
	// lixeira, não para a exclusão definitiva, que é pedido explícito de apagar
	// os dados. Ver TestAutomaticPurgeAlsoDeletesHistory.
	kept, err := h.repo.ListVersions(h.ctx(), tenant, p.ID)
	if err != nil {
		t.Fatalf("ListVersions: %v", err)
	}
	if len(kept) != 0 {
		t.Errorf("purgar deveria apagar o histórico, sobraram %d versões", len(kept))
	}
}

func TestTrashNonexistentPlan(t *testing.T) {
	// TC-N06 — excluir plano inexistente.
	h := newHarness(t)
	_, err := h.svc.Trash(h.ctx(), h.ana, "lp_nao_existe")
	wantCode(t, err, lessonplan.CodeNotFound)
}

func TestArchiveRoundTrip(t *testing.T) {
	// FR-23, TC-F11 — arquivar e desarquivar.
	h := newHarness(t)
	p := h.createPlan()
	h.submit(p.ID)
	if _, err := h.svc.Approve(h.ctx(), h.coord, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.Archive(h.ctx(), h.ana, p.ID); err != nil {
		t.Fatalf("Archive: %v", err)
	}
	back, err := h.svc.Unarchive(h.ctx(), h.ana, p.ID)
	if err != nil {
		t.Fatalf("Unarchive: %v", err)
	}
	if back.Status != lessonplan.StatusPublished {
		t.Errorf("status = %q, quer published (ST-03)", back.Status)
	}
}

// -------------------------------------------------------------------- TC-N12 --

func TestCrossTenantAccessIsNotFound(t *testing.T) {
	// TC-N12, BR-08, PM-06 — plano de outro tenant é invisível, não "proibido".
	h := newHarness(t)
	p := h.createPlan()

	intruder := lessonplan.Actor{
		UserID: "usr_ana", Name: "Ana de outra escola",
		Role: lessonplan.RoleAdmin, TenantID: otherTenant,
	}
	_, err := h.svc.Get(h.ctx(), intruder, p.ID)
	wantCode(t, err, lessonplan.CodeNotFound)
}

// ------------------------------------------- TC-F10, TC-N08, FR-27..FR-29 ---

func TestShareAndSharedEditorCanEdit(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()

	share, err := h.svc.Share(h.ctx(), h.ana, p.ID, plans.ShareInput{
		Target:   lessonplan.ShareTargetUser,
		TargetID: h.bruno.UserID,
		Access:   lessonplan.ShareAccessEdit,
	})
	if err != nil {
		t.Fatalf("Share: %v", err)
	}
	if share.ID == "" || share.Access != lessonplan.ShareAccessEdit {
		t.Errorf("share = %+v", share)
	}
	if !h.events.Has("lesson.shared") {
		t.Errorf("eventos = %v, quer lesson.shared", h.events.Names())
	}

	// FR-29 — o destinatário em edit consegue editar.
	title := "Editado pelo Bruno"
	if _, err := h.svc.Update(h.ctx(), h.bruno, p.ID, plans.UpdateInput{
		ExpectedVersion: 1,
		Patch:           lessonplan.Patch{Info: &lessonplan.InfoPatch{Title: &title}},
	}); err != nil {
		t.Fatalf("Update pelo destinatário: %v", err)
	}

	// PM-05 — mas não consegue excluir.
	if _, err := h.svc.Trash(h.ctx(), h.bruno, p.ID); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Errorf("Trash pelo destinatário: quer forbidden, veio %v", lessonplan.CodeOf(err))
	}

	// FR-28 — revogar.
	if err := h.svc.Unshare(h.ctx(), h.ana, p.ID, share.ID); err != nil {
		t.Fatalf("Unshare: %v", err)
	}
	if _, err := h.svc.Get(h.ctx(), h.bruno, p.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("depois de revogar deveria ser not_found, veio %v", lessonplan.CodeOf(err))
	}
}

func TestShareViewIsReadOnly(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	if _, err := h.svc.Share(h.ctx(), h.ana, p.ID, plans.ShareInput{
		Target: lessonplan.ShareTargetUser, TargetID: h.bruno.UserID,
		Access: lessonplan.ShareAccessView,
	}); err != nil {
		t.Fatalf("Share: %v", err)
	}

	if _, err := h.svc.Get(h.ctx(), h.bruno, p.ID); err != nil {
		t.Fatalf("destinatário em view deveria visualizar: %v", err)
	}
	title := "x"
	_, err := h.svc.Update(h.ctx(), h.bruno, p.ID, plans.UpdateInput{
		ExpectedVersion: 1,
		Patch:           lessonplan.Patch{Info: &lessonplan.InfoPatch{Title: &title}},
	})
	wantCode(t, err, lessonplan.CodeForbidden)
}

func TestShareWithoutPermission(t *testing.T) {
	// TC-N08 — quem só recebeu acesso não pode repassar.
	h := newHarness(t)
	p := h.createPlan()
	if _, err := h.svc.Share(h.ctx(), h.ana, p.ID, plans.ShareInput{
		Target: lessonplan.ShareTargetUser, TargetID: h.bruno.UserID,
		Access: lessonplan.ShareAccessEdit,
	}); err != nil {
		t.Fatal(err)
	}

	_, err := h.svc.Share(h.ctx(), h.bruno, p.ID, plans.ShareInput{
		Target: lessonplan.ShareTargetUser, TargetID: "usr_carla",
		Access: lessonplan.ShareAccessView,
	})
	wantCode(t, err, lessonplan.CodeForbidden)
}

func TestShareByClassMakesPlanVisible(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	if _, err := h.svc.Share(h.ctx(), h.ana, p.ID, plans.ShareInput{
		Target: lessonplan.ShareTargetClass, TargetID: "cls_8b",
		Access: lessonplan.ShareAccessView,
	}); err != nil {
		t.Fatalf("Share: %v", err)
	}
	// Bruno está em cls_8b.
	if _, err := h.svc.Get(h.ctx(), h.bruno, p.ID); err != nil {
		t.Errorf("compartilhamento por turma deveria alcançar Bruno: %v", err)
	}
}

// ----------------------------------------------------- TC-F13, TC-F14 -------

func TestFavorite(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()

	fav, err := h.svc.SetFavorite(h.ctx(), h.ana, p.ID, true)
	if err != nil {
		t.Fatalf("SetFavorite: %v", err)
	}
	if !fav.Favorite {
		t.Error("favorite não foi aplicado")
	}
	if fav.Version != 1 {
		t.Errorf("version = %d, favoritar não deveria versionar", fav.Version)
	}

	page, err := h.svc.List(h.ctx(), h.ana, lessonplan.Query{FavoriteOnly: true})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(page.Items) != 1 {
		t.Errorf("favoritos = %d, quer 1", len(page.Items))
	}

	if _, err := h.svc.SetFavorite(h.ctx(), h.ana, p.ID, false); err != nil {
		t.Fatalf("SetFavorite(false): %v", err)
	}
	page, _ = h.svc.List(h.ctx(), h.ana, lessonplan.Query{FavoriteOnly: true})
	if len(page.Items) != 0 {
		t.Errorf("favoritos = %d, quer 0", len(page.Items))
	}
}

func TestListFiltersAndSearch(t *testing.T) {
	// FR-19, FR-20, TC-F14.
	h := newHarness(t)
	hist := h.createPlan() // História, 9º ano, cls_9a

	mat, err := h.svc.Create(h.ctx(), h.ana, plans.CreateInput{
		Info: lessonplan.Info{Title: "Frações", Subject: "Matemática", Grade: "7º ano"},
		Content: lessonplan.Content{
			Skills: []lessonplan.BNCCRef{{Code: "EF07MA05", Description: "Frações equivalentes"}},
		},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	cases := []struct {
		name  string
		query lessonplan.Query
		want  []string
	}{
		{"sem filtro", lessonplan.Query{}, []string{hist.ID, mat.ID}},
		{"por disciplina", lessonplan.Query{Subject: "Matemática"}, []string{mat.ID}},
		{"disciplina case-insensitive", lessonplan.Query{Subject: "matemática"}, []string{mat.ID}},
		{"por série", lessonplan.Query{Grade: "9º ano"}, []string{hist.ID}},
		{"por turma", lessonplan.Query{ClassID: "cls_9a"}, []string{hist.ID}},
		{"por ano letivo", lessonplan.Query{Year: 2026}, []string{hist.ID, mat.ID}},
		{"ano sem plano", lessonplan.Query{Year: 2025}, nil},
		{"busca por prosa", lessonplan.Query{Text: "revolução"}, []string{hist.ID}},
		{"busca por código BNCC", lessonplan.Query{Text: "EF07MA05"}, []string{mat.ID}},
		{"busca por código minúsculo", lessonplan.Query{Text: "ef07ma05"}, []string{mat.ID}},
		{"busca sem resultado", lessonplan.Query{Text: "fotossíntese"}, nil},
	}

	for _, c := range cases {
		page, err := h.svc.List(h.ctx(), h.ana, c.query)
		if err != nil {
			t.Fatalf("%s: List: %v", c.name, err)
		}
		got := map[string]bool{}
		for _, p := range page.Items {
			got[p.ID] = true
		}
		if len(got) != len(c.want) {
			t.Errorf("%s: %d resultado(s), quer %d", c.name, len(got), len(c.want))
			continue
		}
		for _, id := range c.want {
			if !got[id] {
				t.Errorf("%s: falta o plano %s", c.name, id)
			}
		}
	}
}

func TestListHidesArchivedAndTrashedByDefault(t *testing.T) {
	// FR-19 — sem status explícito, arquivados e lixeira ficam fora.
	h := newHarness(t)
	visible := h.createPlan()
	archived := h.createPlan()
	trashed := h.createPlan()

	if _, err := h.svc.Archive(h.ctx(), h.ana, archived.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.Trash(h.ctx(), h.ana, trashed.ID); err != nil {
		t.Fatal(err)
	}

	page, _ := h.svc.List(h.ctx(), h.ana, lessonplan.Query{})
	if len(page.Items) != 1 || page.Items[0].ID != visible.ID {
		t.Errorf("padrão devolveu %d itens", len(page.Items))
	}

	page, _ = h.svc.List(h.ctx(), h.ana, lessonplan.Query{Statuses: []lessonplan.Status{lessonplan.StatusTrashed}})
	if len(page.Items) != 1 || page.Items[0].ID != trashed.ID {
		t.Error("filtro explícito de lixeira não devolveu o plano")
	}
}

func TestListSharedOnly(t *testing.T) {
	// FR-19 — "compartilhados comigo" exclui os próprios planos.
	h := newHarness(t)
	own := h.createPlan()

	shared, err := h.svc.Create(h.ctx(), h.ana, plans.CreateInput{
		Info: lessonplan.Info{Title: "Compartilhado"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.Share(h.ctx(), h.ana, shared.ID, plans.ShareInput{
		Target: lessonplan.ShareTargetUser, TargetID: h.bruno.UserID,
		Access: lessonplan.ShareAccessView,
	}); err != nil {
		t.Fatal(err)
	}

	page, err := h.svc.List(h.ctx(), h.bruno, lessonplan.Query{SharedOnly: true})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != shared.ID {
		t.Errorf("compartilhados comigo = %d itens", len(page.Items))
	}

	page, _ = h.svc.List(h.ctx(), h.ana, lessonplan.Query{SharedOnly: true})
	if len(page.Items) != 0 {
		t.Error("os próprios planos não são 'compartilhados comigo'")
	}
	_ = own
}

func TestListPagination(t *testing.T) {
	// FR-21 — paginação por cursor, sem perder nem repetir item.
	h := newHarness(t)
	created := map[string]bool{}
	for i := 0; i < 5; i++ {
		h.clock.Advance(time.Minute) // updated_at distinto por plano
		p, err := h.svc.Create(h.ctx(), h.ana, plans.CreateInput{
			Info: lessonplan.Info{Title: "Plano"},
		})
		if err != nil {
			t.Fatal(err)
		}
		created[p.ID] = true
	}

	seen := map[string]bool{}
	cursor := ""
	for page := 0; page < 10; page++ {
		c, err := lessonplan.DecodeCursor(cursor)
		if err != nil {
			t.Fatalf("DecodeCursor: %v", err)
		}
		res, err := h.svc.List(h.ctx(), h.ana, lessonplan.Query{Limit: 2, Cursor: c})
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if res.Total != 5 {
			t.Errorf("total = %d, quer 5", res.Total)
		}
		for _, p := range res.Items {
			if seen[p.ID] {
				t.Errorf("plano %s repetido entre páginas", p.ID)
			}
			seen[p.ID] = true
		}
		if res.NextCursor == "" {
			break
		}
		cursor = res.NextCursor
	}
	if len(seen) != 5 {
		t.Errorf("paginação devolveu %d de 5 planos", len(seen))
	}
}

// ---------------------------------------------- TC-F16, TC-F17, FR-31..34 ---

func TestAIActionOnSection(t *testing.T) {
	// TC-F16, FR-31 — ação de IA sobre uma seção gera nova versão.
	h := newHarness(t)
	p := h.createPlan()

	res, err := h.svc.ApplyAI(h.ctx(), h.ana, p.ID, plans.AIInput{
		Action:          lessonplan.ActionSimplify,
		Section:         lessonplan.SectionStages,
		ExpectedVersion: 1,
	})
	if err != nil {
		t.Fatalf("ApplyAI: %v", err)
	}
	if res.Plan == nil {
		t.Fatal("ação de transformação deveria devolver o plano")
	}
	if res.Plan.Version != 2 {
		t.Errorf("version = %d, quer 2", res.Plan.Version)
	}
	if !strings.HasPrefix(res.Plan.Content.Stages[0].Description, "[simplify]") {
		t.Errorf("a seção alvo não foi transformada: %q", res.Plan.Content.Stages[0].Description)
	}
	if res.Summary == "" {
		t.Error("resumo vazio")
	}

	versions, _ := h.svc.Versions(h.ctx(), h.ana, p.ID)
	if versions[0].Reason != "ai:simplify" {
		t.Errorf("reason = %q, quer ai:simplify", versions[0].Reason)
	}
}

func TestAIGenerateActionsReplaceSections(t *testing.T) {
	// FR-32 — ações que inserem conteúdo.
	h := newHarness(t)

	cases := []struct {
		action lessonplan.AIAction
		check  func(*lessonplan.Plan) bool
	}{
		{lessonplan.ActionGenerateRubric, func(p *lessonplan.Plan) bool { return len(p.Content.Assessment) == 2 }},
		{lessonplan.ActionGenerateMaterialsList, func(p *lessonplan.Plan) bool { return len(p.Content.Resources) == 4 }},
		{lessonplan.ActionGenerateHomework, func(p *lessonplan.Plan) bool { return p.Content.Homework != "" }},
		{lessonplan.ActionGenerateExercises, func(p *lessonplan.Plan) bool { return len(p.Content.Activities) == 1 }},
		{lessonplan.ActionInsertDynamic, func(p *lessonplan.Plan) bool { return len(p.Content.Stages) == 3 }},
	}

	for _, c := range cases {
		p := h.createPlan()
		res, err := h.svc.ApplyAI(h.ctx(), h.ana, p.ID, plans.AIInput{
			Action: c.action, ExpectedVersion: 1,
		})
		if err != nil {
			t.Fatalf("%s: %v", c.action, err)
		}
		if !c.check(res.Plan) {
			t.Errorf("%s: conteúdo esperado não apareceu", c.action)
		}
	}
}

func TestAIHandoffDoesNotTouchPlan(t *testing.T) {
	// TC-F17, FR-33 — ações delegadas devolvem semente e não alteram o plano.
	h := newHarness(t)
	p := h.createPlan()

	for _, action := range []lessonplan.AIAction{
		lessonplan.ActionGenerateSlides, lessonplan.ActionGenerateAssessment,
	} {
		res, err := h.svc.ApplyAI(h.ctx(), h.ana, p.ID, plans.AIInput{Action: action})
		if err != nil {
			t.Fatalf("%s: %v", action, err)
		}
		if res.Handoff == nil {
			t.Fatalf("%s: handoff nulo", action)
		}
		if res.Plan != nil {
			t.Errorf("%s: não deveria devolver plano alterado", action)
		}
		if res.Handoff.Module != action.HandoffModule() {
			t.Errorf("%s: module = %q", action, res.Handoff.Module)
		}
		if res.Handoff.Seed.SourcePlanID != p.ID {
			t.Errorf("%s: seed sem o plano de origem", action)
		}
	}

	// FR-33 — o plano permanece na versão original e a IA não foi chamada.
	after, _ := h.svc.Get(h.ctx(), h.ana, p.ID)
	if after.Version != 1 {
		t.Errorf("version = %d, quer 1 — handoff não altera o plano", after.Version)
	}
	if h.ai.TransformCalls != 0 {
		t.Errorf("handoff chamou a IA %d vez(es); deveria ser determinístico (D7)", h.ai.TransformCalls)
	}
}

func TestAIFailureLeavesPlanIntact(t *testing.T) {
	// FR-34 — falha da IA não altera o plano nem cria versão.
	h := newHarness(t)
	p := h.createPlan()
	h.ai.Err = ai.ErrUnavailable

	_, err := h.svc.ApplyAI(h.ctx(), h.ana, p.ID, plans.AIInput{
		Action: lessonplan.ActionSimplify, ExpectedVersion: 1,
	})
	wantCode(t, err, lessonplan.CodeAIUnavailable)

	after, _ := h.svc.Get(h.ctx(), h.ana, p.ID)
	if after.Version != 1 {
		t.Errorf("version = %d, quer 1", after.Version)
	}
	versions, _ := h.svc.Versions(h.ctx(), h.ana, p.ID)
	if len(versions) != 1 {
		t.Errorf("len(versions) = %d, quer 1", len(versions))
	}
}

func TestAIRejectsUnknownAction(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	_, err := h.svc.ApplyAI(h.ctx(), h.ana, p.ID, plans.AIInput{
		Action: "telepatia", ExpectedVersion: 1,
	})
	wantCode(t, err, lessonplan.CodeValidation)
}

func TestAIRequiresEditPermission(t *testing.T) {
	// PM-02 — coordenador não edita, então não aplica IA.
	h := newHarness(t)
	p := h.createPlan()
	h.submit(p.ID) // visível à coordenação, para a negação ser por capacidade
	_, err := h.svc.ApplyAI(h.ctx(), h.coord, p.ID, plans.AIInput{
		Action: lessonplan.ActionSimplify, ExpectedVersion: 1,
	})
	wantCode(t, err, lessonplan.CodeForbidden)
}

// -------------------------------------------------------------------- TC-F18 --

func TestOnboarding(t *testing.T) {
	// FR-26 — primeiro acesso conta planos próprios, lixeira incluída.
	h := newHarness(t)

	ob, err := h.svc.Onboarding(h.ctx(), h.ana)
	if err != nil {
		t.Fatalf("Onboarding: %v", err)
	}
	if !ob.FirstAccess || ob.OwnedPlanCount != 0 {
		t.Errorf("antes de criar: %+v", ob)
	}

	p := h.createPlan()
	ob, _ = h.svc.Onboarding(h.ctx(), h.ana)
	if ob.FirstAccess || ob.OwnedPlanCount != 1 {
		t.Errorf("depois de criar: %+v", ob)
	}

	// Excluir não devolve o professor ao onboarding.
	if _, err := h.svc.Trash(h.ctx(), h.ana, p.ID); err != nil {
		t.Fatal(err)
	}
	ob, _ = h.svc.Onboarding(h.ctx(), h.ana)
	if ob.FirstAccess {
		t.Error("quem excluiu tudo não deveria voltar ao onboarding")
	}

	// Outro professor continua no primeiro acesso.
	ob, _ = h.svc.Onboarding(h.ctx(), h.bruno)
	if !ob.FirstAccess {
		t.Error("Bruno ainda não criou planos")
	}
}

// -------------------------------------------------------------------- FR-35 --

func TestAnalyticsEventCoverage(t *testing.T) {
	// FR-35 — os dez eventos do PRD §20 são emitidos.
	h := newHarness(t)

	p := h.createPlan()                             // created
	_, _ = h.svc.Generate(h.ctx(), h.ana, wizard()) // generated_ai
	title := "editado"
	if _, err := h.svc.Update(h.ctx(), h.ana, p.ID, plans.UpdateInput{
		ExpectedVersion: 1,
		Patch:           lessonplan.Patch{Info: &lessonplan.InfoPatch{Title: &title}},
	}); err != nil { // updated + saved
		t.Fatal(err)
	}
	if _, err := h.svc.Export(h.ctx(), h.ana, p.ID, lessonplan.ExportMarkdown); err != nil { // exported
		t.Fatal(err)
	}
	if _, err := h.svc.Share(h.ctx(), h.ana, p.ID, plans.ShareInput{
		Target: lessonplan.ShareTargetUser, TargetID: h.bruno.UserID,
		Access: lessonplan.ShareAccessView,
	}); err != nil { // shared
		t.Fatal(err)
	}
	if _, err := h.svc.Duplicate(h.ctx(), h.ana, p.ID); err != nil { // duplicated
		t.Fatal(err)
	}
	if _, err := h.svc.RestoreVersion(h.ctx(), h.ana, p.ID, 1); err != nil { // version_restored
		t.Fatal(err)
	}
	if _, err := h.svc.Trash(h.ctx(), h.ana, p.ID); err != nil { // deleted
		t.Fatal(err)
	}
	if _, err := h.svc.Restore(h.ctx(), h.ana, p.ID); err != nil { // restored
		t.Fatal(err)
	}

	for _, name := range []string{
		"lesson.created", "lesson.generated_ai", "lesson.saved", "lesson.updated",
		"lesson.deleted", "lesson.exported", "lesson.shared", "lesson.duplicated",
		"lesson.restored", "lesson.version_restored",
	} {
		if !h.events.Has(name) {
			t.Errorf("evento %s não foi emitido", name)
		}
	}
}

// ---------------------------------------------------- FR-37, BR-04a ----------

func TestPurgeDeletesPlanAndHistory(t *testing.T) {
	// FR-37 — exclusão definitiva apaga o plano E o histórico.
	h := newHarness(t)
	p := h.createPlan()

	// Gera uma segunda versão, para haver histórico de verdade.
	title := "editado"
	if _, err := h.svc.Update(h.ctx(), h.ana, p.ID, plans.UpdateInput{
		ExpectedVersion: 1,
		Patch:           lessonplan.Patch{Info: &lessonplan.InfoPatch{Title: &title}},
	}); err != nil {
		t.Fatal(err)
	}
	if versions, _ := h.svc.Versions(h.ctx(), h.ana, p.ID); len(versions) != 2 {
		t.Fatalf("esperava 2 versões antes de purgar, veio %d", len(versions))
	}

	// Só depois da lixeira.
	if err := h.svc.Purge(h.ctx(), h.ana, p.ID); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("purgar plano ativo: quer conflict, veio %v", lessonplan.CodeOf(err))
	}

	if _, err := h.svc.Trash(h.ctx(), h.ana, p.ID); err != nil {
		t.Fatal(err)
	}
	if err := h.svc.Purge(h.ctx(), h.ana, p.ID); err != nil {
		t.Fatalf("Purge: %v", err)
	}

	if _, err := h.svc.Get(h.ctx(), h.ana, p.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("plano purgado deveria ser not_found, veio %v", lessonplan.CodeOf(err))
	}
	kept, err := h.repo.ListVersions(h.ctx(), tenant, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(kept) != 0 {
		t.Errorf("BR-04a: o histórico deveria ter sido apagado, sobraram %d versões", len(kept))
	}

	if !h.events.Has("lesson.deleted") {
		t.Errorf("eventos = %v, quer lesson.deleted", h.events.Names())
	}
}

func TestPurgeIsOwnerOrAdminOnly(t *testing.T) {
	// PM-05 — exclusão definitiva segue a mesma regra da exclusão.
	h := newHarness(t)
	p := h.createPlan()
	if _, err := h.svc.Share(h.ctx(), h.ana, p.ID, plans.ShareInput{
		Target: lessonplan.ShareTargetUser, TargetID: h.bruno.UserID,
		Access: lessonplan.ShareAccessEdit,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.Trash(h.ctx(), h.ana, p.ID); err != nil {
		t.Fatal(err)
	}

	// Destinatário em edit não apaga em definitivo.
	if err := h.svc.Purge(h.ctx(), h.bruno, p.ID); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Errorf("destinatário: quer forbidden, veio %v", lessonplan.CodeOf(err))
	}
	// Coordenador também não.
	if err := h.svc.Purge(h.ctx(), h.coord, p.ID); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Errorf("coordenador: quer forbidden, veio %v", lessonplan.CodeOf(err))
	}
	// Administrador sim.
	if err := h.svc.Purge(h.ctx(), h.root, p.ID); err != nil {
		t.Errorf("administrador deveria poder purgar: %v", err)
	}
}

func TestPurgeCrossTenantIsNotFound(t *testing.T) {
	// BR-08, PM-06 — nem para apagar se atravessa o tenant.
	h := newHarness(t)
	p := h.createPlan()
	if _, err := h.svc.Trash(h.ctx(), h.ana, p.ID); err != nil {
		t.Fatal(err)
	}
	intruder := lessonplan.Actor{
		UserID: "usr_root", Role: lessonplan.RoleAdmin, TenantID: otherTenant,
	}
	if err := h.svc.Purge(h.ctx(), intruder, p.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("quer not_found, veio %v", lessonplan.CodeOf(err))
	}
}

func TestEmptyTrashPurgesOnlyOwnTrashedPlans(t *testing.T) {
	// FR-37 — esvaziar a lixeira não é atalho para contornar PM-05.
	h := newHarness(t)

	mine := h.createPlan()
	alsoMine := h.createPlan()
	active := h.createPlan()

	// Plano de outro professor, compartilhado com a Ana em edit e na lixeira dele.
	theirs, err := h.svc.Create(h.ctx(), h.bruno, plans.CreateInput{
		Info: lessonplan.Info{Title: "Do Bruno"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.Share(h.ctx(), h.bruno, theirs.ID, plans.ShareInput{
		Target: lessonplan.ShareTargetUser, TargetID: h.ana.UserID,
		Access: lessonplan.ShareAccessEdit,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.Trash(h.ctx(), h.bruno, theirs.ID); err != nil {
		t.Fatal(err)
	}

	for _, p := range []*lessonplan.Plan{mine, alsoMine} {
		if _, err := h.svc.Trash(h.ctx(), h.ana, p.ID); err != nil {
			t.Fatal(err)
		}
	}

	n, err := h.svc.EmptyTrash(h.ctx(), h.ana)
	if err != nil {
		t.Fatalf("EmptyTrash: %v", err)
	}
	if n != 2 {
		t.Errorf("purgados = %d, quer 2 (só os da Ana)", n)
	}

	// Os dela sumiram.
	for _, p := range []*lessonplan.Plan{mine, alsoMine} {
		if _, err := h.svc.Get(h.ctx(), h.ana, p.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
			t.Errorf("plano %s deveria ter sido purgado", p.ID)
		}
	}
	// O ativo continua.
	if _, err := h.svc.Get(h.ctx(), h.ana, active.ID); err != nil {
		t.Errorf("plano ativo não deveria ser afetado: %v", err)
	}
	// O do Bruno continua na lixeira dele.
	if _, err := h.svc.Get(h.ctx(), h.bruno, theirs.ID); err != nil {
		t.Errorf("plano do Bruno não deveria ser purgado pela Ana: %v", err)
	}
}

func TestEmptyTrashOnEmptyTrashIsNoop(t *testing.T) {
	h := newHarness(t)
	h.createPlan()
	n, err := h.svc.EmptyTrash(h.ctx(), h.ana)
	if err != nil {
		t.Fatalf("EmptyTrash: %v", err)
	}
	if n != 0 {
		t.Errorf("purgados = %d, quer 0", n)
	}
}

func TestAutomaticPurgeAlsoDeletesHistory(t *testing.T) {
	// BR-04a — a purga automática dos 30 dias tem a mesma semântica da manual.
	// Sem isso, "purga" significaria duas coisas diferentes no mesmo módulo.
	h := newHarness(t)
	p := h.createPlan()
	if _, err := h.svc.Trash(h.ctx(), h.ana, p.ID); err != nil {
		t.Fatal(err)
	}

	h.clock.Advance(31 * 24 * time.Hour)
	if n, err := h.svc.PurgeTrash(h.ctx(), 10); err != nil || n != 1 {
		t.Fatalf("PurgeTrash: n = %d, err = %v", n, err)
	}

	kept, err := h.repo.ListVersions(h.ctx(), tenant, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(kept) != 0 {
		t.Errorf("histórico deveria ter sido apagado, sobraram %d versões", len(kept))
	}
}

func TestFavoriteIsOwnerOnly(t *testing.T) {
	// M8: quem só via o plano ligava a estrela do dono.
	h := newHarness(t)
	p := h.createPlan()
	if _, err := h.svc.Share(h.ctx(), h.ana, p.ID, plans.ShareInput{
		Target: lessonplan.ShareTargetUser, TargetID: h.bruno.UserID, Access: lessonplan.ShareAccessEdit,
	}); err != nil {
		t.Fatal(err)
	}
	h.submit(p.ID) // visível à coordenação, para a negação ser por capacidade
	for name, actor := range map[string]lessonplan.Actor{"coordenadora": h.coord, "colega com edição": h.bruno} {
		_, err := h.svc.SetFavorite(h.ctx(), actor, p.ID, true)
		wantCode(t, err, lessonplan.CodeForbidden)
		yes := true
		current, _ := h.svc.Get(h.ctx(), h.ana, p.ID)
		_, err = h.svc.Update(h.ctx(), actor, p.ID, plans.UpdateInput{
			ExpectedVersion: current.Version, Patch: lessonplan.Patch{Favorite: &yes},
		})
		if lessonplan.CodeOf(err) == "" {
			t.Errorf("%s favoritou pelo PATCH", name)
		}
	}
	got, _ := h.svc.Get(h.ctx(), h.ana, p.ID)
	if got.Favorite {
		t.Fatal("o plano da Ana ficou favoritado por outra pessoa")
	}
	if _, err := h.svc.SetFavorite(h.ctx(), h.ana, p.ID, true); err != nil {
		t.Fatalf("a dona deveria favoritar: %v", err)
	}
}

func TestClarify(t *testing.T) {
	h := newHarness(t)
	out, err := h.svc.Clarify(h.ctx(), h.ana, wizard())
	if err != nil || len(out.Questions) != 2 || h.ai.ClarifyCalls != 1 {
		t.Fatalf("Clarify = %+v err=%v calls=%d", out, err, h.ai.ClarifyCalls)
	}
	// Plano anual não pergunta (e não gasta IA).
	if out, err := h.svc.Clarify(h.ctx(), h.ana, annualWizard(lessonplan.PeriodBimester)); err != nil || len(out.Questions) != 0 || h.ai.ClarifyCalls != 1 {
		t.Fatalf("anual: %+v err=%v calls=%d", out, err, h.ai.ClarifyCalls)
	}
	// Falsificação: coordenação não gera plano nem pergunta, e briefing inválido não chama a IA.
	if _, err := h.svc.Clarify(h.ctx(), h.coord, wizard()); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Errorf("coordenação: %v", err)
	}
	if _, err := h.svc.Clarify(h.ctx(), h.ana, lessonplan.WizardInput{Grade: "9º ano"}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Errorf("sem disciplina: %v", err)
	}
	if h.ai.ClarifyCalls != 1 {
		t.Errorf("recusas chamaram a IA: %d", h.ai.ClarifyCalls)
	}
}
