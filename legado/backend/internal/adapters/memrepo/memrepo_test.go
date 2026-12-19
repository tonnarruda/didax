package memrepo_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	domainsettings "github.com/tonnarruda/didax/backend/internal/domain/settings"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

const (
	tenant = "sch_test"
	other  = "sch_outro"
)

var t0 = time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)

func setup() *memrepo.Repo { return memrepo.New() }

func professor(id string, classes ...string) lessonplan.Actor {
	return lessonplan.Actor{
		UserID: id, Name: id, Role: lessonplan.RoleProfessor,
		TenantID: tenant, ClassIDs: classes,
	}
}

func newPlan(id, owner, title string) *lessonplan.Plan {
	p := &lessonplan.Plan{
		ID: id, TenantID: tenant, OwnerID: owner,
		Status: lessonplan.StatusDraft, Origin: lessonplan.OriginManual,
		Version: 1, Revision: 1, Year: 2026,
		Info: lessonplan.Info{
			Title: title, Subject: "História", Grade: "9º ano",
			ClassIDs: []string{"cls_9a"}, DurationMinutes: 100,
		},
		Content: lessonplan.Content{
			Objectives:   []string{"Identificar as causas"},
			Competencies: []lessonplan.BNCCRef{{Code: "EF09HI03", Description: "Analisar revoluções"}},
			Stages:       []lessonplan.Stage{{Name: "Introdução", DurationMinutes: 20, Description: "x"}},
		},
		CreatedAt: t0, UpdatedAt: t0,
	}
	p.SearchTerms = lessonplan.SearchTerms(p.Info, p.Content, "iluminismo")
	return p
}

func mustInsertPlan(t *testing.T, repo *memrepo.Repo, p *lessonplan.Plan) {
	t.Helper()
	if err := repo.Insert(context.Background(), p); err != nil {
		t.Fatalf("Insert(%s): %v", p.ID, err)
	}
}

func newQuestion(t *testing.T, id, owner string) *question.Question {
	t.Helper()
	q, err := question.New(id, tenant, owner, question.Input{
		Prompt: "Qual a capital?", Type: question.TypeOpen,
		Difficulty: question.DifficultyEasy, Subject: "Geografia", Grade: "6º ano",
		SkillCodes: []string{"EF06GE01"}, Tags: []string{"capitais"},
	}, t0)
	if err != nil {
		t.Fatalf("question.New: %v", err)
	}
	return q
}

func newAssessment(t *testing.T, id, owner string) *assessment.Assessment {
	t.Helper()
	a, err := assessment.New(id, tenant, owner, assessment.Input{
		Title: "Prova 1", Subject: "História", Grade: "9º ano", ClassIDs: []string{"cls_9a"},
		Items: []assessment.AssessmentItem{{
			Prompt: "Explique a Revolução", Type: question.TypeOpen, Points: 1,
		}},
	}, assessment.OriginManual, t0)
	if err != nil {
		t.Fatalf("assessment.New: %v", err)
	}
	return a
}

func newMaterial(t *testing.T, id, owner string) *material.Material {
	t.Helper()
	m, err := material.New(id, tenant, owner, material.Input{
		Title: "Slides Revolução", Type: material.TypeSlides,
		Subject: "História", Grade: "9º ano", ClassIDs: []string{"cls_9a"},
		Outline: []string{"Intro", "Desenvolvimento"},
	}, material.OriginManual, t0)
	if err != nil {
		t.Fatalf("material.New: %v", err)
	}
	return m
}

func newSubmission(t *testing.T, id, owner string) *correction.Submission {
	t.Helper()
	s, err := correction.New(id, tenant, owner, correction.Input{
		AssessmentID: "asm_1", ClassID: "cls_9a", StudentID: "stu_1", StudentName: "João",
		Answers: []correction.Answer{{ItemIndex: 0, Text: "resposta"}},
	}, t0)
	if err != nil {
		t.Fatalf("correction.New: %v", err)
	}
	return s
}

func newEvent(t *testing.T, id, owner, title string, starts, ends time.Time) *calevent.Event {
	t.Helper()
	e, err := calevent.New(id, tenant, owner, title, calevent.KindClass, starts, ends, "cls_9a", "plan", "lp_1", t0)
	if err != nil {
		t.Fatalf("calevent.New: %v", err)
	}
	return e
}

func newClass(t *testing.T, id, owner, name string) *classroom.Class {
	t.Helper()
	c, err := classroom.New(id, tenant, owner, name, "9º ano", "História", t0)
	if err != nil {
		t.Fatalf("classroom.New: %v", err)
	}
	return c
}

// ------------------------------------------------------------------ planos ---

