package interventions_test

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/analytics"
	appaudit "github.com/tonnarruda/didax/backend/internal/app/audit"
	"github.com/tonnarruda/didax/backend/internal/app/interventions"
	"github.com/tonnarruda/didax/backend/internal/app/terms"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

const tenant = "sch_a"

func actor(id string, role lessonplan.Role) lessonplan.Actor {
	return lessonplan.Actor{UserID: id, Name: "Pessoa " + id, Role: role, TenantID: tenant}
}

var (
	ana      = actor("usr_ana", lessonplan.RoleProfessor)  // Ciências na 7º A
	beto     = actor("usr_beto", lessonplan.RoleProfessor) // Matemática na 7º A
	caio     = actor("usr_caio", lessonplan.RoleProfessor) // só a 8º A
	coord    = actor("usr_coord", lessonplan.RoleCoordinator)
	director = actor("usr_dir", lessonplan.RoleDirector)
	admin    = actor("usr_adm", lessonplan.RoleAdmin)
)

// Texto sensível de propósito: nunca pode aparecer no histórico.
const secret = "Mãe relatou que o aluno não dorme bem"

type fixture struct {
	svc   *interventions.Service
	mem   *memrepo.Repo
	hist  *appaudit.Service
	clock *sys.FixedClock
}

// 7º A (Ana, Ciências; Beto, Matemática): s1..s4. Três provas de Ciências com
// 2 questões de EF07CI02: s1 0% (dificuldade), s2 50% (hipótese), s3 100%.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	ctx := context.Background()
	mem := memrepo.New()
	now := time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC)
	clock := &sys.FixedClock{T: now}
	if err := mem.UpsertTerm(ctx, term.Default(tenant, 2026)); err != nil {
		t.Fatal(err)
	}
	mk := func(id, name, teacher string, students ...string) *classroom.Class {
		c, err := classroom.New(id, tenant, teacher, name, "7º ano", "Ciências", now)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range students {
			c.Students = append(c.Students, classroom.Student{ID: s, Name: "Aluno " + s})
		}
		return c
	}
	a7 := mk("cls_7a", "7º A", "usr_ana", "s1", "s2", "s3", "s4")
	if err := a7.Assign("usr_beto", "Matemática", now); err != nil {
		t.Fatal(err)
	}
	for _, c := range []*classroom.Class{a7, mk("cls_8a", "8º A", "usr_caio", "s9")} {
		if err := mem.InsertClass(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	scores := map[string][]float64{"s1": {0, 0}, "s2": {1, 0}, "s3": {1, 1}}
	for n := 1; n <= 3; n++ {
		id := fmt.Sprintf("asm_c%d", n)
		a := &assessment.Assessment{ID: id, TenantID: tenant, OwnerID: "usr_ana", Title: "Prova " + id, Subject: "Ciências",
			Grade: "7º ano", ClassIDs: []string{"cls_7a"}, Status: assessment.StatusPublished, Kind: assessment.KindExam,
			PeriodID: "2026-2", CreatedAt: now, UpdatedAt: now,
			Items: []assessment.AssessmentItem{{Prompt: "q", Points: 1, SkillCodes: []string{"EF07CI02"}}, {Prompt: "q", Points: 1, SkillCodes: []string{"EF07CI02"}}}}
		if err := mem.InsertAssessment(ctx, a); err != nil {
			t.Fatal(err)
		}
		for st, pts := range scores {
			sub := &correction.Submission{ID: "sub_" + id + "_" + st, TenantID: tenant, OwnerID: "usr_ana", AssessmentID: id,
				ClassID: "cls_7a", StudentID: st, StudentName: "Aluno " + st, Status: correction.StatusPending, CreatedAt: now, UpdatedAt: now}
			var items []correction.ItemScore
			for i, p := range pts {
				items = append(items, correction.ItemScore{ItemIndex: i, Points: p, Max: 1, QuestionID: fmt.Sprintf("q_%s_%d", id, i), SkillCodes: []string{"EF07CI02"}})
			}
			if err := sub.GradeItems(items, "", true, now); err != nil {
				t.Fatal(err)
			}
			if err := mem.InsertSubmission(ctx, sub); err != nil {
				t.Fatal(err)
			}
		}
	}
	ts := terms.New(mem, mem, clock)
	diag := analytics.New(mem, mem, mem, ts).WithClock(clock.Now).WithSkillFacts(mem)
	hist := appaudit.New(mem, clock, &sys.SeqIDGen{}, nil)
	names := func(context.Context, ...*classroom.Class) map[string]string {
		return map[string]string{"usr_ana": "Prof. Ana", "usr_beto": "Prof. Beto"}
	}
	svc := interventions.New(mem, mem, mem, diag, clock, &sys.SeqIDGen{}).WithSubmissions(mem).WithTeacherNames(names).WithAudit(hist).WithFacts(mem).WithSnoozes(mem)
	return &fixture{svc: svc, mem: mem, hist: hist, clock: clock}
}

func create(t *testing.T, f *fixture, who lessonplan.Actor, mod func(*interventions.CreateInput)) *intervention.Intervention {
	t.Helper()
	in := interventions.CreateInput{BaselineInput: interventions.BaselineInput{ClassID: "cls_7a", SkillCodes: []string{"EF07CI02"}}, Notes: secret}
	if mod != nil {
		mod(&in)
	}
	it, err := f.svc.Create(context.Background(), who, in)
	if err != nil {
		t.Fatal(err)
	}
	return it
}

func TestCreateFromDiagnosis(t *testing.T) {
	f := newFixture(t)
	it := create(t, f, ana, nil)
	if it.Status != intervention.StatusActive || strings.Join(it.StudentIDs, ",") != "s1,s2" || it.ResponsibleID != "usr_ana" ||
		it.Title != "Intervenção em EF07CI02" || it.Subject != "Ciências" || len(it.Baseline.Students) != 2 {
		t.Fatalf("intervenção = %+v", it)
	}
	// Aluno adequado (s3) e sem correção (s4) não entram; habilidade sem
	// ninguém sinalizado é recusada.
	for _, st := range []string{"s3", "s4", "s9"} {
		_, err := f.svc.Create(context.Background(), ana, interventions.CreateInput{
			BaselineInput: interventions.BaselineInput{ClassID: "cls_7a", SkillCodes: []string{"EF07CI02"}}, StudentIDs: []string{st}})
		if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Errorf("aluno %s: %v", st, err)
		}
	}
	if _, err := f.svc.Create(context.Background(), ana, interventions.CreateInput{
		BaselineInput: interventions.BaselineInput{ClassID: "cls_7a", SkillCodes: []string{"EF07CI09"}}}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("habilidade sem sinalizado: %v", err)
	}
}

