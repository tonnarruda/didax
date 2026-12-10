package letramento

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// Quem dá Língua Portuguesa vem marcado e logo depois dos escolhidos;
// professor desativado não aparece.
func TestViewSuggestsPortugueseTeachers(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	sc, _ := school.New("sch_x", "Escola X", time.Now())
	sc.Modules = school.WithFluency([]school.Module{})
	_ = repo.InsertSchool(ctx, sc)
	for _, u := range []domainid.User{
		{ID: "usr_z", Name: "Zeca", Email: "z@x.com", Role: lessonplan.RoleProfessor, TenantID: "sch_x", Status: domainid.StatusActive},
		{ID: "usr_a", Name: "Ana", Email: "a@x.com", Role: lessonplan.RoleProfessor, TenantID: "sch_x", Status: domainid.StatusActive},
		{ID: "usr_d", Name: "Desativado", Email: "d@x.com", Role: lessonplan.RoleProfessor, TenantID: "sch_x", Status: domainid.StatusDisabled},
		{ID: "usr_c", Name: "Coord", Email: "c@x.com", Role: lessonplan.RoleCoordinator, TenantID: "sch_x", Status: domainid.StatusActive},
	} {
		u := u
		_ = repo.InsertUser(ctx, &u)
	}
	_ = repo.InsertClass(ctx, &classroom.Class{ID: "cls_1", TenantID: "sch_x", Name: "5º A",
		Teachers: []classroom.Assignment{{TeacherID: "usr_z", Subject: "Língua Portuguesa"}, {TeacherID: "usr_a", Subject: "Matemática"}}})

	v, err := New(repo, repo, repo, nil).View(ctx, "sch_x")
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Teachers) != 2 || v.Teachers[0].ID != "usr_z" || !v.Teachers[0].Portuguese || v.Teachers[1].Portuguese {
		t.Fatalf("professores = %+v", v.Teachers)
	}
	if !Portuguese("portugues") || !Portuguese("LÍNGUA PORTUGUESA") || Portuguese("Matemática") {
		t.Fatal("Portuguese")
	}
}