func TestPlanRoundTripAndCloneIsolation(t *testing.T) {
	repo := setup()
	ctx := context.Background()

	want := newPlan("lp_1", "usr_ana", "Revolução Francesa")
	want.Favorite = true
	want.SourcePlanID = "lp_origem"
	want.Origin = lessonplan.OriginAI
	want.WizardInput = &lessonplan.WizardInput{
		Subject: "História", Grade: "9º ano", Theme: "Revolução Francesa",
		KnowledgeObjects: "Entender as causas", DurationMinutes: 100,
		Methodology: lessonplan.MethodologyFlippedClass,
		Language:    lessonplan.LanguagePTBR,
		Skills:      []lessonplan.BNCCRef{{Code: "EF09HI03", Description: "Revoluções"}},
		Attachments: []lessonplan.Attachment{{Name: "mapa.pdf"}},
		WebSearch:   true,
	}
	want.Shares = []lessonplan.Share{{
		ID: "shr_1", Target: lessonplan.ShareTargetUser, TargetID: "usr_bruno",
		Access: lessonplan.ShareAccessEdit, SharedBy: "usr_ana", CreatedAt: t0,
	}}
	pub := t0.Add(time.Hour)
	want.PublishedAt = &pub
	mustInsertPlan(t, repo, want)

	got, err := repo.FindByID(ctx, tenant, want.ID)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	got.Info.Title = "mutado"
	got.Content.Objectives[0] = "mutado"
	got.Shares[0].Access = lessonplan.ShareAccessView

	again, err := repo.FindByID(ctx, tenant, want.ID)
	if err != nil {
		t.Fatalf("FindByID again: %v", err)
	}
	if again.Info.Title != want.Info.Title {
		t.Errorf("mutação vazou: título = %q", again.Info.Title)
	}
	if again.Shares[0].Access != lessonplan.ShareAccessEdit {
		t.Errorf("mutação vazou: share access = %v", again.Shares[0].Access)
	}
}

func TestPlanInsertConflictAndNotFound(t *testing.T) {
	repo := setup()
	ctx := context.Background()
	p := newPlan("lp_1", "usr_ana", "Plano")
	mustInsertPlan(t, repo, p)

	if err := repo.Insert(ctx, p); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Errorf("Insert duplicado: quer conflict, veio %v", err)
	}
	if _, err := repo.FindByID(ctx, other, p.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("outro tenant: quer not_found, veio %v", err)
	}
	if err := repo.Delete(ctx, tenant, "lp_fantasma"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("Delete inexistente: quer not_found, veio %v", err)
	}
}

func TestPlanUpdateOptimisticLock(t *testing.T) {
	repo := setup()
	ctx := context.Background()
	p := newPlan("lp_1", "usr_ana", "Plano")
	mustInsertPlan(t, repo, p)

	first := *p
	first.Revision = 2
	first.Info.Title = "primeira"
	if err := repo.Update(ctx, &first, 1); err != nil {
		t.Fatalf("primeira escrita: %v", err)
	}

	second := *p
	second.Revision = 2
	second.Info.Title = "segunda"
	if lessonplan.CodeOf(repo.Update(ctx, &second, 1)) != lessonplan.CodeVersionConflict {
		t.Fatalf("segunda escrita deveria conflitar")
	}

	got, _ := repo.FindByID(ctx, tenant, p.ID)
	if got.Info.Title != "primeira" {
		t.Errorf("título = %q; escrita perdida sobrescreveu", got.Info.Title)
	}

	ghost := newPlan("lp_fantasma", "usr_ana", "Plano")
	if lessonplan.CodeOf(repo.Update(ctx, ghost, 1)) != lessonplan.CodeNotFound {
		t.Errorf("Update plano inexistente: quer not_found")
	}
}

func TestPlanCountOwnedAndDelete(t *testing.T) {
	repo := setup()
	ctx := context.Background()
	mustInsertPlan(t, repo, newPlan("lp_1", "usr_ana", "A"))
	mustInsertPlan(t, repo, newPlan("lp_2", "usr_ana", "B"))
	mustInsertPlan(t, repo, newPlan("lp_3", "usr_bruno", "C"))

	n, err := repo.CountOwned(ctx, tenant, "usr_ana")
	if err != nil || n != 2 {
		t.Errorf("CountOwned = %d, %v; quer 2", n, err)
	}

	if err := repo.Delete(ctx, tenant, "lp_1"); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.FindByID(ctx, tenant, "lp_1"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("plano apagado ainda encontrado")
	}
}

func TestPlanFindPurgeable(t *testing.T) {
	repo := setup()
	ctx := context.Background()

	fresh := newPlan("lp_ativo", "usr_ana", "Ativo")
	recent := newPlan("lp_recente", "usr_ana", "Recente")
	if err := recent.Trash(t0, 30*24*time.Hour); err != nil {
		t.Fatal(err)
	}
	expired := newPlan("lp_vencido", "usr_ana", "Vencido")
	if err := expired.Trash(t0.Add(-40*24*time.Hour), 30*24*time.Hour); err != nil {
		t.Fatal(err)
	}
	for _, p := range []*lessonplan.Plan{fresh, recent, expired} {
		mustInsertPlan(t, repo, p)
	}

	due, err := repo.FindPurgeable(ctx, t0, 10)
	if err != nil {
		t.Fatalf("FindPurgeable: %v", err)
	}
	if len(due) != 1 || due[0].ID != "lp_vencido" {
		t.Errorf("purgáveis = %+v, quer [lp_vencido]", due)
	}

	many := newPlan("lp_vencido2", "usr_ana", "Vencido 2")
	if err := many.Trash(t0.Add(-40*24*time.Hour), 30*24*time.Hour); err != nil {
		t.Fatal(err)
	}
	mustInsertPlan(t, repo, many)
	limited, err := repo.FindPurgeable(ctx, t0, 1)
	if err != nil || len(limited) != 1 {
		t.Errorf("FindPurgeable limit: len=%d, err=%v", len(limited), err)
	}
}