func TestWhoSeesAndWhoConducts(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	it := create(t, f, ana, nil)
	scoped := coord
	scoped.Scope = &lessonplan.ViewScope{Classes: map[string]bool{"cls_8a": true}}
	cases := []struct {
		name    string
		who     lessonplan.Actor
		sees    int
		manages bool
	}{
		{"Ana (registrou)", ana, 1, true},
		{"Beto (professor da turma)", beto, 1, false},
		{"Caio (outra turma)", caio, 0, false},
		{"coordenação", coord, 1, true},
		{"coordenação da 8º A", scoped, 0, false},
		{"direção", director, 1, false},
	}
	for _, c := range cases {
		list, err := f.svc.List(ctx, c.who, interventions.Filter{})
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if len(list) != c.sees {
			t.Errorf("%s vê %d, quer %d", c.name, len(list), c.sees)
			continue
		}
		title := "x"
		_, err = f.svc.Update(ctx, c.who, it.ID, interventions.Patch{Title: &title})
		if c.manages && err != nil {
			t.Errorf("%s não conduziu: %v", c.name, err)
		}
		if !c.manages && err == nil {
			t.Errorf("%s conduziu sem poder", c.name)
		}
		if c.sees == 1 && list[0].CanManage != c.manages {
			t.Errorf("%s: can_manage = %v", c.name, list[0].CanManage)
		}
	}
	// Quem não vê a turma recebe "não encontrado", não "proibido".
	if _, err := f.svc.Get(ctx, caio, it.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("Caio abrindo: %v", err)
	}
	for _, who := range []lessonplan.Actor{admin, {UserID: "s1", Role: lessonplan.RoleStudent, TenantID: tenant}} {
		if _, err := f.svc.List(ctx, who, interventions.Filter{}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
			t.Errorf("%s: %v", who.Role, err)
		}
	}
	// Direção e professor de outra disciplina não registram... o Beto só
	// enxerga Matemática no diagnóstico: CI02 não tem ninguém para ele.
	if _, err := f.svc.Create(ctx, director, interventions.CreateInput{BaselineInput: interventions.BaselineInput{ClassID: "cls_7a", Subject: "Ciências", SkillCodes: []string{"EF07CI02"}}}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("direção registrando: %v", err)
	}
	if _, err := f.svc.Create(ctx, beto, interventions.CreateInput{BaselineInput: interventions.BaselineInput{ClassID: "cls_7a", SkillCodes: []string{"EF07CI02"}}}); err == nil {
		t.Fatal("Beto registrou intervenção de Ciências")
	}
	// Outra escola.
	other := ana
	other.TenantID = "sch_b"
	if _, err := f.svc.Get(ctx, other, it.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outra escola: %v", err)
	}
}

