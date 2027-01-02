package notifications_test

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/analytics"
	"github.com/tonnarruda/didax/backend/internal/app/interventions"
	"github.com/tonnarruda/didax/backend/internal/app/notifications"
	"github.com/tonnarruda/didax/backend/internal/app/terms"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

const tenant = "sch_a"

func who(id string, role lessonplan.Role) lessonplan.Actor {
	return lessonplan.Actor{UserID: id, Name: "Pessoa " + id, Role: role, TenantID: tenant}
}

var (
	ana    = who("usr_ana", lessonplan.RoleProfessor)  // Ciências na 7º A
	beto   = who("usr_beto", lessonplan.RoleProfessor) // Matemática na 7º A, sem nota
	coord  = who("usr_coord", lessonplan.RoleCoordinator)
	coord2 = who("usr_coord2", lessonplan.RoleCoordinator)
	dir    = who("usr_dir", lessonplan.RoleDirector)
)

type world struct {
	mem   *memrepo.Repo
	clock *sys.FixedClock
	svc   *notifications.Service
	itv   *interventions.Service
}

// 7º A: Ana (Ciências) e Beto (Matemática); alunos s1..s4. Três provas de
// Ciências, cada uma com uma questão de EF07CI02 e uma de EF07CI03 (1 ponto
// cada). s1 e s2 erram tudo: dificuldade nas duas habilidades (recorrente);
// s3 acerta tudo; s4 acerta só EF07CI02. Média da turma bem abaixo de 6,0.
func newWorld(t *testing.T) *world {
	t.Helper()
	ctx := context.Background()
	mem := memrepo.New()
	now := time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC)
	clock := &sys.FixedClock{T: now}
	if err := mem.UpsertTerm(ctx, term.Default(tenant, 2026)); err != nil {
		t.Fatal(err)
	}
	c, _ := classroom.New("cls_7a", tenant, "usr_ana", "7º A", "7º ano", "Ciências", now)
	_ = c.Assign("usr_beto", "Matemática", now)
	for _, s := range []string{"s1", "s2", "s3", "s4"} {
		c.Students = append(c.Students, classroom.Student{ID: s, Name: "Aluno " + s})
	}
	if err := mem.InsertClass(ctx, c); err != nil {
		t.Fatal(err)
	}
	// 8º A tem coordenador atribuído: usr_coord8 vê só as turmas dele (D7), a 8º A.
	c8, _ := classroom.New("cls_8a", tenant, "usr_ana", "8º A", "8º ano", "Ciências", now)
	c8.Coordinators = []string{"usr_coord8"}
	if err := mem.InsertClass(ctx, c8); err != nil {
		t.Fatal(err)
	}
	for _, u := range []identity.User{
		{ID: "usr_coord", Role: lessonplan.RoleCoordinator, TenantID: tenant, Email: "c1@x.br", Status: identity.StatusActive},
		{ID: "usr_coord2", Role: lessonplan.RoleCoordinator, TenantID: tenant, Email: "c2@x.br", Status: identity.StatusActive},
		{ID: "usr_off", Role: lessonplan.RoleCoordinator, TenantID: tenant, Email: "off@x.br", Status: identity.StatusDisabled},
		{ID: "usr_coord8", Role: lessonplan.RoleCoordinator, TenantID: tenant, Email: "c8@x.br", Status: identity.StatusActive, Reach: identity.ReachClasses},
		{ID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: tenant, Email: "ana@x.br", Status: identity.StatusActive},
	} {
		u.CreatedAt = now
		if err := mem.InsertUser(ctx, &u); err != nil {
			t.Fatal(err)
		}
	}
	w := &world{mem: mem, clock: clock}
	for n := 1; n <= 3; n++ {
		w.exam(t, fmt.Sprintf("asm_c%d", n), map[string][2]float64{"s1": {0, 0}, "s2": {0, 0}, "s3": {1, 1}, "s4": {1, 0}})
	}
	ts := terms.New(mem, mem, clock)
	an := analytics.New(mem, mem, mem, ts).WithClock(clock.Now).WithSkillFacts(mem)
	w.svc = notifications.New(nil, mem, nil, clock).WithStore(mem).WithAlerts(an, mem, mem, nil)
	w.itv = interventions.New(mem, mem, mem, an, clock, &sys.SeqIDGen{}).WithSubmissions(mem).WithFacts(mem).WithNotifier(w.svc)
	return w
}