func TestPlanListVisibilityAndFilters(t *testing.T) {
	repo := setup()
	ctx := context.Background()

	own := newPlan("lp_ana", "usr_ana", "Da Ana")
	sharedUser := newPlan("lp_user", "usr_carla", "Compartilhado com Bruno")
	sharedUser.Shares = []lessonplan.Share{{
		ID: "shr_1", Target: lessonplan.ShareTargetUser, TargetID: "usr_bruno",
		Access: lessonplan.ShareAccessView, CreatedAt: t0,
	}}
	sharedClass := newPlan("lp_class", "usr_carla", "Compartilhado com turma")
	sharedClass.Shares = []lessonplan.Share{{
		ID: "shr_2", Target: lessonplan.ShareTargetClass, TargetID: "cls_8b",
		Access: lessonplan.ShareAccessView, CreatedAt: t0,
	}}
	invisible := newPlan("lp_carla", "usr_carla", "Só da Carla")
	for _, p := range []*lessonplan.Plan{own, sharedUser, sharedClass, invisible} {
		mustInsertPlan(t, repo, p)
	}

	bruno := professor("usr_bruno", "cls_8b")
	page, err := repo.List(ctx, bruno, lessonplan.Query{}.Normalize())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	got := map[string]bool{}
	for _, p := range page.Items {
		got[p.ID] = true
	}
	for _, want := range []string{"lp_user", "lp_class"} {
		if !got[want] {
			t.Errorf("Bruno deveria ver %s", want)
		}
	}
	if got["lp_carla"] || got["lp_ana"] {
		t.Errorf("Bruno viu plano indevido: %v", got)
	}
}

func TestPlanListFiltersTable(t *testing.T) {
	repo := setup()
	ctx := context.Background()

	hist := newPlan("lp_hist", "usr_ana", "Revolução Francesa")
	mat := newPlan("lp_mat", "usr_ana", "Frações")
	mat.Info.Subject = "Matemática"
	mat.Info.Grade = "7º ano"
	mat.Info.ClassIDs = []string{"cls_7a"}
	mat.Favorite = true
	mat.Origin = lessonplan.OriginAI
	mat.Content.Skills = []lessonplan.BNCCRef{{Code: "EF07MA05", Description: "Frações"}}
	mat.SearchTerms = lessonplan.SearchTerms(mat.Info, mat.Content, "")
	archived := newPlan("lp_arq", "usr_ana", "Arquivado")
	if err := archived.Archive(t0); err != nil {
		t.Fatal(err)
	}
	for _, p := range []*lessonplan.Plan{hist, mat, archived} {
		mustInsertPlan(t, repo, p)
	}

	ana := professor("usr_ana", "cls_9a")
	cases := []struct {
		name  string
		query lessonplan.Query
		want  []string
	}{
		{"padrão esconde arquivado", lessonplan.Query{}, []string{"lp_hist", "lp_mat"}},
		{"disciplina", lessonplan.Query{Subject: "Matemática"}, []string{"lp_mat"}},
		{"série", lessonplan.Query{Grade: "7º ano"}, []string{"lp_mat"}},
		{"turma", lessonplan.Query{ClassID: "cls_7a"}, []string{"lp_mat"}},
		{"ano letivo", lessonplan.Query{Year: 2026}, []string{"lp_hist", "lp_mat"}},
		{"favoritos", lessonplan.Query{FavoriteOnly: true}, []string{"lp_mat"}},
		{"origem", lessonplan.Query{Origin: lessonplan.OriginAI}, []string{"lp_mat"}},
		{"busca prosa", lessonplan.Query{Text: "revolução"}, []string{"lp_hist"}},
		{"busca código BNCC", lessonplan.Query{Text: "EF07MA05"}, []string{"lp_mat"}},
		{"status explícito", lessonplan.Query{Statuses: []lessonplan.Status{lessonplan.StatusArchived}}, []string{"lp_arq"}},
	}
	for _, c := range cases {
		page, err := repo.List(ctx, ana, c.query.Normalize())
		if err != nil {
			t.Fatalf("%s: List: %v", c.name, err)
		}
		ids := make([]string, len(page.Items))
		for i, p := range page.Items {
			ids[i] = p.ID
		}
		if len(ids) != len(c.want) {
			t.Errorf("%s: got %v, want %v", c.name, ids, c.want)
			continue
		}
		got := map[string]bool{}
		for _, id := range ids {
			got[id] = true
		}
		for _, id := range c.want {
			if !got[id] {
				t.Errorf("%s: falta %s", c.name, id)
			}
		}
	}
}

func TestPlanListSharedOnlyAndPagination(t *testing.T) {
	repo := setup()
	ctx := context.Background()

	own := newPlan("lp_own", "usr_bruno", "Do Bruno")
	shared := newPlan("lp_shared", "usr_ana", "Compartilhado")
	shared.Shares = []lessonplan.Share{{
		ID: "shr_1", Target: lessonplan.ShareTargetUser, TargetID: "usr_bruno",
		Access: lessonplan.ShareAccessView, CreatedAt: t0,
	}}
	for _, p := range []*lessonplan.Plan{own, shared} {
		mustInsertPlan(t, repo, p)
	}

	page, err := repo.List(ctx, professor("usr_bruno"), lessonplan.Query{SharedOnly: true}.Normalize())
	if err != nil || len(page.Items) != 1 || page.Items[0].ID != "lp_shared" {
		t.Errorf("SharedOnly: %+v, err=%v", page, err)
	}

	for i := 0; i < 5; i++ {
		p := newPlan("lp_p"+string(rune('a'+i)), "usr_ana", "Plano")
		mustInsertPlan(t, repo, p)
	}

	ana := professor("usr_ana", "cls_9a")
	seen := map[string]bool{}
	var cursor *lessonplan.Cursor
	for pageNum := 0; pageNum < 10; pageNum++ {
		res, err := repo.List(ctx, ana, lessonplan.Query{Limit: 2, Cursor: cursor}.Normalize())
		if err != nil {
			t.Fatalf("List page %d: %v", pageNum, err)
		}
		if res.Total < 5 {
			t.Errorf("total = %d, quer >= 5", res.Total)
		}
		for _, p := range res.Items {
			if seen[p.ID] {
				t.Errorf("plano %s repetido", p.ID)
			}
			seen[p.ID] = true
		}
		if res.NextCursor == "" {
			break
		}
		c, err := lessonplan.DecodeCursor(res.NextCursor)
		if err != nil {
			t.Fatalf("DecodeCursor: %v", err)
		}
		cursor = c
	}
}

