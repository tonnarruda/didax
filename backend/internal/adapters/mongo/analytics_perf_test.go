package mongo_test

import (
	"context"
	"fmt"
	"os"
	"sort"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"

	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/app/analytics"
	"github.com/tonnarruda/didax/backend/internal/app/terms"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// F1-08: escola de 1.500 alunos (50 turmas de 30, duas disciplinas, 40
// avaliações por turma no ano, 60 mil envios). O painel da escola tem que
// responder em menos de 3 s no p95, no período atual e no ano todo.
func TestAnalyticsPerformance1500Students(t *testing.T) {
	if raceEnabled {
		t.Skip("teste de carga: medido sem -race, no passo próprio do CI")
	}
	if testing.Short() {
		t.Skip("teste de carga")
	}
	repo := setup(t)
	ctx := context.Background()
	_, raw, err := mongoadapter.Connect(ctx, os.Getenv("MONGO_URI"), "didax_test_"+t.Name())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC)
	const classes, perClass, perSubjectPeriod = 50, 30, 5
	var subs []any
	for c := range classes {
		cls, _ := classroom.New(fmt.Sprintf("cls_%02d", c), tenant, "usr_ana", fmt.Sprintf("Turma %02d", c), fmt.Sprintf("%dº ano", 6+c%4), "Ciências", now)
		_ = cls.Assign("usr_beto", "Matemática", now)
		for s := range perClass {
			cls.Students = append(cls.Students, classroom.Student{ID: fmt.Sprintf("stu_%02d_%02d", c, s), Name: "Aluno"})
		}
		if err := repo.InsertClass(ctx, cls); err != nil {
			t.Fatal(err)
		}
		for p := 1; p <= 4; p++ {
			for _, subj := range []struct{ owner, name string }{{"usr_ana", "Ciências"}, {"usr_beto", "Matemática"}} {
				for k := range perSubjectPeriod {
					id := fmt.Sprintf("asm_%02d_%d_%s_%d", c, p, subj.owner, k)
					a := &assessment.Assessment{ID: id, TenantID: tenant, OwnerID: subj.owner, Title: id, Subject: subj.name,
						ClassIDs: []string{cls.ID}, Status: assessment.StatusPublished, PeriodID: fmt.Sprintf("2026-%d", p),
						Items: []assessment.AssessmentItem{{Prompt: "q", Points: float64(1 + k%3)}}, CreatedAt: now, UpdatedAt: now}
					if err := repo.InsertAssessment(ctx, a); err != nil {
						t.Fatal(err)
					}
					for s := range perClass {
						score := float64((c + s + k) % 11)
						doc := bson.M{"_id": id + fmt.Sprintf("_%02d", s), "tenant_id": tenant, "owner_id": subj.owner, "assessment_id": id,
							"class_id": cls.ID, "student_id": fmt.Sprintf("stu_%02d_%02d", c, s), "student_name": "Aluno",
							"status": "graded", "score": score, "answers": bson.A{bson.M{"question_index": 0, "text": "resposta longa do aluno, como no dado real"}},
							"created_at": now, "updated_at": now}
						subs = append(subs, doc)
					}
				}
			}
		}
	}
	if _, err := raw.Collection(mongoadapter.CollSubmissions).InsertMany(ctx, subs); err != nil {
		t.Fatal(err)
	}
	svc := analytics.New(repo, repo, repo, terms.New(repo, repo, &sys.FixedClock{T: now}))
	director := lessonplan.Actor{UserID: "usr_dir", Name: "Dir.", Role: lessonplan.RoleDirector, TenantID: tenant}
	for _, period := range []string{"", "2026"} {
		var took []time.Duration
		for range 10 {
			start := time.Now()
			r, err := svc.Compute(ctx, director, analytics.Query{Period: period})
			if err != nil {
				t.Fatal(err)
			}
			took = append(took, time.Since(start))
			if r.Overview.Students != classes*perClass {
				t.Fatalf("alunos = %d, quer %d", r.Overview.Students, classes*perClass)
			}
		}
		sort.Slice(took, func(i, j int) bool { return took[i] < took[j] })
		p95 := took[len(took)*95/100]
		t.Logf("período %q: p50 %v, p95 %v", period, took[len(took)/2], p95)
		if p95 > 3*time.Second {
			t.Fatalf("p95 = %v, quer < 3 s", p95)
		}
	}
}
