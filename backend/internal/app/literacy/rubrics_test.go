package literacy

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

var t0 = time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

func newSvc(t *testing.T) (*Service, *memrepo.Repo) {
	t.Helper()
	fakeAI := &ai.Fake{}
	repo := memrepo.New()
	s := New(Deps{Rubrics: repo, Prompts: repo, AI: fakeAI, Clock: &sys.FixedClock{T: t0}, IDs: &sys.SeqIDGen{}})
	if err := s.SeedDefaults(context.Background()); err != nil {
		t.Fatal(err)
	}
	return s, repo
}

func actor(role lessonplan.Role, user string) lessonplan.Actor {
	return lessonplan.Actor{UserID: user, Role: role, TenantID: "sch_a"}
}

var (
	prof  = actor(lessonplan.RoleProfessor, "usr_prof")
	prof2 = actor(lessonplan.RoleProfessor, "usr_prof2")
	admin = actor(lessonplan.RoleAdmin, "usr_admin")
	coord = actor(lessonplan.RoleCoordinator, "usr_coord")
	aluno = actor(lessonplan.RoleStudent, "usr_aluno")
)

// RB-03, RB-05: rubrica DIDAX só se duplica; a cópia ganha versões; a
// versão antiga continua legível e aposentada.
func TestRubricLifecycle(t *testing.T) {
	ctx := context.Background()
	s, _ := newSvc(t)
	list, err := s.ListRubrics(ctx, prof, ports.RubricFilter{Grade: "EF4", Genre: lit.GenreNarrativa})
	if err != nil || len(list) != 1 {
		t.Fatalf("rubricas para EF4 × narrativa = %v %v", list, err)
	}
	didax := list[0]
	if _, err := s.NewRubricVersion(ctx, admin, didax.ID, RubricInput{Name: "x", Stage: didax.Stage, Criteria: didax.Criteria}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("editar DIDAX = %v, quer forbidden", err)
	}
	cp, err := s.DuplicateRubric(ctx, prof, didax.ID)
	if err != nil || cp.Global() || cp.CopiedFrom != didax.ID || cp.Version != 1 {
		t.Fatalf("cópia = %+v %v", cp, err)
	}
	in := RubricInput{Name: "Minha rubrica", Stage: cp.Stage, Grades: cp.Grades, Genres: cp.Genres, Criteria: cp.Criteria[:2]}
	v2, err := s.NewRubricVersion(ctx, prof, cp.ID, in)
	if err != nil || v2.Version != 2 || v2.RubricID != cp.RubricID || len(v2.Criteria) != 2 || v2.Provisional {
		t.Fatalf("versão 2 = %+v %v", v2, err)
	}
	old, err := s.ResolveRubric(ctx, "sch_a", cp.RubricID, 1)
	if err != nil || old.Status != lit.RubricRetired || len(old.Criteria) == 2 {
		t.Fatalf("versão 1 depois da edição = %+v %v", old, err)
	}
	if _, err := s.NewRubricVersion(ctx, prof, cp.ID, in); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("editar versão substituída = %v, quer conflict", err)
	}
}

func TestRubricPermissions(t *testing.T) {
	ctx := context.Background()
	s, _ := newSvc(t)
	base := lit.DefaultRubrics(t0)[1]
	in := RubricInput{Name: "Da escola", Stage: base.Stage, Criteria: base.Criteria}
	mine, err := s.CreateRubric(ctx, prof, in)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		do   func() error
		want lessonplan.Code
	}{
		{"coordenação lê", func() error { _, err := s.ListRubrics(ctx, coord, ports.RubricFilter{}); return err }, ""},
		{"coordenação não cria", func() error { _, err := s.CreateRubric(ctx, coord, in); return err }, lessonplan.CodeForbidden},
		{"aluno não lê rubricas", func() error { _, err := s.ListRubrics(ctx, aluno, ports.RubricFilter{}); return err }, lessonplan.CodeForbidden},
		{"outro professor não edita", func() error { _, err := s.NewRubricVersion(ctx, prof2, mine.ID, in); return err }, lessonplan.CodeForbidden},
		{"administração edita", func() error { _, err := s.NewRubricVersion(ctx, admin, mine.ID, in); return err }, ""},
		{"rubrica inválida", func() error {
			_, err := s.CreateRubric(ctx, prof, RubricInput{Name: "", Stage: base.Stage})
			return err
		}, lessonplan.CodeValidation},
		{"outra escola não vê", func() error {
			_, err := s.GetRubric(ctx, lessonplan.Actor{UserID: "u", Role: lessonplan.RoleProfessor, TenantID: "sch_b"}, mine.ID)
			return err
		}, lessonplan.CodeNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.do()
			if c.want == "" && err != nil {
				t.Fatalf("erro = %v, quer nil", err)
			}
			if c.want != "" && lessonplan.CodeOf(err) != c.want {
				t.Fatalf("erro = %v, quer %s", err, c.want)
			}
		})
	}
}