func TestPlanListCursorWithSameUpdatedAt(t *testing.T) {
	repo := setup()
	ctx := context.Background()
	sameTime := t0
	for _, id := range []string{"lp_z", "lp_m", "lp_a"} {
		p := newPlan(id, "usr_ana", "Plano "+id)
		p.UpdatedAt = sameTime
		mustInsertPlan(t, repo, p)
	}

	ana := professor("usr_ana", "cls_9a")
	first, err := repo.List(ctx, ana, lessonplan.Query{Limit: 1}.Normalize())
	if err != nil || len(first.Items) != 1 || first.NextCursor == "" {
		t.Fatalf("primeira página: %+v, err=%v", first, err)
	}
	// lp_z vem primeiro (ID desc como desempate).
	if first.Items[0].ID != "lp_z" {
		t.Errorf("primeiro item = %s, quer lp_z", first.Items[0].ID)
	}

	cur, err := lessonplan.DecodeCursor(first.NextCursor)
	if err != nil {
		t.Fatal(err)
	}
	second, err := repo.List(ctx, ana, lessonplan.Query{Limit: 1, Cursor: cur}.Normalize())
	if err != nil || len(second.Items) != 1 {
		t.Fatalf("segunda página: %+v, err=%v", second, err)
	}
	if second.Items[0].ID != "lp_m" {
		t.Errorf("segundo item = %s, quer lp_m", second.Items[0].ID)
	}
}

func TestPlanListSearchNoMatch(t *testing.T) {
	repo := setup()
	ctx := context.Background()
	mustInsertPlan(t, repo, newPlan("lp_1", "usr_ana", "Plano"))
	page, err := repo.List(ctx, professor("usr_ana"), lessonplan.Query{Text: "fotossíntese"}.Normalize())
	if err != nil || len(page.Items) != 0 {
		t.Errorf("busca sem resultado: len=%d, err=%v", len(page.Items), err)
	}
}

func TestPlanListSubjectLiteralNotRegex(t *testing.T) {
	repo := setup()
	ctx := context.Background()
	p := newPlan("lp_1", "usr_ana", "Plano")
	p.Info.Subject = "História"
	mustInsertPlan(t, repo, p)
	page, err := repo.List(ctx, professor("usr_ana"), lessonplan.Query{Subject: ".*"}.Normalize())
	if err != nil || len(page.Items) != 0 {
		t.Errorf("subject literal: len=%d, err=%v", len(page.Items), err)
	}
}

func TestPlanListCoordinatorSeesTenant(t *testing.T) {
	repo := setup()
	ctx := context.Background()
	mine := newPlan("lp_1", "usr_ana", "Do tenant")
	foreign := newPlan("lp_2", "usr_ana", "De outra escola")
	foreign.TenantID = other
	// Enviados para aprovação: o assunto é o escopo de tenant, não o rascunho
	// (que a coordenação não enxerga antes do envio).
	mine.AwaitingReview = true
	foreign.AwaitingReview = true
	mustInsertPlan(t, repo, mine)
	mustInsertPlan(t, repo, foreign)

	coord := lessonplan.Actor{UserID: "usr_coord", Role: lessonplan.RoleCoordinator, TenantID: tenant}
	page, err := repo.List(ctx, coord, lessonplan.Query{}.Normalize())
	if err != nil || len(page.Items) != 1 || page.Items[0].ID != "lp_1" {
		t.Errorf("coordenador viu %d itens, err=%v", len(page.Items), err)
	}
}

// ---------------------------------------------------------------- versões ---

