package fluency_test

import (
	"testing"

	app "github.com/tonnarruda/didax/backend/internal/app/fluency"
)

func TestSHA256HexIsStable(t *testing.T) {
	a := app.SHA256Hex([]byte("abc"))
	b := app.SHA256Hex([]byte("abc"))
	if a == "" || a != b {
		t.Fatalf("checksum = %s %s", a, b)
	}
	if app.SHA256Hex([]byte("abd")) == a {
		t.Fatal("checksum deve mudar com o conteúdo")
	}
}