func (w *world) exam(t *testing.T, id string, scores map[string][2]float64) {
	t.Helper()
	ctx := context.Background()
	now := w.clock.Now()
	a := &assessment.Assessment{ID: id, TenantID: tenant, OwnerID: "usr_ana", Title: "Prova " + id, Subject: "Ciências",
		Grade: "7º ano", ClassIDs: []string{"cls_7a"}, Status: assessment.StatusPublished, Kind: assessment.KindExam,
		PeriodID: "2026-2", CreatedAt: now, UpdatedAt: now,
		Items: []assessment.AssessmentItem{{Prompt: "q", Points: 1, SkillCodes: []string{"EF07CI02"}}, {Prompt: "q", Points: 1, SkillCodes: []string{"EF07CI03"}}}}
	if err := w.mem.InsertAssessment(ctx, a); err != nil {
		t.Fatal(err)
	}
	for st, pts := range scores {
		sub := &correction.Submission{ID: "sub_" + id + "_" + st, TenantID: tenant, OwnerID: "usr_ana", AssessmentID: id,
			ClassID: "cls_7a", StudentID: st, StudentName: "Aluno " + st, Status: correction.StatusPending, CreatedAt: now, UpdatedAt: now}
		items := []correction.ItemScore{
			{ItemIndex: 0, Points: pts[0], Max: 1, QuestionID: "q_" + id + "_0", SkillCodes: []string{"EF07CI02"}},
			{ItemIndex: 1, Points: pts[1], Max: 1, QuestionID: "q_" + id + "_1", SkillCodes: []string{"EF07CI03"}},
		}
		if err := sub.GradeItems(items, "", true, now); err != nil {
			t.Fatal(err)
		}
		if err := w.mem.InsertSubmission(ctx, sub); err != nil {
			t.Fatal(err)
		}
	}
}

func (w *world) list(t *testing.T, a lessonplan.Actor) []notifications.Item {
	t.Helper()
	items, err := w.svc.List(context.Background(), a)
	if err != nil {
		t.Fatal(err)
	}
	return items
}

func find(items []notifications.Item, prefix string) *notifications.Item {
	for i := range items {
		if strings.HasPrefix(items[i].ID, prefix) {
			return &items[i]
		}
	}
	return nil
}

func count(items []notifications.Item, prefix string) int {
	n := 0
	for _, it := range items {
		if strings.HasPrefix(it.ID, prefix) {
			n++
		}
	}
	return n
}

// F4-01: turma abaixo do critério e dificuldade recorrente, para quem dá
// aula e para a coordenação, gravados sem repetir, com motivo e caminho.
func TestClassAlerts(t *testing.T) {
	w := newWorld(t)
	items := w.list(t, ana)
	below := find(items, "class-below:cls_7a:2026-2")
	if below == nil || !strings.Contains(below.Body, "7º A: média ") || !strings.Contains(below.Body, "abaixo da média mínima de 6,0") ||
		below.Reason != "Você dá aula nesta turma." || !strings.HasPrefix(below.Link, "/relatorios?relatorio=turma&turma=cls_7a") {
		t.Fatalf("turma abaixo: %+v", below)
	}
	rec := find(items, "recurrent:cls_7a:2026")
	if rec == nil || rec.Body != "2 alunos da 7º A com dificuldade em 2 ou mais habilidades em 2026." || rec.Link != "/radar/diagnostico?visao=atencao&turma=cls_7a" {
		t.Fatalf("recorrente: %+v", rec)
	}
	// Abrir de novo não repete.
	again := w.list(t, ana)
	if count(again, "class-below:") != 1 || count(again, "recurrent:") != 1 {
		t.Fatalf("repetiu: %+v", again)
	}
	// Coordenação recebe, com o motivo dela; Beto (Matemática sem nota) e a
	// direção, não.
	if c := find(w.list(t, coord), "class-below:cls_7a"); c == nil || c.Reason != "Você acompanha esta turma." {
		t.Fatalf("coordenação: %+v", c)
	}
	for _, a := range []lessonplan.Actor{beto, dir} {
		if got := w.list(t, a); find(got, "class-below:") != nil || find(got, "recurrent:") != nil {
			t.Fatalf("%s recebeu alerta: %+v", a.UserID, got)
		}
	}
}