func TestResponsible(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	// A coordenação registra e põe o professor da turma como responsável.
	it := create(t, f, coord, func(in *interventions.CreateInput) {
		in.Subject = "Ciências"
		in.ResponsibleID = "usr_ana"
	})
	if it.ResponsibleID != "usr_ana" || it.ResponsibleName != "Prof. Ana" || it.CreatedBy != "usr_coord" {
		t.Fatalf("responsável = %+v", it)
	}
	// A Ana conduz por ser a responsável.
	done := intervention.StatusDone
	if _, err := f.svc.Update(ctx, ana, it.ID, interventions.Patch{Status: &done}); err != nil {
		t.Fatalf("responsável concluindo: %v", err)
	}
	// Professor não põe outro; ninguém põe quem não é da turma.
	bad := []struct {
		who  lessonplan.Actor
		resp string
	}{{ana, "usr_beto"}, {coord, "usr_caio"}}
	for _, b := range bad {
		_, err := f.svc.Create(ctx, b.who, interventions.CreateInput{BaselineInput: interventions.BaselineInput{ClassID: "cls_7a", Subject: "Ciências", SkillCodes: []string{"EF07CI02"}}, ResponsibleID: b.resp})
		if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Errorf("%s pondo %s: %v", b.who.UserID, b.resp, err)
		}
	}
}

