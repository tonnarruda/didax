package fluencykit_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/fluencykit"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestLocalStorageRejectsTraversal(t *testing.T) {
	t.Setenv("BLOB_ENCRYPTION_KEY", "")
	store, err := fluencykit.NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := store.Put(ctx, "../secret", []byte("x"), "text/plain"); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Put traversal = %v", err)
	}
	if _, _, err := store.Get(ctx, "/etc/passwd"); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Get absoluto = %v", err)
	}
}

func TestLocalStorageEncryptsOnDisk(t *testing.T) {
	t.Setenv("BLOB_ENCRYPTION_KEY", "")
	dir := t.TempDir()
	store, err := fluencykit.NewLocalStorage(dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	plain := []byte("voz-da-crianca")
	if err := store.Put(ctx, "sch_a/a1", plain, "audio/webm"); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "sch_a", "a1"))
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) == string(plain) {
		t.Fatal("blob em claro no disco")
	}
	got, _, err := store.Get(ctx, "sch_a/a1")
	if err != nil || string(got) != string(plain) {
		t.Fatalf("Get = %q %v", got, err)
	}
	info, err := os.Stat(filepath.Join(dir, "sch_a", "a1"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("perm = %o, quer 0600", info.Mode().Perm())
	}
}

func TestLocalStoragePurgeOlderThan(t *testing.T) {
	t.Setenv("BLOB_ENCRYPTION_KEY", "")
	dir := t.TempDir()
	store, err := fluencykit.NewLocalStorage(dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := store.Put(ctx, "old", []byte("a"), ""); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-48 * time.Hour)
	if err := os.Chtimes(filepath.Join(dir, "old"), old, old); err != nil {
		t.Fatal(err)
	}
	keys, err := store.PurgeOlderThan(ctx, 24*time.Hour)
	if err != nil || len(keys) != 1 || keys[0] != "old" {
		t.Fatalf("purge = %v %v", keys, err)
	}
}

func TestLocalStoragePurgeBefore(t *testing.T) {
	t.Setenv("BLOB_ENCRYPTION_KEY", "")
	dir := t.TempDir()
	store, err := fluencykit.NewLocalStorage(dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := store.Put(ctx, "old-scan", []byte("a"), ""); err != nil {
		t.Fatal(err)
	}
	lastYear := time.Date(time.Now().UTC().Year()-1, 6, 1, 12, 0, 0, 0, time.UTC)
	if err := os.Chtimes(filepath.Join(dir, "old-scan"), lastYear, lastYear); err != nil {
		t.Fatal(err)
	}
	cutoff := time.Date(time.Now().UTC().Year(), 1, 1, 0, 0, 0, 0, time.UTC)
	keys, err := store.PurgeBefore(ctx, cutoff)
	if err != nil || len(keys) != 1 || keys[0] != "old-scan" {
		t.Fatalf("PurgeBefore = %v %v", keys, err)
	}
}

func blobKeyHex(t *testing.T) string {
	t.Helper()
	return strings.Repeat("ab", 32)
}

func TestLocalStoragePersistsEnvKeyToDisk(t *testing.T) {
	dir := t.TempDir()
	hexKey := blobKeyHex(t)
	t.Setenv("BLOB_ENCRYPTION_KEY", hexKey)
	store, err := fluencykit.NewLocalStorage(dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	plain := []byte("voz")
	if err := store.Put(ctx, "a1", plain, ""); err != nil {
		t.Fatal(err)
	}
	onDisk, err := os.ReadFile(filepath.Join(dir, ".key"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(onDisk)) != hexKey {
		t.Fatalf(".key = %q, quer a env persistida", onDisk)
	}
	t.Setenv("BLOB_ENCRYPTION_KEY", "")
	again, err := fluencykit.NewLocalStorage(dir)
	if err != nil {
		t.Fatal(err)
	}
	got, _, err := again.Get(ctx, "a1")
	if err != nil || string(got) != string(plain) {
		t.Fatalf("Get após remover env = %q %v", got, err)
	}
}

func TestLocalStorageRejectsEnvKeyMismatch(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("BLOB_ENCRYPTION_KEY", "")
	if _, err := fluencykit.NewLocalStorage(dir); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BLOB_ENCRYPTION_KEY", blobKeyHex(t))
	if _, err := fluencykit.NewLocalStorage(dir); err == nil {
		t.Fatal("env diferente do .key deveria falhar")
	}
}

func TestLocalStorageRejectsCorruptKeyFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("BLOB_ENCRYPTION_KEY", "")
	if err := os.WriteFile(filepath.Join(dir, ".key"), []byte("nao-e-chave\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := fluencykit.NewLocalStorage(dir); err == nil {
		t.Fatal(".key inválido sem env não deve gerar chave nova")
	}
}