func TestVersionsCRUD(t *testing.T) {
	repo := setup()
	ctx := context.Background()
	p := newPlan("lp_1", "usr_ana", "Plano")
	mustInsertPlan(t, repo, p)

	v1 := lessonplan.NewVersion("lpv_1", p, 1, lessonplan.ReasonCreated, professor("usr_ana"), t0)
	if err := repo.InsertVersion(ctx, v1); err != nil {
		t.Fatalf("InsertVersion: %v", err)
	}
	if err := repo.InsertVersion(ctx, v1); err != ports.ErrVersionExists {
		t.Errorf("idempotência: quer ErrVersionExists, veio %v", err)
	}

	for n := 2; n <= 3; n++ {
		v := lessonplan.NewVersion("lpv", p, n, lessonplan.ReasonUpdated, professor("usr_ana"), t0)
		if err := repo.InsertVersion(ctx, v); err != nil {
			t.Fatalf("InsertVersion(%d): %v", n, err)
		}
	}

	versions, err := repo.ListVersions(ctx, tenant, p.ID)
	if err != nil || len(versions) != 3 || versions[0].Number != 3 {
		t.Fatalf("ListVersions = %d itens, err=%v", len(versions), err)
	}

	v2, err := repo.FindVersion(ctx, tenant, p.ID, 2)
	if err != nil || v2.Number != 2 {
		t.Errorf("FindVersion(2) = %+v, err=%v", v2, err)
	}
	if _, err := repo.FindVersion(ctx, tenant, p.ID, 99); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("versão inexistente: quer not_found, veio %v", err)
	}
	if _, err := repo.FindVersion(ctx, other, p.ID, 2); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("versão outro tenant: quer not_found, veio %v", err)
	}

	if err := repo.Delete(ctx, tenant, p.ID); err != nil {
		t.Fatal(err)
	}
	versions, err = repo.ListVersions(ctx, tenant, p.ID)
	if err != nil || len(versions) != 3 {
		t.Errorf("versões sobrevivem ao Delete do plano: len=%d, err=%v", len(versions), err)
	}

	n, err := repo.DeleteVersions(ctx, tenant, p.ID)
	if err != nil || n != 3 {
		t.Errorf("DeleteVersions = %d, err=%v; quer 3", n, err)
	}
}

// ---------------------------------------------------------------- turmas ----

func TestClassesCRUD(t *testing.T) {
	repo := setup()
	ctx := context.Background()

	c1 := newClass(t, "cls_1", "usr_ana", "Turma B")
	c2 := newClass(t, "cls_2", "usr_ana", "Turma A")
	c3 := newClass(t, "cls_3", "usr_bruno", "Outra")
	for _, c := range []*classroom.Class{c1, c2, c3} {
		if err := repo.InsertClass(ctx, c); err != nil {
			t.Fatalf("InsertClass(%s): %v", c.ID, err)
		}
	}
	if err := repo.InsertClass(ctx, c1); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Errorf("InsertClass duplicado: quer conflict, veio %v", err)
	}

	got, err := repo.FindClassByID(ctx, tenant, "cls_1")
	if err != nil || got.Name != "Turma B" {
		t.Fatalf("FindClassByID: %+v, err=%v", got, err)
	}
	got.Name = "mutado"
	again, _ := repo.FindClassByID(ctx, tenant, "cls_1")
	if again.Name != "Turma B" {
		t.Error("mutação vazou no clone de turma")
	}

	c1.Name = "Turma B atualizada"
	if err := repo.UpdateClass(ctx, c1); err != nil {
		t.Fatal(err)
	}
	if lessonplan.CodeOf(repo.UpdateClass(ctx, newClass(t, "cls_x", "usr_ana", "X"))) != lessonplan.CodeNotFound {
		t.Error("UpdateClass inexistente: quer not_found")
	}

	byOwner, err := repo.ListClasses(ctx, tenant, "usr_ana")
	if err != nil || len(byOwner) != 2 {
		t.Fatalf("ListClasses owner: len=%d, err=%v", len(byOwner), err)
	}
	if byOwner[0].Name != "Turma A" || byOwner[1].Name != "Turma B atualizada" {
		t.Errorf("ordem por nome: %q, %q", byOwner[0].Name, byOwner[1].Name)
	}

	all, err := repo.ListClasses(ctx, tenant, "")
	if err != nil || len(all) != 3 {
		t.Errorf("ListClasses tenant: len=%d, err=%v", len(all), err)
	}

	if err := repo.DeleteClass(ctx, tenant, "cls_1"); err != nil {
		t.Fatal(err)
	}
	if lessonplan.CodeOf(repo.DeleteClass(ctx, tenant, "cls_1")) != lessonplan.CodeNotFound {
		t.Error("DeleteClass inexistente: quer not_found")
	}
	if _, err := repo.FindClassByID(ctx, other, "cls_2"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Error("FindClassByID outro tenant: quer not_found")
	}
}

// -------------------------------------------------------------- questões ---

func TestQuestionsCRUD(t *testing.T) {
	repo := setup()
	ctx := context.Background()
	q := newQuestion(t, "q_1", "usr_ana")

	if err := repo.InsertQuestion(ctx, q); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertQuestion(ctx, q); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Errorf("InsertQuestion duplicado: quer conflict, veio %v", err)
	}

	got, err := repo.FindQuestionByID(ctx, tenant, "q_1")
	if err != nil || got.Prompt != q.Prompt {
		t.Fatalf("FindQuestionByID: %+v, err=%v", got, err)
	}
	got.Prompt = "mutado"
	again, _ := repo.FindQuestionByID(ctx, tenant, "q_1")
	if again.Prompt != q.Prompt {
		t.Error("mutação vazou no clone de questão")
	}

	q2 := newQuestion(t, "q_2", "usr_ana")
	q2.Subject = "História"
	q2.Grade = "9º ano"
	q2.Prompt = "Quem descobriu o Brasil?"
	if err := repo.InsertQuestion(ctx, q2); err != nil {
		t.Fatal(err)
	}

	q.Prompt = "Qual a capital do Brasil?"
	if err := repo.UpdateQuestion(ctx, q); err != nil {
		t.Fatal(err)
	}
	if lessonplan.CodeOf(repo.UpdateQuestion(ctx, newQuestion(t, "q_x", "usr_ana"))) != lessonplan.CodeNotFound {
		t.Error("UpdateQuestion inexistente: quer not_found")
	}

	list, err := repo.ListQuestions(ctx, tenant, "usr_ana", ports.QuestionFilter{Subject: "geografia"})
	if err != nil || len(list) != 1 || list[0].ID != "q_1" {
		t.Errorf("ListQuestions subject: len=%d, err=%v", len(list), err)
	}
	list, err = repo.ListQuestions(ctx, tenant, "usr_ana", ports.QuestionFilter{Text: "descobriu"})
	if err != nil || len(list) != 1 || list[0].ID != "q_2" {
		t.Errorf("ListQuestions text: len=%d, err=%v", len(list), err)
	}
	list, err = repo.ListQuestions(ctx, tenant, "usr_ana", ports.QuestionFilter{Grade: "6º ano"})
	if err != nil || len(list) != 1 || list[0].ID != "q_1" {
		t.Errorf("ListQuestions grade: len=%d, err=%v", len(list), err)
	}

	if err := repo.DeleteQuestion(ctx, tenant, "q_1"); err != nil {
		t.Fatal(err)
	}
	if lessonplan.CodeOf(repo.DeleteQuestion(ctx, tenant, "q_1")) != lessonplan.CodeNotFound {
		t.Error("DeleteQuestion inexistente: quer not_found")
	}
	if _, err := repo.FindQuestionByID(ctx, tenant, "q_x"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("FindQuestionByID inexistente: quer not_found, veio %v", err)
	}
}

