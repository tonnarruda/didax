package plans_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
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

func TestPublishByAdmin(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()

	published, err := h.svc.Publish(h.ctx(), h.root, p.ID)
	if err != nil {
		t.Fatalf("Publish admin: %v", err)
	}
	if published.Status != lessonplan.StatusPublished || published.PublishedAt == nil {
		t.Fatalf("status = %q", published.Status)
	}
	versions, _ := h.svc.Versions(h.ctx(), h.root, p.ID)
	if len(versions) != 2 || versions[0].Reason != lessonplan.ReasonPublished {
		t.Fatalf("histórico = %+v", versions)
	}
}

func TestListOriginFilter(t *testing.T) {
	h := newHarness(t)
	manual := h.createPlan()
	aiPlan, err := h.svc.Generate(h.ctx(), h.ana, wizard())
	if err != nil {
		t.Fatal(err)
	}

	page, err := h.svc.List(h.ctx(), h.ana, lessonplan.Query{Origin: lessonplan.OriginManual})
	if err != nil || len(page.Items) != 1 || page.Items[0].ID != manual.ID {
		t.Fatalf("manual = %+v, err=%v", page.Items, err)
	}
	page, err = h.svc.List(h.ctx(), h.ana, lessonplan.Query{Origin: lessonplan.OriginAI})
	if err != nil || len(page.Items) != 1 || page.Items[0].ID != aiPlan.ID {
		t.Fatalf("ai = %+v, err=%v", page.Items, err)
	}
}

func TestListInvalidActor(t *testing.T) {
	h := newHarness(t)
	bad := h.ana
	bad.TenantID = ""
	if _, err := h.svc.List(h.ctx(), bad, lessonplan.Query{}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("List actor inválido: %v", err)
	}
}

func TestOnboardingRepoError(t *testing.T) {
	fail := failCountOwned{Repo: memrepo.New(), err: errors.New("db down")}
	svc := plans.New(fail, &ai.Fake{}, analytics.NewRecorder(), &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{},
		plans.Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	_, err := svc.Onboarding(context.Background(), lessonplan.Actor{
		UserID: "u", TenantID: tenant, Role: lessonplan.RoleProfessor,
	})
	if !errors.Is(err, fail.err) {
		t.Fatalf("Onboarding err = %v", err)
	}
}

type failCountOwned struct {
	*memrepo.Repo
	err error
}

func (f failCountOwned) CountOwned(context.Context, string, string) (int64, error) {
	return 0, f.err
}

func TestExportJSONIncludesWizardAndActivities(t *testing.T) {
	h := newHarness(t)
	p, err := h.svc.Generate(h.ctx(), h.ana, wizard())
	if err != nil {
		t.Fatal(err)
	}
	acts := []lessonplan.Activity{{Title: "Lista", Description: "Ex.", DurationMinutes: 10}}
	if _, err := h.svc.Update(h.ctx(), h.ana, p.ID, plans.UpdateInput{
		ExpectedVersion: 1,
		Patch:           lessonplan.Patch{Content: &lessonplan.ContentPatch{Activities: &acts}},
	}); err != nil {
		t.Fatal(err)
	}

	out, err := h.svc.Export(h.ctx(), h.ana, p.ID, lessonplan.ExportJSON)
	if err != nil {
		t.Fatal(err)
	}
	body := string(out.Body)
	if !strings.Contains(body, `"wizard_input"`) || !strings.Contains(body, `"activities"`) {
		t.Fatalf("JSON incompleto:\n%s", body)
	}
	var doc map[string]any
	if err := json.Unmarshal(out.Body, &doc); err != nil {
		t.Fatal(err)
	}
	wiz, _ := doc["wizard_input"].(map[string]any)
	if wiz["theme"] != "Frações" {
		t.Fatalf("wizard = %#v", wiz)
	}
}

func TestExportMarkdownAndHTMLWithBNCCRefs(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	comp := []lessonplan.BNCCRef{{Code: "EF09HI01", Description: "Comp"}}
	skills := []lessonplan.BNCCRef{{Code: "EF09HI02", Description: "Hab"}}
	if _, err := h.svc.Update(h.ctx(), h.ana, p.ID, plans.UpdateInput{
		ExpectedVersion: 1,
		Patch: lessonplan.Patch{Content: &lessonplan.ContentPatch{
			Competencies: &comp,
			Skills:       &skills,
		}},
	}); err != nil {
		t.Fatal(err)
	}
	md, err := h.svc.Export(h.ctx(), h.ana, p.ID, lessonplan.ExportMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(md.Body), "EF09HI01") || !strings.Contains(string(md.Body), "EF09HI02") {
		t.Fatalf("markdown sem BNCC:\n%s", md.Body)
	}
	htmlOut, err := h.svc.Export(h.ctx(), h.ana, p.ID, lessonplan.ExportHTML)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(htmlOut.Body), "EF09HI01") {
		t.Fatalf("html sem BNCC:\n%s", htmlOut.Body)
	}
}