// Os alertas calculados rodam no máximo uma vez por hora; aluno novo em
// dificuldade recorrente atualiza o aviso da turma e o devolve como não lido.
func TestRecurrentGrowsAndThrottle(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	if rec := find(w.list(t, ana), "recurrent:"); rec == nil || !strings.HasPrefix(rec.Body, "2 alunos") {
		t.Fatalf("antes: %+v", rec)
	}
	if err := w.svc.MarkRead(ctx, ana, "recurrent:cls_7a:2026"); err != nil {
		t.Fatal(err)
	}
	// s4 erra tudo em mais 4 provas: EF07CI02 cai para 3/7 = 43% (abaixo de
	// 50%, dificuldade) e EF07CI03 fica em 0/7. Com 3 provas seriam 3/6 =
	// 50%, hipótese, e ele não seria recorrente.
	for n := 4; n <= 7; n++ {
		w.exam(t, fmt.Sprintf("asm_c%d", n), map[string][2]float64{"s4": {0, 0}})
	}
	w.clock.T = w.clock.T.Add(30 * time.Minute)
	if rec := find(w.list(t, ana), "recurrent:"); !strings.HasPrefix(rec.Body, "2 alunos") || !rec.Read {
		t.Fatalf("dentro da hora não recalcula: %+v", rec)
	}
	w.clock.T = w.clock.T.Add(31 * time.Minute)
	rec := find(w.list(t, ana), "recurrent:")
	if !strings.HasPrefix(rec.Body, "3 alunos") || rec.Read {
		t.Fatalf("depois da hora: %+v", rec)
	}
	if n := count(w.list(t, ana), "recurrent:"); n != 1 {
		t.Fatalf("aviso da turma repetido: %d", n)
	}
}

// Os avisos de hoje passam a ter histórico: a correção pendente, depois de
// corrigida, continua no sino (lida ou não), em vez de sumir.
func TestSynthesizedKeepHistory(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	now := w.clock.Now()
	pending := &correction.Submission{ID: "sub_pend", TenantID: tenant, OwnerID: "usr_ana", AssessmentID: "asm_c1", ClassID: "cls_7a",
		StudentID: "s1", StudentName: "Aluno s1", Status: correction.StatusPending, CreatedAt: now, UpdatedAt: now}
	if err := w.mem.InsertSubmission(ctx, pending); err != nil {
		t.Fatal(err)
	}
	first := find(w.list(t, ana), "pending-corrections-")
	if first == nil || first.Reason == "" || first.Link != "/correcoes" {
		t.Fatalf("pendente: %+v", first)
	}
	_ = pending.GradeItems([]correction.ItemScore{{ItemIndex: 0, Points: 1, Max: 1}}, "", true, now)
	_ = w.mem.UpdateSubmission(ctx, pending)
	if find(w.list(t, ana), "pending-corrections-") == nil {
		t.Fatal("o aviso sumiu depois de corrigir: sem histórico")
	}
}

