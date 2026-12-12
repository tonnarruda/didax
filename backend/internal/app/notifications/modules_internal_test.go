package notifications

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/notification"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// SPEC-022 MD-25: aviso de módulo desligado sai do sino; o do núcleo fica.
func TestNotificationsByModule(t *testing.T) {
	const lowAttendance notification.Kind = "low_attendance" // aviso hipotético do Gestão
	moduleOf := func(k notification.Kind) school.Module {
		if k == lowAttendance {
			return school.ModuleGestao
		}
		return k.Module()
	}
	items := []Item{{ID: "a", Kind: notification.KindEvent}, {ID: "b", Kind: lowAttendance}}

	off := school.WithModules(context.Background(), school.School{Modules: []school.Module{school.ModuleFluencia}})
	if got := byModule(off, items, moduleOf); len(got) != 1 || got[0].ID != "a" {
		t.Fatalf("sem o Gestão = %+v", got)
	}
	on := school.WithModules(context.Background(), school.School{Modules: []school.Module{school.ModuleGestao}})
	if got := byModule(on, items, moduleOf); len(got) != 2 {
		t.Fatalf("com o Gestão = %+v", got)
	}
	// Do núcleo: eventos, correções, plano devolvido, créditos, turma abaixo
	// da média (leva a Relatórios) e limite de professores.
	for _, k := range []notification.Kind{notification.KindEvent, notification.KindPendingCorrections, notification.KindPlanReturned,
		notification.KindAICredits, notification.KindClassBelow, notification.KindTeacherLimit} {
		if k.Module() != "" {
			t.Errorf("%s tem módulo %s", k, k.Module())
		}
	}
	// Levam ao diagnóstico e às intervenções: Gestão.
	for _, k := range []notification.Kind{notification.KindRecurrentDifficulty, notification.KindInterventionDone} {
		if k.Module() != school.ModuleGestao {
			t.Errorf("%s com módulo %q, quer gestao", k, k.Module())
		}
	}
}