func TestPurgeTrashContinuesOnPurgeFailure(t *testing.T) {
	h := newHarness(t)
	p1 := h.createPlan()
	p2 := h.createPlan()
	for _, p := range []*lessonplan.Plan{p1, p2} {
		if _, err := h.svc.Trash(h.ctx(), h.ana, p.ID); err != nil {
			t.Fatal(err)
		}
	}
	h.clock.Advance(31 * 24 * time.Hour)

	failRepo := &failDeletePlan{Repo: h.repo}
	svc := plans.New(failRepo, h.ai, h.events, h.clock, &sys.SeqIDGen{},
		plans.Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})

	n, err := svc.PurgeTrash(h.ctx(), 10)
	if err != nil {
		t.Fatalf("PurgeTrash: %v", err)
	}
	if n != 1 {
		t.Fatalf("purgados = %d, quer 1 (primeiro ok, segundo falha e continua)", n)
	}
}

type failDeletePlan struct {
	*memrepo.Repo
	failID string
	n      int
}

func (f *failDeletePlan) Delete(_ context.Context, tenantID, planID string) error {
	f.n++
	if f.n == 2 {
		return errors.New("delete failed")
	}
	return f.Repo.Delete(context.Background(), tenantID, planID)
}

func TestEmptyTrashSkipsSharedTrashedPlans(t *testing.T) {
	h := newHarness(t)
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
	mine := h.createPlan()
	if _, err := h.svc.Trash(h.ctx(), h.ana, mine.ID); err != nil {
		t.Fatal(err)
	}

	n, err := h.svc.EmptyTrash(h.ctx(), h.ana)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("purgados = %d, quer 1", n)
	}
	if _, err := h.svc.Get(h.ctx(), h.bruno, theirs.ID); err != nil {
		t.Fatal("plano do Bruno não deveria ser purgado pela Ana")
	}
}

func TestArchivePublishedPlan(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	h.submit(p.ID)
	if _, err := h.svc.Approve(h.ctx(), h.coord, p.ID); err != nil {
		t.Fatal(err)
	}
	archived, err := h.svc.Archive(h.ctx(), h.ana, p.ID)
	if err != nil || archived.Status != lessonplan.StatusArchived {
		t.Fatalf("Archive: %v, status=%q", err, archived.Status)
	}
}

func TestUnshareNotFound(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	if err := h.svc.Unshare(h.ctx(), h.ana, p.ID, "sh_missing"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("Unshare: %v", err)
	}
}

func TestDiffVersionsSameNumber(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	diff, err := h.svc.DiffVersions(h.ctx(), h.ana, p.ID, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(diff.Changes) != 0 {
		t.Fatalf("diff = %+v", diff.Changes)
	}
}

func TestHandoffTrashedPlanIsConflict(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	if _, err := h.svc.Trash(h.ctx(), h.ana, p.ID); err != nil {
		t.Fatal(err)
	}
	_, err := h.svc.ApplyAI(h.ctx(), h.ana, p.ID, plans.AIInput{Action: lessonplan.ActionGenerateSlides})
	if lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("handoff lixeira: %v", err)
	}
}

func TestVersionZeroIsNotFound(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	_, err := h.svc.Version(h.ctx(), h.ana, p.ID, 0)
	if lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("Version(0): %v", err)
	}
}