// ------------------------------------------------------------ avaliações ---

func TestAssessmentsCRUDAndIdempotency(t *testing.T) {
	repo := setup()
	ctx := context.Background()
	a1 := newAssessment(t, "asm_1", "usr_ana")
	a1.IdempotencyKey = "idem-1"
	if err := repo.InsertAssessment(ctx, a1); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertAssessment(ctx, a1); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Errorf("InsertAssessment duplicado: quer conflict, veio %v", err)
	}

	a2 := newAssessment(t, "asm_2", "usr_ana")
	a2.IdempotencyKey = "idem-1"
	if err := repo.InsertAssessment(ctx, a2); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Errorf("InsertAssessment idempotency: quer conflict, veio %v", err)
	}

	got, err := repo.FindAssessmentByID(ctx, tenant, "asm_1")
	if err != nil || got.Title != a1.Title {
		t.Fatalf("FindAssessmentByID: %+v, err=%v", got, err)
	}
	got.Title = "mutado"
	again, _ := repo.FindAssessmentByID(ctx, tenant, "asm_1")
	if again.Title != a1.Title {
		t.Error("mutação vazou no clone de avaliação")
	}

	byKey, err := repo.FindAssessmentByIdempotencyKey(ctx, tenant, "usr_ana", "idem-1")
	if err != nil || byKey.ID != "asm_1" {
		t.Errorf("FindAssessmentByIdempotencyKey: %+v, err=%v", byKey, err)
	}
	if _, err := repo.FindAssessmentByIdempotencyKey(ctx, tenant, "usr_ana", "  "); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("chave vazia: quer not_found, veio %v", err)
	}

	a1.Title = "Prova atualizada"
	if err := repo.UpdateAssessment(ctx, a1); err != nil {
		t.Fatal(err)
	}
	if lessonplan.CodeOf(repo.UpdateAssessment(ctx, newAssessment(t, "asm_x", "usr_ana"))) != lessonplan.CodeNotFound {
		t.Error("UpdateAssessment inexistente: quer not_found")
	}

	a3 := newAssessment(t, "asm_3", "usr_bruno")
	a3.Status = assessment.StatusPublished
	if err := repo.InsertAssessment(ctx, a3); err != nil {
		t.Fatal(err)
	}

	byOwner, err := repo.ListAssessments(ctx, tenant, "usr_ana", ports.AssessmentFilter{Text: "prova"})
	if err != nil || len(byOwner) != 1 {
		t.Errorf("ListAssessments owner: len=%d, err=%v", len(byOwner), err)
	}
	all, err := repo.ListAssessments(ctx, tenant, "", ports.AssessmentFilter{Status: assessment.StatusPublished})
	if err != nil || len(all) != 1 || all[0].ID != "asm_3" {
		t.Errorf("ListAssessments tenant: len=%d, err=%v", len(all), err)
	}
	filtered, err := repo.ListAssessments(ctx, tenant, "usr_ana", ports.AssessmentFilter{
		Subject: "História", Grade: "9º ano",
	})
	if err != nil || len(filtered) != 1 || filtered[0].ID != "asm_1" {
		t.Errorf("ListAssessments filtros: len=%d, err=%v", len(filtered), err)
	}
	if _, err := repo.FindAssessmentByID(ctx, tenant, "asm_x"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("FindAssessmentByID inexistente: quer not_found, veio %v", err)
	}

	if err := repo.DeleteAssessment(ctx, tenant, "asm_1"); err != nil {
		t.Fatal(err)
	}
	if lessonplan.CodeOf(repo.DeleteAssessment(ctx, tenant, "asm_1")) != lessonplan.CodeNotFound {
		t.Error("DeleteAssessment inexistente: quer not_found")
	}
}

// -------------------------------------------------------------- materiais ---

