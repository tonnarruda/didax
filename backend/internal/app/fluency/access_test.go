package fluency_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/fluencykit"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	appfluency "github.com/tonnarruda/didax/backend/internal/app/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// F0-05: fluência segue a regra dos conteúdos. Administração publica a tarefa
// de outro professor; coordenação vê, mas não publica; outro professor nem vê.
func TestFluencyPublishFollowsMatrix(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	store, err := fluencykit.NewLocalStorage(filepath.Join(t.TempDir(), "audio"))
	if err != nil {
		t.Fatal(err)
	}
	svc := appfluency.New(repo, repo, store, fluencykit.FakeSTT{}, fluencykit.FakeAI{}, &sys.FixedClock{T: time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)}, &sys.SeqIDGen{})
	ana := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	task := func() string {
		t.Helper()
		tk, err := svc.Create(ctx, ana, appfluency.CreateInput{Title: "Ditado", Modality: fluency.ModalityDictation,
			Words: []string{"casa", "bola", "sol", "mar", "lua"}, ClassIDs: []string{"cls_1"}})
		if err != nil {
			t.Fatal(err)
		}
		return tk.ID
	}
	bia := lessonplan.Actor{UserID: "usr_bia", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	coord := lessonplan.Actor{UserID: "usr_c", TenantID: "sch_a", Role: lessonplan.RoleCoordinator}
	admin := lessonplan.Actor{UserID: "usr_adm", TenantID: "sch_a", Role: lessonplan.RoleAdmin}

	if _, err := svc.Publish(ctx, bia, task()); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outra professora: err=%v, quer not_found", err)
	}
	if _, err := svc.Publish(ctx, coord, task()); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("coordenação: err=%v, quer forbidden", err)
	}
	if _, err := svc.Publish(ctx, admin, task()); err != nil {
		t.Fatalf("administração publica tarefa de outro professor: %v", err)
	}
}
