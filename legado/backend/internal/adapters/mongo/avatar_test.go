package mongo_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	domainsettings "github.com/tonnarruda/didax/backend/internal/domain/settings"
)

func TestAvatarRoundTrip(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()

	if _, err := repo.GetAvatar(ctx, tenant, "usr_1"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("sem foto: quer not_found, veio %v", err)
	}
	first, err := domainsettings.NewAvatar("usr_1", tenant, []byte{0xFF, 0xD8, 0xFF, 1}, t0)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.UpsertAvatar(ctx, first); err != nil {
		t.Fatal(err)
	}
	second, _ := domainsettings.NewAvatar("usr_1", tenant, []byte("\x89PNG\r\n\x1a\n2"), t0)
	if err := repo.UpsertAvatar(ctx, second); err != nil {
		t.Fatalf("trocar a foto não pode bater no índice único: %v", err)
	}
	got, err := repo.GetAvatar(ctx, tenant, "usr_1")
	if err != nil || got.ContentType != "image/png" || !bytes.Equal(got.Data, second.Data) {
		t.Fatalf("GetAvatar: %+v, err=%v", got, err)
	}
	if err := repo.DeleteAvatar(ctx, tenant, "usr_1"); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteAvatar(ctx, tenant, "usr_1"); err != nil {
		t.Fatalf("DeleteAvatar idempotente: %v", err)
	}
	if _, err := repo.GetAvatar(ctx, tenant, "usr_1"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("depois de apagar: quer not_found, veio %v", err)
	}
}
