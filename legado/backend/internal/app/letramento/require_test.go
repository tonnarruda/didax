package letramento

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// SPEC-023 LF-04: com limite, só o professor escolhido passa; os outros
// papéis não contam no limite. Sem limite, todo professor passa.
func TestRequire(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	limited, _ := school.New("sch_l", "Com limite", time.Now())
	limited.Modules = school.WithFluency([]school.Module{})
	limited.FluencyLimit = 1
	limited.FluencyTeachers = []string{"usr_in"}
	open, _ := school.New("sch_o", "Sem limite", time.Now())
	open.Modules = school.WithFluency([]school.Module{})
	_ = repo.InsertSchool(ctx, limited)
	_ = repo.InsertSchool(ctx, open)
	svc := New(repo, repo, repo, nil)

	cases := []struct {
		name    string
		actor   lessonplan.Actor
		blocked bool
	}{
		{"professor escolhido", lessonplan.Actor{UserID: "usr_in", Role: lessonplan.RoleProfessor, TenantID: "sch_l"}, false},
		{"professor fora da lista", lessonplan.Actor{UserID: "usr_out", Role: lessonplan.RoleProfessor, TenantID: "sch_l"}, true},
		{"aluno não conta no limite", lessonplan.Actor{UserID: "usr_al", Role: lessonplan.RoleStudent, TenantID: "sch_l"}, false},
		{"coordenação não conta no limite", lessonplan.Actor{UserID: "usr_co", Role: lessonplan.RoleCoordinator, TenantID: "sch_l"}, false},
		{"administração não conta no limite", lessonplan.Actor{UserID: "usr_ad", Role: lessonplan.RoleAdmin, TenantID: "sch_l"}, false},
		{"sem limite, todo professor passa", lessonplan.Actor{UserID: "usr_out", Role: lessonplan.RoleProfessor, TenantID: "sch_o"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := svc.Require(ctx, c.actor)
			if c.blocked {
				if lessonplan.CodeOf(err) != lessonplan.CodeLetramentoNotAllowed {
					t.Fatalf("erro = %v, quer letramento_not_allowed", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("erro = %v, quer nil", err)
			}
		})
	}
}

// Escola que não existe: o erro do repositório sobe, não vira "liberado".
func TestRequireUnknownSchool(t *testing.T) {
	svc := New(memrepo.New(), nil, nil, nil)
	err := svc.Require(context.Background(), lessonplan.Actor{UserID: "usr_x", Role: lessonplan.RoleProfessor, TenantID: "sch_nada"})
	if err == nil {
		t.Fatal("escola inexistente não pode liberar o professor")
	}
}