// Intervenção concluída: avisa a coordenação (sem coordenador atribuído à
// turma, a ativa sem recorte) e quem registrou, menos quem concluiu.
func TestInterventionDone(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	it, err := w.itv.Create(ctx, ana, interventions.CreateInput{BaselineInput: interventions.BaselineInput{ClassID: "cls_7a", SkillCodes: []string{"EF07CI02"}}, Title: "Reforço"})
	if err != nil {
		t.Fatal(err)
	}
	done := intervention.StatusDone
	if _, err := w.itv.Update(ctx, coord, it.ID, interventions.Patch{Status: &done}); err != nil {
		t.Fatal(err)
	}
	got := map[string]*notifications.Item{}
	for _, a := range []lessonplan.Actor{ana, coord, coord2, who("usr_off", lessonplan.RoleCoordinator), who("usr_coord8", lessonplan.RoleCoordinator)} {
		got[a.UserID] = find(w.list(t, a), "intervention-done:"+it.ID)
	}
	if got["usr_ana"] == nil || got["usr_ana"].Reason != "Você registrou esta intervenção." || got["usr_ana"].Link != "/radar/intervencoes/"+it.ID ||
		!strings.Contains(got["usr_ana"].Body, "Concluída por Pessoa usr_coord") {
		t.Fatalf("quem registrou: %+v", got["usr_ana"])
	}
	if got["usr_coord2"] == nil || got["usr_coord2"].Reason != "Você acompanha esta turma." {
		t.Fatalf("outra coordenadora: %+v", got["usr_coord2"])
	}
	if got["usr_coord"] != nil || got["usr_off"] != nil {
		t.Fatalf("quem concluiu ou coordenador desativado recebeu: %+v / %+v", got["usr_coord"], got["usr_off"])
	}
	// Coordenador com recorte (só a 8º A) não recebe aviso da 7º A, que não vê.
	if got["usr_coord8"] != nil {
		t.Fatalf("coordenador com recorte recebeu aviso de turma fora dele: %+v", got["usr_coord8"])
	}
	// Com coordenador atribuído à turma, só ele.
	c, _ := w.mem.FindClassByID(ctx, tenant, "cls_7a")
	c.Coordinators = []string{"usr_coord2"}
	_ = w.mem.UpdateClass(ctx, c)
	it2, _ := w.itv.Create(ctx, ana, interventions.CreateInput{BaselineInput: interventions.BaselineInput{ClassID: "cls_7a", SkillCodes: []string{"EF07CI02"}}, Title: "Outra"})
	if _, err := w.itv.Update(ctx, ana, it2.ID, interventions.Patch{Status: &done}); err != nil {
		t.Fatal(err)
	}
	if find(w.list(t, coord2), "intervention-done:"+it2.ID) == nil || find(w.list(t, coord), "intervention-done:"+it2.ID) != nil {
		t.Fatal("com coordenador atribuído, só ele recebe")
	}
	if find(w.list(t, ana), "intervention-done:"+it2.ID) != nil {
		t.Fatal("quem concluiu não recebe o próprio aviso")
	}
}

// Achado no teste no navegador da F4-01: a tela pediu o sino duas vezes ao
// mesmo tempo; o segundo pedido via o cálculo "em andamento", pulava e
// listava antes de os alertas existirem (sino vazio). Pedidos simultâneos
// da mesma pessoa veem os alertas.
func TestConcurrentFirstOpenSeesAlerts(t *testing.T) {
	for round := 0; round < 20; round++ {
		w := newWorld(t)
		var wg sync.WaitGroup
		results := make([][]notifications.Item, 4)
		for i := range results {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				items, err := w.svc.List(context.Background(), ana)
				if err != nil {
					t.Error(err)
				}
				results[i] = items
			}(i)
		}
		wg.Wait()
		for i, items := range results {
			if find(items, "class-below:") == nil || find(items, "recurrent:") == nil {
				t.Fatalf("rodada %d, pedido %d sem os alertas: %+v", round, i, items)
			}
		}
	}
}
