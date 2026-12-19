package observations

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	appaudit "github.com/tonnarruda/didax/backend/internal/app/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

const tenant = "sch_a"

func actor(id string, role lessonplan.Role) lessonplan.Actor {
	return lessonplan.Actor{UserID: id, Name: "Pessoa " + id, Role: role, TenantID: tenant}
}

var (
	ana   = actor("usr_ana", lessonplan.RoleProfessor)  // Ciências na 7º A
	beto  = actor("usr_beto", lessonplan.RoleProfessor) // Matemática na 7º A
	caio  = actor("usr_caio", lessonplan.RoleProfessor) // só a 8º A
	coord = actor("usr_coord", lessonplan.RoleCoordinator)
	admin = actor("usr_dir", lessonplan.RoleAdmin)
)

// Texto sensível de propósito: nunca pode aparecer no histórico.
const secret = "Relata dificuldade em casa; pais separados"

type fixture struct {
	svc  *Service
	hist *appaudit.Service
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	ctx := context.Background()
	mem := memrepo.New()
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	mk := func(id, name, teacher, subject string, students ...string) {
		c, err := classroom.New(id, tenant, teacher, name, "7º ano", subject, now)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range students {
			c.Students = append(c.Students, classroom.Student{ID: s, Name: "Aluno " + s})
		}
		if id == "cls_7a" {
			if err := c.Assign("usr_beto", "Matemática", now); err != nil {
				t.Fatal(err)
			}
		}
		if err := mem.InsertClass(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	mk("cls_7a", "7º A", "usr_ana", "Ciências", "s1", "s2")
	mk("cls_8a", "8º A", "usr_caio", "Ciências", "s9")
	clock := &sys.FixedClock{T: now}
	hist := appaudit.New(mem, clock, &sys.SeqIDGen{}, nil)
	svc := New(mem, mem, clock, &sys.SeqIDGen{}).WithAudit(hist)
	return &fixture{svc: svc, hist: hist}
}

func TestTeachersOfTheClassShareObservations(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	o, err := f.svc.Create(ctx, ana, "cls_7a", "s1", Input{Text: secret, SkillCode: "ef07ci02"})
	if err != nil {
		t.Fatal(err)
	}
	if o.AuthorID != "usr_ana" || o.SkillCode != "EF07CI02" {
		t.Fatalf("observação = %+v", o)
	}
	// O Beto também dá aula na 7º A: lê a observação da Ana.
	list, err := f.svc.List(ctx, beto, "cls_7a", "s1")
	if err != nil || len(list) != 1 || list[0].Text != secret {
		t.Fatalf("Beto lê = %+v, %v", list, err)
	}
	// Mas não altera nem apaga o que não escreveu.
	if _, err := f.svc.Update(ctx, beto, o.ID, Input{Text: "outro"}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("Beto edita: %v", err)
	}
	if err := f.svc.Delete(ctx, beto, o.ID); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("Beto apaga: %v", err)
	}
	// Outro aluno da mesma turma não tem observação.
	if list, err := f.svc.List(ctx, ana, "cls_7a", "s2"); err != nil || len(list) != 0 {
		t.Fatalf("s2 = %+v, %v", list, err)
	}
	// A autora edita e apaga.
	if _, err := f.svc.Update(ctx, ana, o.ID, Input{Text: "Melhorou na leitura"}); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Delete(ctx, ana, o.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ := f.svc.List(ctx, ana, "cls_7a", "s1"); len(list) != 0 {
		t.Fatalf("depois de apagar = %+v", list)
	}
}

func TestOnlyClassTeachersAndCoordination(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if _, err := f.svc.Create(ctx, ana, "cls_7a", "s1", Input{Text: "ok"}); err != nil {
		t.Fatal(err)
	}
	// Professor de outra turma não vê nem sabe que o aluno existe.
	if _, err := f.svc.List(ctx, caio, "cls_7a", "s1"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("Caio (8º A) na 7º A: %v", err)
	}
	// Coordenação sem atribuição vê a escola; com só a 8º A, não vê a 7º A.
	if list, err := f.svc.List(ctx, coord, "cls_7a", "s1"); err != nil || len(list) != 1 {
		t.Fatalf("coordenação = %+v, %v", list, err)
	}
	scoped := coord
	scoped.Scope = &lessonplan.ViewScope{Classes: map[string]bool{"cls_8a": true}}
	if _, err := f.svc.List(ctx, scoped, "cls_7a", "s1"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("coordenação da 8º A na 7º A: %v", err)
	}
	// Direção, administração e aluno ficam de fora (F2-05).
	for _, a := range []lessonplan.Actor{admin, actor("usr_diretora", lessonplan.RoleDirector), actor("s1", lessonplan.RoleStudent)} {
		if _, err := f.svc.List(ctx, a, "cls_7a", "s1"); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
			t.Errorf("%s: quer forbidden, veio %v", a.Role, err)
		}
		if _, err := f.svc.Create(ctx, a, "cls_7a", "s1", Input{Text: "x"}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
			t.Errorf("%s cria: %v", a.Role, err)
		}
	}
	// Aluno que não é da turma.
	if _, err := f.svc.List(ctx, ana, "cls_7a", "s9"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("aluno de outra turma: %v", err)
	}
	// Outra escola.
	other := ana
	other.TenantID = "sch_b"
	if _, err := f.svc.List(ctx, other, "cls_7a", "s1"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outra escola: %v", err)
	}
}

// Todo acesso entra no histórico, leitura inclusa, e o texto nunca.
func TestEveryAccessAuditedWithoutText(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	o, err := f.svc.Create(ctx, ana, "cls_7a", "s1", Input{Text: secret})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.List(ctx, beto, "cls_7a", "s1"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Update(ctx, ana, o.ID, Input{Text: secret + " (revisado)"}); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Delete(ctx, ana, o.ID); err != nil {
		t.Fatal(err)
	}
	// Tentativa negada não lê nada e não vira linha.
	_, _ = f.svc.List(ctx, caio, "cls_7a", "s1")

	got, err := f.hist.List(ctx, admin, appaudit.Filter{})
	if err != nil {
		t.Fatal(err)
	}
	var actions []string
	for _, e := range got {
		actions = append(actions, e.Action+"/"+e.ActorID)
		if e.Target != "student:s1" || e.TargetLabel != "Aluno s1" || len(e.ClassIDs) != 1 || e.ClassIDs[0] != "cls_7a" {
			t.Errorf("entrada = %+v", e)
		}
		for _, c := range e.Changes {
			if strings.Contains(c.Before+c.After, "pais") || strings.Contains(c.Before+c.After, "dificuldade") {
				t.Errorf("o texto vazou para o histórico: %+v", c)
			}
		}
	}
	want := map[string]bool{audit.ObservationCreate + "/usr_ana": true, audit.ObservationRead + "/usr_beto": true,
		audit.ObservationEdit + "/usr_ana": true, audit.ObservationDelete + "/usr_ana": true}
	if len(actions) != 4 {
		t.Fatalf("histórico = %v", actions)
	}
	for _, a := range actions {
		if !want[a] {
			t.Fatalf("ação inesperada %s em %v", a, actions)
		}
	}
}
