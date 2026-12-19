package reports

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/analytics"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestCoverageCollectsPublishedSkillsInBimester(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	plansSvc := plans.New(repo, &ai.Fake{}, analytics.NewRecorder(), clock, ids, plans.Options{})
	svc := New(repo, repo, repo)
	ctx := context.Background()
	ana := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Role: lessonplan.RoleProfessor}
	coord := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_coord", Role: lessonplan.RoleCoordinator}

	p, err := plansSvc.Create(ctx, ana, plans.CreateInput{
		Info: lessonplan.Info{
			Title: "Frações", Subject: "Matemática", Grade: "9º ano",
			ClassIDs: []string{"cls_9a"}, DurationMinutes: 50,
		},
		Content: lessonplan.Content{
			Objectives: []string{"Obj"}, Syllabus: "S", Methodology: "M",
			Skills: []lessonplan.BNCCRef{{Code: "EF09MA05", Description: "Frações"}},
			Stages: []lessonplan.Stage{{Name: "A", DurationMinutes: 50, Description: "D"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := plansSvc.SubmitForReview(ctx, ana, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := plansSvc.Approve(ctx, coord, p.ID); err != nil {
		t.Fatal(err)
	}

	got, err := svc.Coverage(ctx, coord, "cls_9a", 2026, 2)
	if err != nil {
		t.Fatalf("Coverage: %v", err)
	}
	if got.PlanCount != 1 || got.CoveredCount != 1 || got.Covered[0].Code != "EF09MA05" {
		t.Fatalf("coverage = %+v", got)
	}
	other, err := svc.Coverage(ctx, coord, "cls_8b", 2026, 2)
	if err != nil {
		t.Fatal(err)
	}
	if other.PlanCount != 0 || other.CoveredCount != 0 {
		t.Fatalf("outra turma = %+v", other)
	}
}

func TestCoverageRejectsInvalidBimester(t *testing.T) {
	svc := New(memrepo.New(), memrepo.New(), memrepo.New())
	_, err := svc.Coverage(context.Background(), lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleCoordinator}, "", 2026, 5)
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("bimester inválido = %v", err)
	}
}

func TestBimesterRange(t *testing.T) {
	from, to, err := BimesterRange(2026, 1)
	if err != nil || !from.Equal(time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)) || !to.Equal(time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("1º = %v %v %v", from, to, err)
	}
	if _, _, err := BimesterRange(2026, 0); err == nil {
		t.Fatal("bimester 0 deveria falhar")
	}
}

// FR-42: planejado no plano anual x coberto em aula. O plano anual não conta
// como aula dada; cada período cai em um bimestre só (pelo meio das datas ou,
// sem datas, pela posição).
func TestCoveragePlannedVsCovered(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)}
	plansSvc := plans.New(repo, &ai.Fake{}, analytics.NewRecorder(), clock, &sys.SeqIDGen{}, plans.Options{})
	svc := New(repo, repo, repo)
	ctx := context.Background()
	ana := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Role: lessonplan.RoleProfessor}
	coord := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_coord", Role: lessonplan.RoleCoordinator}
	info := lessonplan.Info{Title: "Anual", Subject: "Matemática", Grade: "9º ano", ClassIDs: []string{"cls_9a"}}

	annual, err := plansSvc.Create(ctx, ana, plans.CreateInput{Info: info, Content: lessonplan.Content{Annual: &lessonplan.Annual{
		PeriodKind: lessonplan.PeriodBimester, LessonsPerWeek: 4,
		Periods: []lessonplan.AnnualPeriod{
			// Datas da escola: 02/02 a 17/04 — passa da borda do 1º bimestre do relatório, mas o meio é março.
			{Name: "1º bimestre", Start: "2026-02-02", End: "2026-04-17", Units: []lessonplan.AnnualUnit{{Title: "U1",
				Skills: []lessonplan.BNCCRef{{Code: "EF09MA01"}, {Code: "EF09MA02"}}}}},
			{Name: "2º bimestre", Units: []lessonplan.AnnualUnit{{Title: "U2",
				Skills: []lessonplan.BNCCRef{{Code: "EF09MA05", Description: "Frações"}, {Code: "EF09MA06"}}}}},
		},
	}}})
	if err != nil || annual.Kind != lessonplan.KindAnnual {
		t.Fatalf("plano anual: %v %v", annual, err)
	}
	lesson, err := plansSvc.Create(ctx, ana, plans.CreateInput{Info: lessonplan.Info{Title: "Aula", ClassIDs: []string{"cls_9a"}},
		Content: lessonplan.Content{Skills: []lessonplan.BNCCRef{{Code: "EF09MA05"}}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{annual.ID, lesson.ID} {
		if _, err := plansSvc.SubmitForReview(ctx, ana, id); err != nil {
			t.Fatal(err)
		}
		if _, err := plansSvc.Approve(ctx, coord, id); err != nil {
			t.Fatal(err)
		}
	}

	b2, err := svc.Coverage(ctx, coord, "cls_9a", 2026, 2)
	if err != nil {
		t.Fatal(err)
	}
	if b2.PlanCount != 1 || b2.CoveredCount != 1 {
		t.Fatalf("o anual contou como aula: %+v", b2)
	}
	if b2.PlannedCount != 2 || b2.PlannedCoveredCount != 1 || len(b2.AnnualPlanIDs) != 1 ||
		b2.Planned[0].Code != "EF09MA05" || !b2.Planned[0].Covered || b2.Planned[1].Covered || b2.Planned[0].Period != "2º bimestre" {
		t.Fatalf("planejado no 2º = %+v", b2.Planned)
	}

	b1, _ := svc.Coverage(ctx, coord, "cls_9a", 2026, 1)
	if b1.PlannedCount != 2 || b1.Planned[0].Code != "EF09MA01" || b1.PlannedCoveredCount != 0 {
		t.Fatalf("planejado no 1º = %+v", b1.Planned)
	}
	// O 1º bimestre da escola não vaza para o 3º nem o 2º se repete.
	b3, _ := svc.Coverage(ctx, coord, "cls_9a", 2026, 3)
	if b3.PlannedCount != 0 {
		t.Fatalf("planejado no 3º = %+v", b3.Planned)
	}
}

// P1.3: com aula agendada, a cobertura vale pela data da aula já dada, não pela
// publicação. Plano sem aula agendada continua pela publicação.
func TestCoverageUsesLessonDates(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	plansSvc := plans.New(repo, &ai.Fake{}, analytics.NewRecorder(), clock, ids, plans.Options{})
	now := time.Date(2026, 9, 15, 12, 0, 0, 0, time.UTC)
	svc := New(repo, repo, repo).WithClock(func() time.Time { return now })
	ctx := context.Background()
	ana := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Role: lessonplan.RoleProfessor}
	coord := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_coord", Role: lessonplan.RoleCoordinator}

	publish := func(title, code string) *lessonplan.Plan {
		t.Helper()
		p, err := plansSvc.Create(ctx, ana, plans.CreateInput{
			Info: lessonplan.Info{Title: title, Subject: "Matemática", Grade: "9º ano", ClassIDs: []string{"cls_9a"}, DurationMinutes: 50},
			Content: lessonplan.Content{
				Objectives: []string{"Obj"}, Skills: []lessonplan.BNCCRef{{Code: code, Description: title}},
				Stages: []lessonplan.Stage{{Name: "A", DurationMinutes: 50, Description: "D"}},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := plansSvc.SubmitForReview(ctx, ana, p.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := plansSvc.Approve(ctx, coord, p.ID); err != nil {
			t.Fatal(err)
		}
		return p
	}
	lesson := func(p *lessonplan.Plan, at time.Time) {
		t.Helper()
		ev, err := calevent.New("evt_"+p.ID, "sch_a", "usr_ana", p.Info.Title, calevent.KindClass,
			at, at.Add(50*time.Minute), "cls_9a", calevent.RefLessonPlan, p.ID, clock.Now())
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.InsertCalendarEvent(ctx, ev); err != nil {
			t.Fatal(err)
		}
	}

	given := publish("Dada em agosto", "EF09MA01")
	lesson(given, time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC))
	future := publish("Agendada para outubro", "EF09MA02")
	lesson(future, time.Date(2026, 10, 10, 10, 0, 0, 0, time.UTC))
	publish("Sem aula agendada", "EF09MA03")

	codes := func(bim int) []string {
		t.Helper()
		got, err := svc.Coverage(ctx, coord, "cls_9a", 2026, bim)
		if err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, c := range got.Covered {
			out = append(out, c.Code)
		}
		return out
	}
	// Publicados em maio (2º bimestre): só o plano sem aula conta por publicação.
	if got := codes(2); len(got) != 1 || got[0] != "EF09MA03" {
		t.Errorf("2º bimestre = %v, quer [EF09MA03]", got)
	}
	// 3º bimestre: a aula de agosto já foi dada; a de outubro ainda não.
	if got := codes(3); len(got) != 1 || got[0] != "EF09MA01" {
		t.Errorf("3º bimestre = %v, quer [EF09MA01] (outubro ainda não aconteceu)", got)
	}
}

// Plano de semestre vale nos dois bimestres que cobre (com ou sem datas); o
// plano de um bimestre só vale no bimestre dele, não no 1º.
func TestCoveragePlannedFromSemesterAndSinglePeriod(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)}
	plansSvc := plans.New(repo, &ai.Fake{}, analytics.NewRecorder(), clock, &sys.SeqIDGen{}, plans.Options{})
	svc := New(repo, repo, repo)
	ctx := context.Background()
	ana := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Role: lessonplan.RoleProfessor}
	coord := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_coord", Role: lessonplan.RoleCoordinator}
	info := lessonplan.Info{Title: "Período", Subject: "Matemática", Grade: "9º ano", ClassIDs: []string{"cls_9a"}}
	unit := func(code string) []lessonplan.AnnualUnit {
		return []lessonplan.AnnualUnit{{Title: code, Skills: []lessonplan.BNCCRef{{Code: code}}}}
	}
	create := func(a *lessonplan.Annual) {
		t.Helper()
		p, err := plansSvc.Create(ctx, ana, plans.CreateInput{Info: info, Content: lessonplan.Content{Annual: a}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := plansSvc.SubmitForReview(ctx, ana, p.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := plansSvc.Approve(ctx, coord, p.ID); err != nil {
			t.Fatal(err)
		}
	}
	// 1º semestre com datas; 2º semestre sem datas (vale pela posição).
	create(&lessonplan.Annual{PeriodKind: lessonplan.PeriodSemester, Periods: []lessonplan.AnnualPeriod{
		{Name: "1º semestre", Start: "2026-02-02", End: "2026-07-10", Units: unit("EF09MA01")},
		{Name: "2º semestre", Units: unit("EF09MA09")},
	}})
	// Plano só do 3º bimestre, sem datas.
	create(&lessonplan.Annual{PeriodKind: lessonplan.PeriodBimester, PeriodNumber: 3, Periods: []lessonplan.AnnualPeriod{
		{Name: "3º bimestre", Units: unit("EF09MA07")},
	}})

	want := map[int][]string{1: {"EF09MA01"}, 2: {"EF09MA01"}, 3: {"EF09MA07", "EF09MA09"}, 4: {"EF09MA09"}}
	for b, codes := range want {
		r, err := svc.Coverage(ctx, coord, "cls_9a", 2026, b)
		if err != nil {
			t.Fatal(err)
		}
		got := make([]string, 0, len(r.Planned))
		for _, p := range r.Planned {
			got = append(got, p.Code)
		}
		if len(got) != len(codes) {
			t.Fatalf("bimestre %d: planejado = %v, esperado %v", b, got, codes)
		}
		for i := range codes {
			if got[i] != codes[i] {
				t.Fatalf("bimestre %d: planejado = %v, esperado %v", b, got, codes)
			}
		}
	}
}
