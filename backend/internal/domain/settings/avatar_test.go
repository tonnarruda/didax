package settings

import (
	"bytes"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestNewAvatarAceitaSoImagem(t *testing.T) {
	now := time.Date(2026, 11, 15, 10, 0, 0, 0, time.UTC)
	cases := map[string]struct {
		data []byte
		ct   string
	}{
		"jpeg": {[]byte{0xFF, 0xD8, 0xFF, 0xE0, 1, 2}, "image/jpeg"},
		"png":  {[]byte("\x89PNG\r\n\x1a\nresto"), "image/png"},
		"webp": {[]byte("RIFF\x00\x00\x00\x00WEBPVP8 "), "image/webp"},
	}
	for name, tc := range cases {
		got, err := NewAvatar("u", "t", tc.data, now)
		if err != nil {
			t.Fatalf("%s: erro inesperado %v", name, err)
		}
		if got.ContentType != tc.ct {
			t.Fatalf("%s: content type %q, quer %q", name, got.ContentType, tc.ct)
		}
	}
}

func TestNewAvatarRecusa(t *testing.T) {
	now := time.Now()
	cases := map[string][]byte{
		"vazio":        nil,
		"svg":          []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`),
		"html":         []byte("<html>"),
		"muito_grande": append([]byte{0xFF, 0xD8, 0xFF}, bytes.Repeat([]byte{0}, MaxAvatarBytes)...),
	}
	for name, data := range cases {
		if _, err := NewAvatar("u", "t", data, now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Fatalf("%s: quer inválido, veio %v", name, err)
		}
	}
}

func TestCanSetAvatarDeixaAlunoDeFora(t *testing.T) {
	for role, want := range map[lessonplan.Role]bool{
		lessonplan.RoleProfessor: true, lessonplan.RoleCoordinator: true,
		lessonplan.RoleAdmin: true, lessonplan.RoleStudent: false,
	} {
		if got := CanSetAvatar(lessonplan.Actor{Role: role}); got != want {
			t.Fatalf("%s: quer %v, veio %v", role, want, got)
		}
	}
}