func TestActivitiesLinkAndUnlink(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	it := create(t, f, ana, nil)
	now := time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC)
	mkAsm := func(id, owner, class string, students ...string) {
		a := &assessment.Assessment{ID: id, TenantID: tenant, OwnerID: owner, Title: "Atividade " + id, Subject: "Ciências",
			ClassIDs: []string{class}, StudentIDs: students, Status: assessment.StatusDraft, Kind: assessment.KindActivity, CreatedAt: now, UpdatedAt: now,
			Items: []assessment.AssessmentItem{{Prompt: "q", Points: 1, SkillCodes: []string{"EF07CI02"}}}}
		if id == "asm_other_skill" {
			a.Items[0].SkillCodes = []string{"EF07CI07"}
		}
		if err := f.mem.InsertAssessment(ctx, a); err != nil {
			t.Fatal(err)
		}
	}
	mkAsm("asm_ok", "usr_ana", "cls_7a", "s1", "s2")
	mkAsm("asm_8a", "usr_ana", "cls_8a")
	mkAsm("asm_beto", "usr_beto", "cls_7a")
	mkAsm("asm_other_skill", "usr_ana", "cls_7a")
	d, err := f.svc.LinkActivity(ctx, ana, it.ID, "asm_ok")
	if err != nil {
		t.Fatal(err)
	}
	// asm_c1 já tem envio (3 alunos); asm_ok, nenhum.
	if len(d.Activities) != 1 || d.Activities[0].Recipients != 2 || d.Activities[0].Submitted != 0 {
		t.Fatalf("atividades = %+v", d.Activities)
	}
	if a, _ := f.mem.FindAssessmentByID(ctx, tenant, "asm_ok"); a.InterventionID != it.ID {
		t.Fatalf("avaliação sem a intervenção: %q", a.InterventionID)
	}
	// A lista traz o status da atividade: a tela pede "publicar" para
	// rascunho em vez de "aguardando a correção" (QA IA-PROFESSOR A-37).
	asmOK, _ := f.mem.FindAssessmentByID(ctx, tenant, "asm_ok")
	if list, err := f.svc.List(ctx, ana, interventions.Filter{}); err != nil || len(list) == 0 || len(list[0].Activities) != 1 || list[0].Activities[0].Status != asmOK.Status || asmOK.Status == "" {
		t.Fatalf("lista sem o status da atividade: %+v %v", list, err)
	}
	if d, _ := f.svc.LinkActivity(ctx, ana, it.ID, "asm_c1"); d == nil || d.Activities[1].Submitted != 3 || d.Activities[1].Recipients != 4 {
		t.Fatalf("andamento da prova = %+v", d)
	}
	// Outra turma; de outro professor; já em outra intervenção.
	if _, err := f.svc.LinkActivity(ctx, ana, it.ID, "asm_8a"); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("outra turma: %v", err)
	}
	if _, err := f.svc.LinkActivity(ctx, ana, it.ID, "asm_other_skill"); lessonplan.CodeOf(err) != lessonplan.CodeValidation || !strings.Contains(err.Error(), "habilidades") {
		t.Fatalf("avaliação de outra habilidade: %v", err)
	}
	if _, err := f.svc.LinkActivity(ctx, ana, it.ID, "asm_beto"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("avaliação do Beto: %v", err)
	}
	second := create(t, f, ana, nil)
	if _, err := f.svc.LinkActivity(ctx, ana, second.ID, "asm_ok"); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("já em outra intervenção: %v", err)
	}
	// Desligar devolve a avaliação; ela continua existindo.
	if _, err := f.svc.UnlinkActivity(ctx, ana, it.ID, "asm_ok"); err != nil {
		t.Fatal(err)
	}
	if a, err := f.mem.FindAssessmentByID(ctx, tenant, "asm_ok"); err != nil || a.InterventionID != "" {
		t.Fatalf("depois de desligar = %+v, %v", a, err)
	}
	if _, err := f.svc.UnlinkActivity(ctx, ana, it.ID, "asm_ok"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("desligar de novo: %v", err)
	}
	// Concluída: a lista de atividades não muda.
	done := intervention.StatusDone
	if _, err := f.svc.Update(ctx, ana, it.ID, interventions.Patch{Status: &done}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.UnlinkActivity(ctx, ana, it.ID, "asm_c1"); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("desligar de intervenção concluída: %v", err)
	}
}

// O histórico registra cada passo; as anotações nunca.
func TestHistoryWithoutNotes(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	it := create(t, f, ana, nil)
	notes := secret + " — segue com reforço"
	done, active, canceled := intervention.StatusDone, intervention.StatusActive, intervention.StatusCanceled
	steps := []interventions.Patch{{Notes: &notes}, {Status: &done}, {Status: &active}, {Status: &canceled}}
	for _, p := range steps {
		if _, err := f.svc.Update(ctx, ana, it.ID, p); err != nil {
			t.Fatal(err)
		}
	}
	// Cancelada não vai direto para concluída.
	if _, err := f.svc.Update(ctx, ana, it.ID, interventions.Patch{Status: &done}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("cancelada → concluída: %v", err)
	}
	got, err := f.hist.List(ctx, admin, appaudit.Filter{})
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, e := range got {
		if e.Target != "intervention:"+it.ID {
			t.Errorf("alvo = %s", e.Target)
		}
		for _, c := range e.Changes {
			if strings.Contains(c.Before+c.After, "dorme") {
				t.Errorf("as anotações vazaram: %+v", c)
			}
			lines = append(lines, e.Action+":"+c.Before+"→"+c.After)
		}
		if len(e.Changes) == 0 {
			lines = append(lines, e.Action)
		}
	}
	want := []string{audit.InterventionCreate, audit.InterventionEdit + ":texto anterior→texto novo",
		audit.InterventionStatus + ":Em andamento→Concluída", audit.InterventionStatus + ":Concluída→Em andamento",
		audit.InterventionStatus + ":Em andamento→Cancelada"}
	have := map[string]bool{}
	for _, l := range lines {
		have[l] = true
	}
	for _, w := range want {
		if !have[w] {
			t.Errorf("falta no histórico: %s (tem %v)", w, lines)
		}
	}
	if len(lines) != len(want) {
		t.Errorf("histórico = %v", lines)
	}
}

