package audit

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func actor(role lessonplan.Role) lessonplan.Actor {
	return lessonplan.Actor{UserID: "usr_1", Name: "Pessoa", Role: role, TenantID: "sch_a"}
}

func TestRecordSurvivesCanceledRequestAndSkipsNoChange(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)}
	s := New(repo, clock, &sys.SeqIDGen{}, nil)

	// O cliente fechou a aba logo depois de salvar: o histórico entra mesmo assim.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s.Record(ctx, actor(lessonplan.RoleProfessor), audit.Entry{Action: audit.GradeChange, Target: "submission:1",
		Changes: []audit.Change{{Field: "Nota", Before: "7", After: "8"}}})
	// Salvar a mesma nota não gera linha.
	s.Record(context.Background(), actor(lessonplan.RoleProfessor), audit.Entry{Action: audit.GradeChange, Target: "submission:1"})

	got, err := s.List(context.Background(), actor(lessonplan.RoleAdmin), Filter{})
	if err != nil || len(got) != 1 {
		t.Fatalf("histórico = %+v, %v", got, err)
	}
	if e := got[0]; e.ActorName != "Pessoa" || e.TenantID != "sch_a" || e.Origin != audit.OriginApp || !e.At.Equal(clock.T) {
		t.Fatalf("entrada = %+v", e)
	}
}

func TestListAccess(t *testing.T) {
	s := New(memrepo.New(), sys.NewClock(), &sys.SeqIDGen{}, nil)
	for role, ok := range map[lessonplan.Role]bool{
		lessonplan.RoleAdmin: true, lessonplan.RoleCoordinator: true, lessonplan.RoleProfessor: false, lessonplan.RoleStudent: false,
	} {
		_, err := s.List(context.Background(), actor(role), Filter{})
		if (err == nil) != ok {
			t.Errorf("%s lendo o histórico: err=%v, quer permitido=%v", role, err, ok)
		}
	}
	if _, err := s.ListForSchool(context.Background(), "", Filter{}); err == nil {
		t.Fatal("backoffice sem escola tem que ser recusado")
	}
}

func TestFormat(t *testing.T) {
	v := 7.5
	if audit.FormatScore(&v) != "7,5" || audit.FormatScore(nil) != "" || audit.FormatPercent(75) != "75%" {
		t.Fatal("formato")
	}
	if audit.PeriodLabel("1º bimestre", "2026-02-02", "2026-04-30") != "1º bimestre: 02/02/2026 a 30/04/2026" {
		t.Fatal("período")
	}
}

// F4-03: exportar os dados de um aluno não altera nada, mas o ato é o
// registro (a tela promete que a exportação fica no histórico).
func TestPrivacyExportRecordedWithoutChanges(t *testing.T) {
	s := New(memrepo.New(), &sys.FixedClock{T: time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)}, &sys.SeqIDGen{}, nil)
	s.Record(context.Background(), actor(lessonplan.RoleAdmin), audit.Entry{Action: audit.PrivacyExport, Target: "student:stu_1", TargetLabel: "Ana Souza"})
	got, err := s.List(context.Background(), actor(lessonplan.RoleAdmin), Filter{})
	if err != nil || len(got) != 1 || got[0].Action != audit.PrivacyExport {
		t.Fatalf("histórico = %+v, %v", got, err)
	}
}
