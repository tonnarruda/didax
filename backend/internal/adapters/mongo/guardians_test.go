package mongo_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/guardian"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// F4-02: vínculos por escola, revogação regravada, configuração padrão
// desligada e só da própria escola.
func TestGuardianStore(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	t0 := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	mk := func(id, tenantID, gid, sid string, at time.Time) *guardian.Link {
		l, err := guardian.NewLink(id, tenantID, gid, sid, "cls_7a", "mae", "usr_adm", at)
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	for _, l := range []*guardian.Link{mk("g1", tenant, "usr_g", "s1", t0), mk("g2", tenant, "usr_g", "s2", t0.Add(time.Hour)), mk("g3", "sch_outra", "usr_g", "s1", t0)} {
		if err := repo.InsertGuardianLink(ctx, l); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.InsertGuardianLink(ctx, mk("g1", tenant, "usr_x", "s9", t0)); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("id repetido = %v", err)
	}
	list, err := repo.ListGuardianLinks(ctx, tenant, ports.GuardianLinkFilter{GuardianID: "usr_g"})
	if err != nil || len(list) != 2 || list[0].ID != "g2" || list[1].ID != "g1" {
		t.Fatalf("lista = %+v %v", list, err)
	}
	if l, err := repo.ListGuardianLinks(ctx, tenant, ports.GuardianLinkFilter{StudentID: "s1"}); err != nil || len(l) != 1 {
		t.Fatalf("por aluno = %+v %v", l, err)
	}
	if _, err := repo.FindGuardianLink(ctx, "sch_outra", "g1"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("vínculo de outra escola = %v", err)
	}
	l, _ := repo.FindGuardianLink(ctx, tenant, "g1")
	if err := l.Revoke("usr_adm", t0.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpdateGuardianLink(ctx, l); err != nil {
		t.Fatal(err)
	}
	got, _ := repo.FindGuardianLink(ctx, tenant, "g1")
	if got.Active() || got.RevokedBy != "usr_adm" || got.RevokedAt == nil || !got.RevokedAt.Equal(t0.Add(2*time.Hour)) {
		t.Fatalf("revogado = %+v", got)
	}

	st, err := repo.GuardianSettings(ctx, tenant)
	if err != nil || st.Enabled || st.ReportCard || st.Activities || st.Grades {
		t.Fatalf("padrão = %+v %v", st, err)
	}
	if err := repo.SaveGuardianSettings(ctx, &guardian.Settings{TenantID: tenant, Enabled: true, Grades: true, UpdatedBy: "usr_adm", UpdatedAt: t0}); err != nil {
		t.Fatal(err)
	}
	st, _ = repo.GuardianSettings(ctx, tenant)
	if !st.Enabled || !st.Grades || st.ReportCard || st.UpdatedBy != "usr_adm" {
		t.Fatalf("gravado = %+v", st)
	}
	if other, _ := repo.GuardianSettings(ctx, "sch_outra"); other.Enabled {
		t.Fatal("a configuração vazou para outra escola")
	}
}

// LGPD (F4-03 × F4-02): anonimizar e excluir o aluno apagam os vínculos dele,
// inclusive do aluno só com matrícula (sem conta).
func TestErasureDeletesGuardianLinks(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	c, err := classroom.New("cls_7a", tenant, "usr_prof", "7º A", "7º ano", "Ciências", t0)
	if err != nil {
		t.Fatal(err)
	}
	c.Students = []classroom.Student{{ID: "s_del", Name: "Duda Dias"}, {ID: "s_anon", Name: "Ana Alves"}, {ID: "s_ok", Name: "Otto Ok"}}
	if err := repo.InsertClass(ctx, c); err != nil {
		t.Fatal(err)
	}
	for i, sid := range []string{"s_del", "s_anon", "s_ok", "s_del"} {
		l, _ := guardian.NewLink("gl"+string(rune('a'+i)), tenant, "usr_g"+string(rune('a'+i)), sid, "cls_7a", "pai", "usr_adm", t0)
		if err := repo.InsertGuardianLink(ctx, l); err != nil {
			t.Fatal(err)
		}
	}
	rep, err := repo.DeleteStudent(ctx, tenant, "s_del")
	if err != nil || rep.GuardianLinks != 2 {
		t.Fatalf("exclusão = %+v %v", rep, err)
	}
	rep, err = repo.AnonymizeStudent(ctx, tenant, "s_anon", "Ana Alves", "Aluno removido 1A2B")
	if err != nil || rep.GuardianLinks != 1 {
		t.Fatalf("anonimização = %+v %v", rep, err)
	}
	left, _ := repo.ListGuardianLinks(ctx, tenant, ports.GuardianLinkFilter{})
	if len(left) != 1 || left[0].StudentID != "s_ok" {
		t.Fatalf("sobrou = %+v", left)
	}
}