func TestMaterialsCRUDAndIdempotency(t *testing.T) {
	repo := setup()
	ctx := context.Background()
	m1 := newMaterial(t, "mat_1", "usr_ana")
	m1.IdempotencyKey = "mat-idem"
	if err := repo.InsertMaterial(ctx, m1); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertMaterial(ctx, m1); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Errorf("InsertMaterial duplicado: quer conflict, veio %v", err)
	}

	m2 := newMaterial(t, "mat_2", "usr_ana")
	m2.IdempotencyKey = "mat-idem"
	if err := repo.InsertMaterial(ctx, m2); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Errorf("InsertMaterial idempotency: quer conflict, veio %v", err)
	}

	got, err := repo.FindMaterialByID(ctx, tenant, "mat_1")
	if err != nil || got.Title != m1.Title {
		t.Fatalf("FindMaterialByID: %+v, err=%v", got, err)
	}

	byKey, err := repo.FindMaterialByIdempotencyKey(ctx, tenant, "usr_ana", "mat-idem")
	if err != nil || byKey.ID != "mat_1" {
		t.Errorf("FindMaterialByIdempotencyKey: %+v, err=%v", byKey, err)
	}
	if _, err := repo.FindMaterialByIdempotencyKey(ctx, tenant, "usr_ana", ""); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("chave vazia: quer not_found, veio %v", err)
	}

	m1.Title = "Slides atualizados"
	if err := repo.UpdateMaterial(ctx, m1); err != nil {
		t.Fatal(err)
	}
	if lessonplan.CodeOf(repo.UpdateMaterial(ctx, newMaterial(t, "mat_x", "usr_ana"))) != lessonplan.CodeNotFound {
		t.Error("UpdateMaterial inexistente: quer not_found")
	}

	m3 := newMaterial(t, "mat_3", "usr_bruno")
	m3.Type = material.TypeWorksheet
	m3.Status = material.StatusPublished
	if err := repo.InsertMaterial(ctx, m3); err != nil {
		t.Fatal(err)
	}

	list, err := repo.ListMaterials(ctx, tenant, "usr_ana", ports.MaterialFilter{
		Type: material.TypeSlides, Subject: "história", Grade: "9º ano", ClassID: "cls_9a", Text: "slides",
	})
	if err != nil || len(list) != 1 || list[0].ID != "mat_1" {
		t.Errorf("ListMaterials filtros: len=%d, err=%v", len(list), err)
	}
	all, err := repo.ListMaterials(ctx, tenant, "", ports.MaterialFilter{Status: material.StatusPublished})
	if err != nil || len(all) != 1 {
		t.Errorf("ListMaterials tenant: len=%d, err=%v", len(all), err)
	}
	noMatch, err := repo.ListMaterials(ctx, tenant, "usr_ana", ports.MaterialFilter{ClassID: "cls_inexistente"})
	if err != nil || len(noMatch) != 0 {
		t.Errorf("ListMaterials classID sem match: len=%d, err=%v", len(noMatch), err)
	}
	if _, err := repo.FindMaterialByID(ctx, tenant, "mat_x"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("FindMaterialByID inexistente: quer not_found, veio %v", err)
	}

	if err := repo.DeleteMaterial(ctx, tenant, "mat_1"); err != nil {
		t.Fatal(err)
	}
	if lessonplan.CodeOf(repo.DeleteMaterial(ctx, tenant, "mat_1")) != lessonplan.CodeNotFound {
		t.Error("DeleteMaterial inexistente: quer not_found")
	}
}

// ------------------------------------------------------------ submissões ---

func TestSubmissionsCRUD(t *testing.T) {
	repo := setup()
	ctx := context.Background()
	s1 := newSubmission(t, "sub_1", "usr_ana")
	if err := repo.InsertSubmission(ctx, s1); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertSubmission(ctx, s1); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Errorf("InsertSubmission duplicado: quer conflict, veio %v", err)
	}

	got, err := repo.FindSubmissionByID(ctx, tenant, "sub_1")
	if err != nil || got.StudentName != "João" {
		t.Fatalf("FindSubmissionByID: %+v, err=%v", got, err)
	}
	got.StudentName = "mutado"
	again, _ := repo.FindSubmissionByID(ctx, tenant, "sub_1")
	if again.StudentName != "João" {
		t.Error("mutação vazou no clone de submissão")
	}

	s2 := newSubmission(t, "sub_2", "usr_bruno")
	s2.ClassID = "cls_7a"
	s2.StudentID = "stu_2"
	if err := repo.InsertSubmission(ctx, s2); err != nil {
		t.Fatal(err)
	}

	list, err := repo.ListSubmissions(ctx, tenant, "usr_ana", ports.CorrectionFilter{
		AssessmentID: "asm_1", ClassID: "cls_9a", StudentID: "stu_1", Status: correction.StatusPending,
	})
	if err != nil || len(list) != 1 || list[0].ID != "sub_1" {
		t.Errorf("ListSubmissions owner: len=%d, err=%v", len(list), err)
	}
	all, err := repo.ListSubmissions(ctx, tenant, "", ports.CorrectionFilter{ClassID: "cls_7a"})
	if err != nil || len(all) != 1 || all[0].ID != "sub_2" {
		t.Errorf("ListSubmissions tenant: len=%d, err=%v", len(all), err)
	}

	score := 8.5
	s1.Score = &score
	s1.Status = correction.StatusGraded
	if err := repo.UpdateSubmission(ctx, s1); err != nil {
		t.Fatal(err)
	}
	if lessonplan.CodeOf(repo.UpdateSubmission(ctx, newSubmission(t, "sub_x", "usr_ana"))) != lessonplan.CodeNotFound {
		t.Error("UpdateSubmission inexistente: quer not_found")
	}
	if _, err := repo.FindSubmissionByID(ctx, tenant, "sub_x"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("FindSubmissionByID inexistente: quer not_found, veio %v", err)
	}
}

