package literacy

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/adapters/stt"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// fullSvc monta o serviço com turmas: 5º A (prof, alunos al1 e al2) e 7º B
// (prof2, aluno al3).
func fullSvc(t *testing.T) (*Service, *memrepo.Repo, *sys.FixedClock) {
	t.Helper()
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: t0}
	s := New(Deps{Rubrics: repo, Prompts: repo, Activities: repo, Classes: repo, Notifications: repo, AI: &ai.Fake{},
		Submissions: repo, Jobs: repo, Results: repo, Topics: repo, Reading: repo, ReadingAudio: &memBlobs{}, Speech: &stt.Fake{}, Credits: &fakeCredits{}, Catalog: catalogo{}, Clock: clock, IDs: &sys.SeqIDGen{}, Interventions: repo})
	if err := s.SeedDefaults(ctx); err != nil {
		t.Fatal(err)
	}
	for _, c := range []*classroom.Class{
		{ID: "cls_5a", TenantID: "sch_a", Name: "5º A", Grade: "5º ano",
			Teachers: []classroom.Assignment{{TeacherID: "usr_prof", Subject: "Língua Portuguesa"}},
			Students: []classroom.Student{{ID: "al1", Name: "Ana"}, {ID: "al2", Name: "Beto"}}},
		{ID: "cls_2a", TenantID: "sch_a", Name: "2º A", Grade: "2º ano",
			Teachers: []classroom.Assignment{{TeacherID: "usr_prof", Subject: "Língua Portuguesa"}},
			Students: []classroom.Student{{ID: "al6", Name: "Fabi"}}},
		{ID: "cls_3em", TenantID: "sch_a", Name: "3º EM", Grade: "3º ano EM",
			Teachers: []classroom.Assignment{{TeacherID: "usr_prof", Subject: "Língua Portuguesa"}},
			Students: []classroom.Student{{ID: "al4", Name: "Duda"}}},
		{ID: "cls_9a", TenantID: "sch_a", Name: "9º A", Grade: "9º ano",
			Teachers: []classroom.Assignment{{TeacherID: "usr_prof", Subject: "Língua Portuguesa"}},
			Students: []classroom.Student{{ID: "al5", Name: "Edu"}}},
		{ID: "cls_7b", TenantID: "sch_a", Name: "7º B", Grade: "7º ano",
			Teachers: []classroom.Assignment{{TeacherID: "usr_prof2", Subject: "Língua Portuguesa"}},
			Students: []classroom.Student{{ID: "al3", Name: "Caio"}}},
	} {
		if err := repo.InsertClass(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	return s, repo, clock
}

func approved(t *testing.T, s *Service, a lessonplan.Actor) *lit.WritingPrompt {
	t.Helper()
	ctx := context.Background()
	p, err := s.CreatePrompt(ctx, a, relatoOK())
	if err != nil {
		t.Fatal(err)
	}
	if p, err = s.ApprovePrompt(ctx, a, p.ID); err != nil {
		t.Fatal(err)
	}
	return p
}

func student(id string) lessonplan.Actor {
	return lessonplan.Actor{UserID: id, Role: lessonplan.RoleStudent, TenantID: "sch_a"}
}

func TestActivityPublishAndVisibility(t *testing.T) {
	ctx := context.Background()
	s, repo, clock := fullSvc(t)
	p := approved(t, s, prof)

	if _, err := s.CreateActivity(ctx, prof, lit.ActivityInput{PromptID: p.ID, ClassIDs: []string{"cls_7b"}}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("publicar na turma de outro professor = %v", err)
	}
	if _, err := s.CreateActivity(ctx, prof, lit.ActivityInput{PromptID: p.ID, ClassIDs: []string{"cls_5a"}, StudentIDs: []string{"al3"}}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("aluno de outra turma = %v", err)
	}
	res, err := s.CreateActivity(ctx, admin, lit.ActivityInput{PromptID: p.ID, ClassIDs: []string{"cls_7b"}})
	if err != nil || len(res.Warnings) != 1 {
		t.Fatalf("administração publica com aviso de série = %+v %v", res, err)
	}
	res, err = s.CreateActivity(ctx, prof, lit.ActivityInput{PromptID: p.ID, ClassIDs: []string{"cls_5a"}, MaxRewrites: 1})
	if err != nil || len(res.Warnings) != 0 || res.Activity.RubricVersion != 1 {
		t.Fatalf("criar = %+v %v", res, err)
	}
	id := res.Activity.ID
	if list, _ := s.ListActivities(ctx, student("al1"), ports.ActivityFilter{}); len(list) != 0 {
		t.Fatal("rascunho apareceu para o aluno")
	}
	if _, err := s.PublishActivity(ctx, prof2, id); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outro professor publica = %v", err)
	}
	if _, err := s.PublishActivity(ctx, prof, id); err != nil {
		t.Fatal(err)
	}
	for _, al := range []string{"al1", "al2"} {
		n, err := repo.ListNotifications(ctx, "sch_a", al, 10)
		if err != nil || len(n) != 1 || n[0].Link != "/letramento/producao-textual" {
			t.Fatalf("aviso para %s = %v %v", al, n, err)
		}
	}
	if n, _ := repo.ListNotifications(ctx, "sch_a", "al3", 10); len(n) != 0 {
		t.Fatal("aluno de outra turma foi avisado")
	}
	if list, _ := s.ListActivities(ctx, student("al1"), ports.ActivityFilter{}); len(list) != 1 {
		t.Fatalf("aluno da turma vê %d atividades", len(list))
	}
	if _, err := s.GetActivity(ctx, student("al3"), id); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("aluno de outra turma lê = %v", err)
	}
	if list, _ := s.ListActivities(ctx, coord, ports.ActivityFilter{}); len(list) != 2 {
		t.Fatalf("coordenação vê %d atividades", len(list))
	}
	clock.T = clock.T.Add(time.Hour)
	if a, err := s.CloseActivity(ctx, prof, id); err != nil || a.Status != lit.ActivityClosed {
		t.Fatalf("encerrar = %v", err)
	}
}
