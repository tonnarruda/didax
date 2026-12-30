package mongo_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/app/analytics"
	"github.com/tonnarruda/didax/backend/internal/app/interventions"
	"github.com/tonnarruda/didax/backend/internal/app/terms"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/nextstep"
	"github.com/tonnarruda/didax/backend/internal/pkg/dbstats"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestSnoozeRoundTrip(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	mk := func(tenant, user, class string, k nextstep.Kind, at time.Time) nextstep.Snooze {
		z, err := nextstep.NewSnooze(tenant, user, class, "Ciências", k, at)
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.SaveSnooze(ctx, z); err != nil {
			t.Fatal(err)
		}
		return z
	}
	list := func(tenant, user string, at time.Time) int {
		l, err := repo.ListSnoozes(ctx, tenant, user, at)
		if err != nil {
			t.Fatal(err)
		}
		return len(l)
	}
	mk("sch_a", "usr_ana", "cls_a", nextstep.Intervene, now.Add(-time.Hour))
	z := mk("sch_a", "usr_ana", "cls_a", nextstep.Intervene, now) // renova, não duplica
	mk("sch_a", "usr_ana", "cls_b", nextstep.Assess, now)
	mk("sch_a", "usr_beto", "cls_a", nextstep.Intervene, now)
	mk("sch_b", "usr_ana", "cls_a", nextstep.Intervene, now)
	if n := list("sch_a", "usr_ana", now); n != 2 {
		t.Fatalf("da Ana = %d", n)
	}
	if n := list("sch_a", "usr_ana", z.Until); n != 0 {
		t.Fatalf("vencidos = %d", n)
	}
	if err := repo.DeleteSnooze(ctx, "sch_a", "usr_ana", "cls_a", "Ciências", nextstep.Intervene); err != nil {
		t.Fatal(err)
	}
	if a, b, c := list("sch_a", "usr_ana", now), list("sch_a", "usr_beto", now), list("sch_b", "usr_ana", now); a != 1 || b != 1 || c != 1 {
		t.Fatalf("depois de retomar = %d %d %d", a, b, c)
	}
}

// 4.4: o professor com dez turmas faz o mesmo número de idas ao banco que o
// de duas, com entrega, dificuldade e intervenção com rascunho em cada uma.
func TestNextStepsQueriesDoNotGrowWithClasses(t *testing.T) {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		t.Skip("MONGO_URI não definida")
	}
	now := time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC)
	run := func(classes int) (int, *interventions.NextStepsResult) {
		ctx := context.Background()
		client, db, err := mongoadapter.Connect(ctx, uri, fmt.Sprintf("didax_test_nextsteps_%d", classes), mongoadapter.WithDBStats())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = db.Drop(ctx); _ = client.Disconnect(ctx) })
		repo := mongoadapter.NewRepo(db)
		must := func(err error) {
			t.Helper()
			if err != nil {
				t.Fatal(err)
			}
		}
		for n := range classes {
			class := fmt.Sprintf("cls_%02d", n)
			c, err := classroom.New(class, "sch_a", "usr_ana", fmt.Sprintf("Turma %02d", n), "7º ano", "Ciências", now)
			must(err)
			must(repo.InsertClass(ctx, c))
			for e := range 3 {
				id := fmt.Sprintf("asm_%02d_%d", n, e)
				a := &assessment.Assessment{ID: id, TenantID: "sch_a", OwnerID: "usr_ana", Title: id, Subject: "Ciências", ClassIDs: []string{class},
					Status: assessment.StatusPublished, Kind: assessment.KindExam, PeriodID: "2026-2", CreatedAt: now, UpdatedAt: now}
				if e == 2 {
					a.Status = assessment.StatusDraft
				}
				must(repo.InsertAssessment(ctx, a))
				if e == 2 {
					continue
				}
				must(repo.InsertSubmission(ctx, &correction.Submission{ID: "sub_" + id, TenantID: "sch_a", OwnerID: "usr_ana", AssessmentID: id, ClassID: class,
					StudentID: "stu_" + class, StudentName: "Aluno", Status: correction.StatusPending, CreatedAt: now, UpdatedAt: now}))
			}
			it, err := intervention.New("itv_"+class, "sch_a", &diagnosis.Snapshot{ClassID: class, Subject: "Ciências", SkillCodes: []string{"EF07CI02"},
				Students: []diagnosis.SnapshotStudent{{StudentID: "stu_" + class, SkillCode: "EF07CI02", Status: diagnosis.StatusDifficulty}}},
				[]string{"stu_" + class}, "", "", "usr_ana", "Ana", "usr_ana", now)
			must(err)
			must(it.AddActivity(fmt.Sprintf("asm_%02d_2", n), now))
			must(repo.InsertIntervention(ctx, it))
		}
		clock := &sys.FixedClock{T: now}
		diag := analytics.New(repo, repo, repo, terms.New(repo, repo, clock)).WithClock(clock.Now).WithSkillFacts(repo)
		svc := interventions.New(repo, repo, repo, diag, clock, &sys.SeqIDGen{}).WithFacts(repo).WithSnoozes(repo)
		st := &dbstats.Stats{}
		res, err := svc.NextSteps(dbstats.With(ctx, st), lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor})
		must(err)
		cmds, _, _ := st.Totals()
		return int(cmds), res
	}
	two, _ := run(2)
	ten, res := run(10)
	if two != ten || two == 0 {
		t.Errorf("idas ao banco: 2 turmas = %d, 10 turmas = %d", two, ten)
	}
	t.Logf("idas ao banco: %d", ten)
	if len(res.Items) != 10 {
		t.Fatalf("linhas = %d", len(res.Items))
	}
	for _, it := range res.Items {
		if it.Step.Kind != nextstep.Correct || it.Step.Ungraded != 2 || len(it.Others) != 1 || it.Others[0].Kind != nextstep.CreateActivity || it.Others[0].Intervention.DraftID == "" {
			t.Errorf("%s = %+v", it.ClassName, it)
		}
	}
}
