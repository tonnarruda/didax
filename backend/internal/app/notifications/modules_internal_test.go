package notifications

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/notification"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// SPEC-022 MD-25: aviso de módulo desligado sai do sino; o do núcleo fica.
func TestNotificationsByModule(t *testing.T) {
	const lowAttendance notification.Kind = "low_attendance" // aviso hipotético de Vida escolar
	moduleOf := func(k notification.Kind) school.Module {
		if k == lowAttendance {
			return school.ModuleVidaEscolar
		}
		return k.Module()
	}
	items := []Item{{ID: "a", Kind: notification.KindEvent}, {ID: "b", Kind: lowAttendance}}

	off := school.WithModules(context.Background(), school.School{Modules: []school.Module{school.ModuleFamilia}})
	if got := byModule(off, items, moduleOf); len(got) != 1 || got[0].ID != "a" {
		t.Fatalf("sem Vida escolar = %+v", got)
	}
	on := school.WithModules(context.Background(), school.School{Modules: []school.Module{school.ModuleVidaEscolar}})
	if got := byModule(on, items, moduleOf); len(got) != 2 {
		t.Fatalf("com Vida escolar = %+v", got)
	}
	// Os avisos de hoje são todos do núcleo.
	for _, k := range []notification.Kind{notification.KindEvent, notification.KindPendingCorrections, notification.KindPlanReturned,
		notification.KindAICredits, notification.KindClassBelow, notification.KindRecurrentDifficulty, notification.KindInterventionDone} {
		if k.Module() != "" {
			t.Errorf("%s tem módulo %s", k, k.Module())
		}
	}
}