// A atividade gerada pela recuperação entra no histórico pelo título, não
// pelo ID (achado no teste no navegador da F2-08).
func TestAttachGeneratedRecordsTitle(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	it := create(t, f, ana, nil)
	if err := f.svc.AttachGenerated(ctx, ana, it, "asm_gen", "Recuperação · EF07CI02"); err != nil {
		t.Fatal(err)
	}
	got, err := f.hist.List(ctx, admin, appaudit.Filter{})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range got {
		if e.Action == audit.InterventionActivity {
			if len(e.Changes) != 1 || e.Changes[0].After != "Recuperação · EF07CI02" {
				t.Fatalf("histórico da atividade = %+v", e.Changes)
			}
			return
		}
	}
	t.Fatal("a atividade gerada não entrou no histórico")
}

// Decisão de 2026-12-04: anonimizado depois de entrar na intervenção some da
// tela (alunos e foto exibida); a foto gravada não muda.
func TestDetailHidesAnonymized(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	it := create(t, f, ana, nil) // s1 e s2
	// Anonimizar troca o nome no cadastro do aluno (SPEC-025).
	if st, err := f.mem.FindStudent(ctx, tenant, "s1"); err != nil {
		t.Fatal(err)
	} else {
		st.Name = "Aluno removido 7F3A"
		if err := f.mem.UpdateStudent(ctx, st); err != nil {
			t.Fatal(err)
		}
	}
	d, err := f.svc.Get(ctx, ana, it.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Students) != 1 || d.Students[0].ID != "s2" || len(d.Baseline.Students) != 1 || d.Baseline.Students[0].StudentID != "s2" {
		t.Fatalf("tela = alunos %+v, foto %+v", d.Students, d.Baseline.Students)
	}
	if len(d.Intervention.Baseline.Students) != 2 || len(d.Intervention.StudentIDs) != 2 {
		t.Fatal("a foto gravada mudou")
	}
}

