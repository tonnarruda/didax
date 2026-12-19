package quizzes_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/quizzes"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

var (
	ana   = lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	bia   = lessonplan.Actor{UserID: "usr_bia", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	coord = lessonplan.Actor{UserID: "usr_coo", Role: lessonplan.RoleCoordinator, TenantID: "sch_a"}
	aluno = lessonplan.Actor{UserID: "usr_alu", Role: lessonplan.RoleStudent, TenantID: "sch_a"}
	outra = lessonplan.Actor{UserID: "usr_out", Role: lessonplan.RoleProfessor, TenantID: "sch_b"}
)

type fixture struct {
	ctx   context.Context
	repo  *memrepo.Repo
	svc   *quizzes.Service
	clock *sys.FixedClock
}

func setup() fixture {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)}
	return fixture{ctx: context.Background(), repo: repo, clock: clock,
		svc: quizzes.New(repo, repo, clock, &sys.SeqIDGen{})}
}

func code(err error) lessonplan.Code {
	var e *lessonplan.Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

// QZ-01, QZ-03: dono cria e edita; versão protege contra a outra aba.
func TestCreateAndUpdate(t *testing.T) {
	f := setup()
	q, err := f.svc.Create(f.ctx, ana, quiz.Input{})
	if err != nil || q.OwnerID != "usr_ana" || len(q.Questions) != 1 {
		t.Fatalf("Create = %+v, %v", q, err)
	}
	title := "Planetas"
	up, err := f.svc.Update(f.ctx, ana, q.ID, 1, quiz.Patch{Title: &title})
	if err != nil || up.Version != 2 || up.Title != "Planetas" {
		t.Fatalf("Update = %+v, %v", up, err)
	}
	// A outra aba ainda acha que está na versão 1.
	other := "Outro"
	if _, err := f.svc.Update(f.ctx, ana, q.ID, 1, quiz.Patch{Title: &other}); code(err) != lessonplan.CodeVersionConflict {
		t.Fatalf("versão velha deveria dar 409, veio %v", err)
	}
	got, _ := f.svc.Get(f.ctx, ana, q.ID)
	if got.Title != "Planetas" {
		t.Fatalf("gravou por cima: %q", got.Title)
	}
}

// QZ-01: matriz de acesso. Coordenação lê, não edita; aluno e outra escola não veem.
func TestAccess(t *testing.T) {
	f := setup()
	q, _ := f.svc.Create(f.ctx, ana, quiz.Input{Title: "Frações"})
	if _, err := f.svc.Get(f.ctx, coord, q.ID); err != nil {
		t.Fatalf("coordenação deveria ler: %v", err)
	}
	title := "x"
	if _, err := f.svc.Update(f.ctx, coord, q.ID, 1, quiz.Patch{Title: &title}); code(err) != lessonplan.CodeForbidden {
		t.Fatalf("coordenação editando: %v", err)
	}
	if _, err := f.svc.Get(f.ctx, bia, q.ID); code(err) != lessonplan.CodeNotFound {
		t.Fatalf("outro professor lendo: %v", err)
	}
	if _, err := f.svc.Get(f.ctx, aluno, q.ID); code(err) != lessonplan.CodeNotFound {
		t.Fatalf("aluno lendo quiz (tem gabarito): %v", err)
	}
	if _, err := f.svc.List(f.ctx, aluno, ports.QuizFilter{}); code(err) != lessonplan.CodeForbidden {
		t.Fatalf("aluno listando: %v", err)
	}
	if _, err := f.svc.Get(f.ctx, outra, q.ID); code(err) != lessonplan.CodeNotFound {
		t.Fatalf("outra escola lendo: %v", err)
	}
	if _, err := f.svc.Create(f.ctx, aluno, quiz.Input{}); code(err) != lessonplan.CodeForbidden {
		t.Fatalf("aluno criando: %v", err)
	}
}

// QZ-10: lista do dono, busca, duplicar, lixeira e restauração.
func TestListDuplicateTrash(t *testing.T) {
	f := setup()
	a, _ := f.svc.Create(f.ctx, ana, quiz.Input{Title: "Sistema Solar"})
	f.clock.Advance(time.Minute)
	_, _ = f.svc.Create(f.ctx, ana, quiz.Input{Title: "Frações"})
	_, _ = f.svc.Create(f.ctx, bia, quiz.Input{Title: "Da Bia"})

	mine, _ := f.svc.List(f.ctx, ana, ports.QuizFilter{})
	if len(mine) != 2 || mine[0].Title != "Frações" {
		t.Fatalf("lista da Ana: %d, primeiro %q", len(mine), mine[0].Title)
	}
	found, _ := f.svc.List(f.ctx, ana, ports.QuizFilter{Text: "solar"})
	if len(found) != 1 {
		t.Fatalf("busca: %d", len(found))
	}
	all, _ := f.svc.List(f.ctx, coord, ports.QuizFilter{})
	if len(all) != 3 {
		t.Fatalf("coordenação vê a escola: %d", len(all))
	}

	cp, err := f.svc.Duplicate(f.ctx, ana, a.ID)
	if err != nil || cp.Title != "Cópia de Sistema Solar" || cp.ID == a.ID {
		t.Fatalf("Duplicate = %+v, %v", cp, err)
	}

	if _, err := f.svc.Trash(f.ctx, ana, a.ID); err != nil {
		t.Fatal(err)
	}
	active, _ := f.svc.List(f.ctx, ana, ports.QuizFilter{})
	trash, _ := f.svc.List(f.ctx, ana, ports.QuizFilter{Trashed: true})
	if len(active) != 2 || len(trash) != 1 {
		t.Fatalf("ativos %d, lixeira %d", len(active), len(trash))
	}
	title := "x"
	if _, err := f.svc.Update(f.ctx, ana, a.ID, 2, quiz.Patch{Title: &title}); code(err) != lessonplan.CodeConflict {
		t.Fatalf("editar na lixeira: %v", err)
	}
	if _, err := f.svc.Restore(f.ctx, ana, a.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Trash(f.ctx, bia, a.ID); code(err) != lessonplan.CodeNotFound {
		t.Fatalf("Bia apagando quiz da Ana: %v", err)
	}
}

// QZ-05: importação do banco acrescenta o que cabe e explica o que ficou de fora.
func TestImportQuestions(t *testing.T) {
	f := setup()
	now := f.clock.Now()
	mk := func(id, owner string, in question.Input) {
		q, err := question.New(id, "sch_a", owner, in, now)
		if err != nil {
			t.Fatal(err)
		}
		_ = f.repo.InsertQuestion(f.ctx, q)
	}
	mk("qst_mc", "usr_ana", question.Input{Prompt: "2+2?", Type: question.TypeMCQ, Choices: []string{"3", "4"}, Answer: "4", Difficulty: question.DifficultyEasy, SkillCodes: []string{"EF01MA06"}})
	mk("qst_open", "usr_ana", question.Input{Prompt: "Explique", Type: question.TypeOpen, Difficulty: question.DifficultyEasy})
	mk("qst_bia", "usr_bia", question.Input{Prompt: "Da Bia", Type: question.TypeTrueFalse, Answer: "true", Difficulty: question.DifficultyEasy})

	q, _ := f.svc.Create(f.ctx, ana, quiz.Input{})
	res, err := f.svc.ImportQuestions(f.ctx, ana, q.ID, 1, []string{"qst_mc", "qst_open"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Quiz.Questions) != 2 || res.Quiz.Questions[1].Correct != 1 || res.Quiz.Questions[1].SkillCodes[0] != "EF01MA06" {
		t.Fatalf("importado: %+v", res.Quiz.Questions)
	}
	if len(res.Skipped) != 1 || res.Skipped[0].Reason != quiz.SkipOpen {
		t.Fatalf("pulados: %+v", res.Skipped)
	}
	if _, err := f.svc.ImportQuestions(f.ctx, ana, q.ID, 2, []string{"qst_bia"}); code(err) != lessonplan.CodeNotFound {
		t.Fatalf("questão de outro professor: %v", err)
	}
}

// QZ-04: imagem só do dono; ID de imagem alheia não entra no quiz.
func TestImages(t *testing.T) {
	f := setup()
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 16)...)
	img, err := f.svc.UploadImage(f.ctx, ana, png)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := f.svc.Image(f.ctx, ana, img.ID); err != nil || got.ContentType != "image/png" {
		t.Fatalf("Image = %+v, %v", got, err)
	}
	if _, err := f.svc.Image(f.ctx, bia, img.ID); code(err) != lessonplan.CodeNotFound {
		t.Fatalf("Bia lendo imagem da Ana: %v", err)
	}
	q, _ := f.svc.Create(f.ctx, bia, quiz.Input{})
	list := append([]quiz.Question(nil), q.Questions...)
	list[0].ImageID = img.ID
	if _, err := f.svc.Update(f.ctx, bia, q.ID, 1, quiz.Patch{Questions: &list}); code(err) != lessonplan.CodeValidation {
		t.Fatalf("Bia usando imagem da Ana: %v", err)
	}
}