func TestDiffVersionsInvalidNumbers(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	_, err := h.svc.DiffVersions(h.ctx(), h.ana, p.ID, 0, 1)
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("DiffVersions from=0: %v", err)
	}
}

func TestArchiveAlreadyArchivedIsConflict(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	h.submit(p.ID)
	if _, err := h.svc.Approve(h.ctx(), h.coord, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.Archive(h.ctx(), h.ana, p.ID); err != nil {
		t.Fatal(err)
	}
	_, err := h.svc.Archive(h.ctx(), h.ana, p.ID)
	if lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("Archive duplicado: %v", err)
	}
}

func TestPublishForbiddenForProfessor(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	_, err := h.svc.Publish(h.ctx(), h.ana, p.ID)
	if lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("Publish professor: %v", err)
	}
}

func TestExportSlugAccentsAndLongTitle(t *testing.T) {
	h := newHarness(t)
	longTitle := strings.Repeat("Áéíóú ção ", 20)
	p, err := h.svc.Create(h.ctx(), h.ana, plans.CreateInput{
		Info: lessonplan.Info{Title: longTitle, Subject: "História"},
	})
	if err != nil {
		t.Fatal(err)
	}
	out, err := h.svc.Export(h.ctx(), h.ana, p.ID, lessonplan.ExportMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(out.Filename, ".md") || len(out.Filename) > 90 {
		t.Fatalf("filename = %q", out.Filename)
	}
}

func TestExportRefCodeOnly(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	skills := []lessonplan.BNCCRef{{Code: "EF09HI99"}}
	if _, err := h.svc.Update(h.ctx(), h.ana, p.ID, plans.UpdateInput{
		ExpectedVersion: 1,
		Patch:           lessonplan.Patch{Content: &lessonplan.ContentPatch{Skills: &skills}},
	}); err != nil {
		t.Fatal(err)
	}
	md, err := h.svc.Export(h.ctx(), h.ana, p.ID, lessonplan.ExportMarkdown)
	if err != nil || !strings.Contains(string(md.Body), "EF09HI99") {
		t.Fatalf("markdown ref sem descrição: %v", err)
	}
}

func TestShareSchoolEmptyTargetID(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	share, err := h.svc.Share(h.ctx(), h.ana, p.ID, plans.ShareInput{
		Target: lessonplan.ShareTargetSchool, TargetID: "", Access: lessonplan.ShareAccessView,
	})
	if err != nil || share.Target != lessonplan.ShareTargetSchool {
		t.Fatalf("Share escola: %v, %+v", err, share)
	}
}

func TestRestoreFromTrash(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	if _, err := h.svc.Trash(h.ctx(), h.ana, p.ID); err != nil {
		t.Fatal(err)
	}
	restored, err := h.svc.Restore(h.ctx(), h.ana, p.ID)
	if err != nil || restored.Status != lessonplan.StatusDraft {
		t.Fatalf("Restore: %v, status=%q", err, restored.Status)
	}
}

func TestPersistChangeRepoFailure(t *testing.T) {
	failRepo := &failUpdatePlan{Repo: memrepo.New()}
	svc := plans.New(failRepo, &ai.Fake{}, analytics.NewRecorder(), &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{},
		plans.Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	actor := lessonplan.Actor{UserID: "u", Name: "N", Role: lessonplan.RoleProfessor, TenantID: tenant}
	p, err := svc.Create(context.Background(), actor, plans.CreateInput{Info: lessonplan.Info{Title: "T"}})
	if err != nil {
		t.Fatal(err)
	}
	title := "editado"
	_, err = svc.Update(context.Background(), actor, p.ID, plans.UpdateInput{
		ExpectedVersion: 1,
		Patch:           lessonplan.Patch{Info: &lessonplan.InfoPatch{Title: &title}},
	})
	if err == nil {
		t.Fatal("Update deveria falhar quando repo.Update falha")
	}
}

type failUpdatePlan struct {
	*memrepo.Repo
}

func (f *failUpdatePlan) Update(context.Context, *lessonplan.Plan, int) error {
	return errors.New("update failed")
}

func TestWriteSnapshotLogsOnInsertFailure(t *testing.T) {
	failRepo := &failInsertVersion{Repo: memrepo.New()}
	svc := plans.New(failRepo, &ai.Fake{}, analytics.NewRecorder(), &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{},
		plans.Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	actor := lessonplan.Actor{UserID: "u", Name: "N", Role: lessonplan.RoleProfessor, TenantID: tenant}
	p, err := svc.Create(context.Background(), actor, plans.CreateInput{Info: lessonplan.Info{Title: "T"}})
	if err != nil {
		t.Fatal(err)
	}
	title := "editado"
	if _, err := svc.Update(context.Background(), actor, p.ID, plans.UpdateInput{
		ExpectedVersion: 1,
		Patch:           lessonplan.Patch{Info: &lessonplan.InfoPatch{Title: &title}},
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}
}

type failInsertVersion struct {
	*memrepo.Repo
}

func (f *failInsertVersion) InsertVersion(context.Context, *lessonplan.Version) error {
	return errors.New("insert version failed")
}

func TestAIInvalidOutputFromTransform(t *testing.T) {
	repo := memrepo.New()
	badAI := &invalidTransformAI{}
	svc := plans.New(repo, badAI, analytics.NewRecorder(), &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{},
		plans.Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	actor := lessonplan.Actor{UserID: "u", Name: "N", Role: lessonplan.RoleProfessor, TenantID: tenant}
	p, err := svc.Create(context.Background(), actor, plans.CreateInput{
		Info:    lessonplan.Info{Title: "T"},
		Content: lessonplan.Content{Stages: []lessonplan.Stage{{Name: "A", DurationMinutes: 10}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.ApplyAI(context.Background(), actor, p.ID, plans.AIInput{
		Action: lessonplan.ActionSimplify, ExpectedVersion: 1,
	})
	if lessonplan.CodeOf(err) != lessonplan.CodeAIInvalidOutput {
		t.Fatalf("AI invalid output: %v", err)
	}
}

func TestSetFavoriteNotFound(t *testing.T) {
	h := newHarness(t)
	_, err := h.svc.SetFavorite(h.ctx(), h.ana, "lp_missing", true)
	if lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("SetFavorite: %v", err)
	}
}

func TestUnarchiveNotArchivedIsConflict(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	_, err := h.svc.Unarchive(h.ctx(), h.ana, p.ID)
	if lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("Unarchive rascunho: %v", err)
	}
}

func TestRestoreNotTrashedIsConflict(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	_, err := h.svc.Restore(h.ctx(), h.ana, p.ID)
	if lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("Restore ativo: %v", err)
	}
}

func TestVersionsListNotFound(t *testing.T) {
	h := newHarness(t)
	_, err := h.svc.Versions(h.ctx(), h.ana, "lp_missing")
	if lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("Versions: %v", err)
	}
}

func TestDiffVersionsNotFoundVersion(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	_, err := h.svc.DiffVersions(h.ctx(), h.ana, p.ID, 1, 99)
	if lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("DiffVersions: %v", err)
	}
}

func TestExportHTMLMinimalInfo(t *testing.T) {
	h := newHarness(t)
	p, err := h.svc.Create(h.ctx(), h.ana, plans.CreateInput{
		Info: lessonplan.Info{Title: "Só título"},
	})
	if err != nil {
		t.Fatal(err)
	}
	out, err := h.svc.Export(h.ctx(), h.ana, p.ID, lessonplan.ExportHTML)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out.Body), "Só título") {
		t.Fatalf("html: %s", out.Body)
	}
}

func TestGenerateUsesSuggestedTitleWhenEmpty(t *testing.T) {
	h := newHarness(t)
	p, err := h.svc.Generate(h.ctx(), h.ana, wizard())
	if err != nil {
		t.Fatal(err)
	}
	if p.Info.Title == "" {
		t.Fatal("título deveria vir do wizard")
	}
}

func TestWrapAIErrorPreservesDomainError(t *testing.T) {
	repo := memrepo.New()
	domainAI := &domainErrAI{err: lessonplan.AIUnavailable(errors.New("timeout"))}
	svc := plans.New(repo, domainAI, analytics.NewRecorder(), &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{},
		plans.Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	actor := lessonplan.Actor{UserID: "u", Name: "N", Role: lessonplan.RoleProfessor, TenantID: tenant}
	p, err := svc.Create(context.Background(), actor, plans.CreateInput{
		Info:    lessonplan.Info{Title: "T"},
		Content: lessonplan.Content{Stages: []lessonplan.Stage{{Name: "A", DurationMinutes: 10}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.ApplyAI(context.Background(), actor, p.ID, plans.AIInput{
		Action: lessonplan.ActionSimplify, ExpectedVersion: 1,
	})
	if lessonplan.CodeOf(err) != lessonplan.CodeAIUnavailable {
		t.Fatalf("wrapAIError: %v", err)
	}
}

func TestShareInternalWhenShareMissing(t *testing.T) {
	h := newHarness(t)
	p := h.createPlan()
	failRepo := &stripSharesRepo{Repo: h.repo}
	svc := plans.New(failRepo, h.ai, h.events, h.clock, &sys.SeqIDGen{},
		plans.Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	_, err := svc.Share(h.ctx(), h.ana, p.ID, plans.ShareInput{
		Target: lessonplan.ShareTargetUser, TargetID: h.bruno.UserID, Access: lessonplan.ShareAccessView,
	})
	if lessonplan.CodeOf(err) != lessonplan.CodeInternal {
		t.Fatalf("Share internal: %v", err)
	}
}

type stripSharesRepo struct {
	*memrepo.Repo
}

func (s *stripSharesRepo) Update(ctx context.Context, p *lessonplan.Plan, expected int) error {
	p.Shares = nil
	return s.Repo.Update(ctx, p, expected)
}

type domainErrAI struct {
	err error
}

func (d *domainErrAI) Generate(context.Context, lessonplan.WizardInput) (lessonplan.Generated, error) {
	return lessonplan.Generated{}, nil
}

func (d *domainErrAI) Transform(context.Context, lessonplan.TransformInput) (lessonplan.Transformed, error) {
	return lessonplan.Transformed{}, d.err
}

func TestArchivePersistFailure(t *testing.T) {
	failRepo := &failUpdateOnN{Repo: memrepo.New(), after: 2} // +1: envio para aprovação
	svc := plans.New(failRepo, &ai.Fake{}, analytics.NewRecorder(), &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{},
		plans.Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	coord := lessonplan.Actor{UserID: "u", Name: "N", Role: lessonplan.RoleCoordinator, TenantID: tenant}
	prof := lessonplan.Actor{UserID: "u2", Name: "P", Role: lessonplan.RoleProfessor, TenantID: tenant}
	p, err := svc.Create(context.Background(), prof, plans.CreateInput{Info: lessonplan.Info{Title: "T"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SubmitForReview(context.Background(), prof, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Approve(context.Background(), coord, p.ID); err != nil {
		t.Fatal(err)
	}
	_, err = svc.Archive(context.Background(), prof, p.ID)
	if err == nil {
		t.Fatal("Archive deveria falhar no persistChange")
	}
}

func TestTrashPersistFailure(t *testing.T) {
	failRepo := &failUpdateOnN{Repo: memrepo.New(), after: 0}
	svc := plans.New(failRepo, &ai.Fake{}, analytics.NewRecorder(), &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{},
		plans.Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	actor := lessonplan.Actor{UserID: "u", Name: "N", Role: lessonplan.RoleProfessor, TenantID: tenant}
	p, err := svc.Create(context.Background(), actor, plans.CreateInput{Info: lessonplan.Info{Title: "T"}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.Trash(context.Background(), actor, p.ID)
	if err == nil {
		t.Fatal("Trash deveria falhar no persistChange")
	}
}

func TestAIValidationMessageWithFields(t *testing.T) {
	repo := memrepo.New()
	badAI := &invalidTransformAI{}
	svc := plans.New(repo, badAI, analytics.NewRecorder(), &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{},
		plans.Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	actor := lessonplan.Actor{UserID: "u", Name: "N", Role: lessonplan.RoleProfessor, TenantID: tenant}
	p, err := svc.Create(context.Background(), actor, plans.CreateInput{
		Info:    lessonplan.Info{Title: "T"},
		Content: lessonplan.Content{Stages: []lessonplan.Stage{{Name: "A", DurationMinutes: 10}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.ApplyAI(context.Background(), actor, p.ID, plans.AIInput{
		Action: lessonplan.ActionSimplify, ExpectedVersion: 1,
	})
	if err == nil {
		t.Fatal("esperava erro")
	}
	var domainErr *lessonplan.Error
	if !errors.As(err, &domainErr) || domainErr.Code != lessonplan.CodeAIInvalidOutput {
		t.Fatalf("err = %v", err)
	}
}

func TestUnarchivePersistFailure(t *testing.T) {
	failRepo := &failUpdateOnN{Repo: memrepo.New(), after: 3} // +1: envio para aprovação
	svc := plans.New(failRepo, &ai.Fake{}, analytics.NewRecorder(), &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{},
		plans.Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	coord := lessonplan.Actor{UserID: "u", Name: "N", Role: lessonplan.RoleCoordinator, TenantID: tenant}
	prof := lessonplan.Actor{UserID: "u2", Name: "P", Role: lessonplan.RoleProfessor, TenantID: tenant}
	p, err := svc.Create(context.Background(), prof, plans.CreateInput{Info: lessonplan.Info{Title: "T"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SubmitForReview(context.Background(), prof, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Approve(context.Background(), coord, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Archive(context.Background(), prof, p.ID); err != nil {
		t.Fatal(err)
	}
	_, err = svc.Unarchive(context.Background(), prof, p.ID)
	if err == nil {
		t.Fatal("Unarchive deveria falhar no persistChange")
	}
}

func TestRestorePersistFailure(t *testing.T) {
	failRepo := &failUpdateOnN{Repo: memrepo.New(), after: 1}
	svc := plans.New(failRepo, &ai.Fake{}, analytics.NewRecorder(), &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{},
		plans.Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	actor := lessonplan.Actor{UserID: "u", Name: "N", Role: lessonplan.RoleProfessor, TenantID: tenant}
	p, err := svc.Create(context.Background(), actor, plans.CreateInput{Info: lessonplan.Info{Title: "T"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Trash(context.Background(), actor, p.ID); err != nil {
		t.Fatal(err)
	}
	_, err = svc.Restore(context.Background(), actor, p.ID)
	if err == nil {
		t.Fatal("Restore deveria falhar no persistChange")
	}
}

type failUpdateOnN struct {
	*memrepo.Repo
	after int
	n     int
}

func (f *failUpdateOnN) Update(ctx context.Context, p *lessonplan.Plan, expected int) error {
	f.n++
	if f.n > f.after {
		return errors.New("update failed")
	}
	return f.Repo.Update(ctx, p, expected)
}

type invalidTransformAI struct{}

func (invalidTransformAI) Generate(context.Context, lessonplan.WizardInput) (lessonplan.Generated, error) {
	return lessonplan.Generated{}, nil
}

func (invalidTransformAI) Transform(context.Context, lessonplan.TransformInput) (lessonplan.Transformed, error) {
	return lessonplan.Transformed{
		Content: lessonplan.Content{Stages: []lessonplan.Stage{{Name: "", DurationMinutes: 5}}},
		Summary: "bad",
	}, nil
}

func (invalidTransformAI) Sequence(context.Context, lessonplan.SequenceInput) (lessonplan.SequenceOutline, error) {
	return lessonplan.SequenceOutline{}, nil
}

func (d *domainErrAI) Sequence(context.Context, lessonplan.SequenceInput) (lessonplan.SequenceOutline, error) {
	return lessonplan.SequenceOutline{}, d.err
}

func (invalidTransformAI) Clarify(context.Context, lessonplan.WizardInput) (lessonplan.ClarifyOutput, error) {
	return lessonplan.ClarifyOutput{}, nil
}

func (d *domainErrAI) Clarify(context.Context, lessonplan.WizardInput) (lessonplan.ClarifyOutput, error) {
	return lessonplan.ClarifyOutput{}, d.err
}
