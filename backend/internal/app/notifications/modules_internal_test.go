package notifications

import (
	"context"
	"reflect"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/notification"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// SPEC-022 MD-25, DIDAX-COM-004: aviso de recurso desligado sai do sino; o
// da base fica. Aviso de dois recursos aparece com qualquer um.
func TestNotificationsByModule(t *testing.T) {
	const lowAttendance notification.Kind = "low_attendance" // aviso hipotético de Família e boletim
	modulesOf := func(k notification.Kind) []school.Module {
		if k == lowAttendance {
			return []school.Module{school.ModuleFamiliaBoletim}
		}
		return k.Modules()
	}
	items := []Item{{ID: "a", Kind: notification.KindEvent}, {ID: "b", Kind: lowAttendance}, {ID: "c", Kind: notification.KindLiteracyActivity}}

	off := school.WithModules(context.Background(), school.School{Modules: school.CoreModules()})
	if got := byModule(off, items, modulesOf); len(got) != 1 || got[0].ID != "a" {
		t.Fatalf("só o Core = %+v", got)
	}
	on := school.WithModules(context.Background(), school.School{Modules: []school.Module{school.ModuleFamiliaBoletim, school.ModuleRedacaoEnem}})
	if got := byModule(on, items, modulesOf); len(got) != 3 {
		t.Fatalf("com Família e ENEM = %+v", got)
	}
	// Da base: eventos, correções, plano devolvido, turma abaixo da média e
	// limite de professores.
	for _, k := range []notification.Kind{notification.KindEvent, notification.KindPendingCorrections, notification.KindPlanReturned,
		notification.KindClassBelow, notification.KindTeacherLimit} {
		if len(k.Modules()) != 0 {
			t.Errorf("%s tem recursos %v", k, k.Modules())
		}
	}
	if got := notification.KindRecurrentDifficulty.Modules(); !reflect.DeepEqual(got, []school.Module{school.ModuleDiagnostico}) {
		t.Errorf("dificuldade recorrente = %v", got)
	}
	if got := notification.KindInterventionDone.Modules(); !reflect.DeepEqual(got, []school.Module{school.ModuleIntervencoes}) {
		t.Errorf("intervenção concluída = %v", got)
	}
}
