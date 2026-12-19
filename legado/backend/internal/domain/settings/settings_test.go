package settings_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/settings"
)

func TestNewAplicaPadroes(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	got := settings.New("usr_1", "sch_1", "Ana", now)
	if got.Locale != "pt-BR" || !got.NotifyEvents || !got.NotifyGrades {
		t.Fatalf("configurações padrão inválidas: %+v", got)
	}
	if got.QuickActions == nil {
		t.Fatal("quick_actions deve ser uma lista vazia")
	}
}

func TestPatch(t *testing.T) {
	cases := []struct {
		name string
		in   settings.Patch
		code lessonplan.Code
	}{
		{name: "válido", in: settings.Patch{Locale: ptr("en-US")}},
		{name: "nome vazio", in: settings.Patch{DisplayName: ptr("  ")}, code: lessonplan.CodeValidation},
		{name: "locale inválido", in: settings.Patch{Locale: ptr("portugues")}, code: lessonplan.CodeValidation},
		{name: "ação vazia", in: settings.Patch{QuickActions: &[]string{""}}, code: lessonplan.CodeValidation},
		{name: "ação duplicada", in: settings.Patch{QuickActions: &[]string{"calendar", "calendar"}}, code: lessonplan.CodeValidation},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := settings.New("usr_1", "sch_1", "Ana", time.Now())
			err := s.Apply(tc.in, time.Now().Add(time.Minute))
			if lessonplan.CodeOf(err) != tc.code && !(err == nil && tc.code == "") {
				t.Fatalf("código = %q, erro = %v", lessonplan.CodeOf(err), err)
			}
		})
	}
}

func ptr(v string) *string { return &v }