// gradedActivity grava uma atividade de EF07CI02 da Ana na 7º A, ligada à
// intervenção, com as notas por aluno corrigidas no momento "at".
func gradedActivity(t *testing.T, f *fixture, itvID, id string, at time.Time, scores map[string][]float64) {
	t.Helper()
	ctx := context.Background()
	n := 0
	for _, pts := range scores {
		n = len(pts)
	}
	a := &assessment.Assessment{ID: id, TenantID: tenant, OwnerID: "usr_ana", Title: "Atividade " + id, Subject: "Ciências",
		ClassIDs: []string{"cls_7a"}, StudentIDs: []string{"s1", "s2"}, Status: assessment.StatusPublished, Kind: assessment.KindActivity,
		CreatedAt: at, UpdatedAt: at}
	for range n {
		a.Items = append(a.Items, assessment.AssessmentItem{Prompt: "q", Points: 1, SkillCodes: []string{"EF07CI02"}})
	}
	if err := f.mem.InsertAssessment(ctx, a); err != nil {
		t.Fatal(err)
	}
	for st, pts := range scores {
		sub := &correction.Submission{ID: "sub_" + id + "_" + st, TenantID: tenant, OwnerID: "usr_ana", AssessmentID: id, ClassID: "cls_7a",
			StudentID: st, StudentName: "Aluno " + st, Status: correction.StatusPending, CreatedAt: at, UpdatedAt: at}
		var items []correction.ItemScore
		for i, p := range pts {
			items = append(items, correction.ItemScore{ItemIndex: i, Points: p, Max: 1, QuestionID: fmt.Sprintf("q_%s_%d", id, i), SkillCodes: []string{"EF07CI02"}})
		}
		if err := sub.GradeItems(items, "", true, at); err != nil {
			t.Fatal(err)
		}
		if err := f.mem.InsertSubmission(ctx, sub); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.svc.LinkActivity(ctx, ana, itvID, id); err != nil {
		t.Fatal(err)
	}
}

func outcomes(d *interventions.Detail) string {
	var out []string
	for _, ch := range d.Comparison.Changes {
		out = append(out, fmt.Sprintf("%s:%s", ch.StudentID, ch.Outcome))
	}
	sort.Strings(out)
	return strings.Join(out, " ")
}

// F2-09: o depois só conta notas das atividades da intervenção corrigidas
// depois da abertura; uma atividade só (melhora isolada) não fecha a
// dificuldade; concluir congela o resultado.
func TestBeforeAndAfter(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	t0 := f.clock.T
	f.clock.T = t0.Add(time.Hour)
	it := create(t, f, ana, nil) // s1 0% dificuldade, s2 50% hipótese
	// A prova de origem (corrigida antes) ligada não conta como depois.
	if _, err := f.svc.LinkActivity(ctx, ana, it.ID, "asm_c1"); err != nil {
		t.Fatal(err)
	}
	d, err := f.svc.Get(ctx, ana, it.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := outcomes(d); got != "s1:no_evidence s2:no_evidence" {
		t.Fatalf("só com a prova de origem: %s", got)
	}
	if a := d.Activities[0]; a.EvidenceBefore != 2 || a.EvidenceAfter != 0 {
		t.Fatalf("evidência da prova de origem = %+v", a)
	}
	// Uma atividade depois: s1 acerta tudo, mas é uma avaliação só.
	gradedActivity(t, f, it.ID, "asm_r1", t0.Add(2*time.Hour), map[string][]float64{"s1": {1, 1}, "s2": {1, 0}})
	d, _ = f.svc.Get(ctx, ana, it.ID)
	if got := outcomes(d); got != "s1:isolated_gain s2:insufficient" {
		t.Fatalf("depois de uma atividade: %s", got)
	}
	// Segunda atividade: agora há evidência suficiente (4 questões, 2 avaliações).
	gradedActivity(t, f, it.ID, "asm_r2", t0.Add(3*time.Hour), map[string][]float64{"s1": {1, 1}, "s2": {1, 1}})
	d, _ = f.svc.Get(ctx, ana, it.ID)
	if got := outcomes(d); got != "s1:reached s2:reached" || d.Frozen {
		t.Fatalf("depois de duas atividades: %s (congelada %v)", got, d.Frozen)
	}
	sk := d.Comparison.Skills[0]
	if sk.Compared != 2 || *sk.BeforeAvg != 25 || *sk.AfterAvg != 87.5 {
		t.Fatalf("turma = %+v antes %v depois %v", sk, *sk.BeforeAvg, *sk.AfterAvg)
	}
	// Concluir congela.
	done := intervention.StatusDone
	if _, err := f.svc.Update(ctx, ana, it.ID, interventions.Patch{Status: &done}); err != nil {
		t.Fatal(err)
	}
	// Nota corrigida depois: a intervenção concluída não muda...
	sub, _ := f.mem.FindSubmissionByID(ctx, tenant, "sub_asm_r2_s1")
	f.clock.T = t0.Add(4 * time.Hour)
	if err := sub.GradeItems([]correction.ItemScore{{ItemIndex: 0, Points: 0, Max: 1, QuestionID: "q_asm_r2_0", SkillCodes: []string{"EF07CI02"}},
		{ItemIndex: 1, Points: 0, Max: 1, QuestionID: "q_asm_r2_1", SkillCodes: []string{"EF07CI02"}}}, "", true, f.clock.T); err != nil {
		t.Fatal(err)
	}
	if err := f.mem.UpdateSubmission(ctx, sub); err != nil {
		t.Fatal(err)
	}
	d, _ = f.svc.Get(ctx, ana, it.ID)
	if got := outcomes(d); got != "s1:reached s2:reached" || !d.Frozen {
		t.Fatalf("concluída depois da nova nota: %s (congelada %v)", got, d.Frozen)
	}
	// ...e na lista também (resumo congelado, sem ler as notas).
	list, _ := f.svc.List(ctx, coord, interventions.Filter{})
	if len(list) != 1 || list[0].Comparison == nil || list[0].Comparison.Skills[0].Counts["reached"] != 2 {
		t.Fatalf("lista = %+v", list[0].Comparison)
	}
	// Reabrir descongela: a nota nova aparece (s1: 2/4 = 50%, hipótese).
	active := intervention.StatusActive
	if _, err := f.svc.Update(ctx, ana, it.ID, interventions.Patch{Status: &active}); err != nil {
		t.Fatal(err)
	}
	d, _ = f.svc.Get(ctx, ana, it.ID)
	if got := outcomes(d); got != "s1:improving s2:reached" || d.Frozen {
		t.Fatalf("reaberta: %s", got)
	}
}

// A lista dizia "aguardando a correção" com o resultado pronto: a em
// andamento também traz o antes e depois.
func TestListKnowsTheResultIsReady(t *testing.T) {
	f := newFixture(t)
	it := create(t, f, ana, nil)
	gradedActivity(t, f, it.ID, "asm_pos", it.CreatedAt.Add(time.Hour), map[string][]float64{"s1": {1, 1, 1}, "s2": {0, 0, 0}})
	list, err := f.svc.List(context.Background(), ana, interventions.Filter{})
	if err != nil || len(list) != 1 {
		t.Fatalf("lista = %d %v", len(list), err)
	}
	if list[0].Comparison == nil || list[0].Activities[0].EvidenceAfter != 2 {
		t.Fatalf("sem andamento na lista: %+v", list[0].Activities)
	}
}

type fakeCatalog map[string]string

func (c fakeCatalog) SkillDescription(code string) (string, string, bool) {
	d, ok := c[code]
	return code, d, ok
}

// A lista diz o que falta em cada intervenção: entregas, quantos alunos dela
// esperam correção e a atividade que saiu.
func TestListActivityProgress(t *testing.T) {
	f := newFixture(t)
	f.svc.WithCatalog(fakeCatalog{"EF07CI02": "Diferenciar temperatura, calor e sensação térmica."})
	ctx := context.Background()
	it := create(t, f, ana, nil)
	now := f.clock.Now()
	for _, id := range []string{"asm_p", "asm_gone"} {
		a := &assessment.Assessment{ID: id, TenantID: tenant, OwnerID: "usr_ana", Title: "Atividade " + id, Subject: "Ciências", ClassIDs: []string{"cls_7a"},
			Status: assessment.StatusPublished, Kind: assessment.KindActivity, CreatedAt: now, UpdatedAt: now,
			Items: []assessment.AssessmentItem{{Prompt: "q", Points: 1, SkillCodes: []string{"EF07CI02"}}}}
		if err := f.mem.InsertAssessment(ctx, a); err != nil {
			t.Fatal(err)
		}
		if _, err := f.svc.LinkActivity(ctx, ana, it.ID, id); err != nil {
			t.Fatal(err)
		}
	}
	// Um aluno da intervenção e um da turma, fora dela, entregaram.
	for _, st := range []string{it.StudentIDs[0], "fora"} {
		sub := &correction.Submission{ID: "sub_p_" + st, TenantID: tenant, OwnerID: "usr_ana", AssessmentID: "asm_p", ClassID: "cls_7a",
			StudentID: st, Status: correction.StatusPending, CreatedAt: now, UpdatedAt: now}
		if err := f.mem.InsertSubmission(ctx, sub); err != nil {
			t.Fatal(err)
		}
	}
	gone, err := f.mem.FindAssessmentByID(ctx, tenant, "asm_gone")
	if err != nil {
		t.Fatal(err)
	}
	gone.Status = assessment.StatusTrashed
	if err := f.mem.UpdateAssessment(ctx, gone); err != nil {
		t.Fatal(err)
	}
	list, err := f.svc.List(ctx, ana, interventions.Filter{})
	if err != nil || len(list) != 1 || len(list[0].Activities) != 2 {
		t.Fatalf("lista = %+v %v", list, err)
	}
	if a := list[0].Activities[0]; a.Title != "Atividade asm_p" || a.Recipients != 4 || a.Submitted != 2 || a.ToGrade != 1 || a.Missing {
		t.Fatalf("andamento = %+v", a)
	}
	if !list[0].Activities[1].Missing {
		t.Fatalf("atividade na lixeira = %+v", list[0].Activities[1])
	}
	if s := list[0].Skills; len(s) != 1 || s[0].Code != "EF07CI02" || !strings.HasPrefix(s[0].Description, "Diferenciar") {
		t.Fatalf("habilidades = %+v", s)
	}
}