// ----------------------------------------------------------- calendário ---

func TestCalendarEventsCRUD(t *testing.T) {
	repo := setup()
	ctx := context.Background()
	from := t0
	to := t0.Add(24 * time.Hour)
	e1 := newEvent(t, "evt_1", "usr_ana", "Aula 1", t0.Add(time.Hour), t0.Add(2*time.Hour))
	e2 := newEvent(t, "evt_2", "usr_ana", "Aula 2", t0.Add(3*time.Hour), t0.Add(4*time.Hour))
	eOther := newEvent(t, "evt_3", "usr_bruno", "Outro", t0.Add(time.Hour), t0.Add(2*time.Hour))

	for _, e := range []*calevent.Event{e1, e2, eOther} {
		if err := repo.InsertCalendarEvent(ctx, e); err != nil {
			t.Fatalf("InsertCalendarEvent(%s): %v", e.ID, err)
		}
	}
	if err := repo.InsertCalendarEvent(ctx, e1); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Errorf("InsertCalendarEvent duplicado: quer conflict, veio %v", err)
	}

	got, err := repo.FindCalendarEventByID(ctx, tenant, "evt_1")
	if err != nil || got.Title != "Aula 1" {
		t.Fatalf("FindCalendarEventByID: %+v, err=%v", got, err)
	}
	got.Title = "mutado"
	again, _ := repo.FindCalendarEventByID(ctx, tenant, "evt_1")
	if again.Title != "Aula 1" {
		t.Error("mutação vazou no clone de evento")
	}

	e1.Title = "Aula 1 atualizada"
	if err := repo.UpdateCalendarEvent(ctx, e1); err != nil {
		t.Fatal(err)
	}
	if lessonplan.CodeOf(repo.UpdateCalendarEvent(ctx, newEvent(t, "evt_x", "usr_ana", "X", t0, t0.Add(time.Hour)))) != lessonplan.CodeNotFound {
		t.Error("UpdateCalendarEvent inexistente: quer not_found")
	}

	list, err := repo.ListCalendarEvents(ctx, tenant, "usr_ana", from, to)
	if err != nil || len(list) != 2 {
		t.Fatalf("ListCalendarEvents: len=%d, err=%v", len(list), err)
	}
	if !list[0].StartsAt.Before(list[1].StartsAt) {
		t.Error("eventos deveriam estar ordenados por StartsAt")
	}

	if err := repo.DeleteCalendarEvent(ctx, tenant, "evt_1"); err != nil {
		t.Fatal(err)
	}
	if lessonplan.CodeOf(repo.DeleteCalendarEvent(ctx, tenant, "evt_1")) != lessonplan.CodeNotFound {
		t.Error("DeleteCalendarEvent inexistente: quer not_found")
	}
	if _, err := repo.FindCalendarEventByID(ctx, tenant, "evt_x"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("FindCalendarEventByID inexistente: quer not_found, veio %v", err)
	}
}

// --------------------------------------------------------- settings/freq ---

func TestSettingsAndAttendanceExtended(t *testing.T) {
	repo := setup()
	ctx := context.Background()

	if _, err := repo.GetSettings(ctx, tenant, "usr_x"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("GetSettings inexistente: quer not_found, veio %v", err)
	}

	want := domainsettings.New("usr_1", tenant, "Ana", t0)
	want.QuickActions = []string{"plan", "class"}
	if err := repo.UpsertSettings(ctx, want); err != nil {
		t.Fatal(err)
	}
	got, err := repo.GetSettings(ctx, tenant, "usr_1")
	if err != nil || got.DisplayName != "Ana" || len(got.QuickActions) != 2 {
		t.Fatalf("GetSettings: %+v, err=%v", got, err)
	}
	got.DisplayName = "mutado"
	again, _ := repo.GetSettings(ctx, tenant, "usr_1")
	if again.DisplayName != "Ana" {
		t.Error("mutação vazou no clone de settings")
	}

	session, err := attendance.New("att_1", tenant, "cls_1", "", "usr_1", "2026-07-30", nil, t0)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.UpsertAttendance(ctx, session); err != nil {
		t.Fatal(err)
	}

	session2, err := attendance.New("att_2", tenant, "cls_1", "", "usr_1", "2026-07-29", []attendance.Mark{
		{StudentID: "stu_1", Present: true},
	}, t0.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.UpsertAttendance(ctx, session2); err != nil {
		t.Fatal(err)
	}

	// Upsert no mesmo dia preserva ID e CreatedAt.
	replaced, err := attendance.New("att_new", tenant, "cls_1", "", "usr_1", "2026-07-30", []attendance.Mark{
		{StudentID: "stu_1", Present: false},
	}, t0.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.UpsertAttendance(ctx, replaced); err != nil {
		t.Fatal(err)
	}

	items, err := repo.ListAttendance(ctx, tenant, "cls_1")
	if err != nil || len(items) != 2 {
		t.Fatalf("ListAttendance: len=%d, err=%v", len(items), err)
	}
	if items[0].Date != "2026-07-30" {
		t.Errorf("ordem desc por data: primeiro = %s", items[0].Date)
	}
	for _, it := range items {
		if it.Date == "2026-07-30" && it.ID != "att_1" {
			t.Errorf("Upsert deveria preservar ID att_1, veio %s", it.ID)
		}
	}
}
