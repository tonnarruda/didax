package analytics

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/terms"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// F1-18 (aceite): a turma de 2026 não aparece nos indicadores de 2027; e,
// depois da virada, com as turmas de 2026 encerradas, 2026 continua
// consultável.
func TestIndicatorsFollowSchoolYear(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	jan := time.Date(2027, 2, 10, 12, 0, 0, 0, time.UTC)

	// Virada: 7º A de 2026 vira 8º A de 2027, com os alunos; as de 2026 são
	// encerradas.
	old, _ := f.mem.FindClassByID(ctx, tenant, "cls_7a")
	next, err := old.Promote("cls_8a_27", "8º A", "8º ano", 2027, classroom.PromoteOptions{Teachers: true, Students: true}, jan)
	if err != nil {
		t.Fatal(err)
	}
	_ = f.mem.InsertClass(ctx, next)
	for _, id := range []string{"cls_7a", "cls_7b"} {
		c, _ := f.mem.FindClassByID(ctx, tenant, id)
		if id == "cls_7a" {
			c = old
		}
		_ = c.SetStatus(classroom.StatusEnded, jan)
		_ = f.mem.UpdateClass(ctx, c)
	}
	a := &assessment.Assessment{ID: "B1", TenantID: tenant, OwnerID: "usr_ana", Title: "Prova 2027", Subject: "Ciências",
		ClassIDs: []string{"cls_8a_27"}, Status: assessment.StatusPublished, Kind: assessment.KindExam, PeriodID: "2027-1", CreatedAt: jan, UpdatedAt: jan}
	_ = f.mem.InsertAssessment(ctx, a)
	score := 3.0
	_ = f.mem.InsertSubmission(ctx, &correction.Submission{ID: "sub_B1_s1", TenantID: tenant, OwnerID: "x", AssessmentID: "B1",
		ClassID: "cls_8a_27", StudentID: "s1", StudentName: "Aluno s1", Status: correction.StatusGraded, Score: &score, CreatedAt: jan, UpdatedAt: jan})

	svc := New(f.mem, f.mem, f.mem, terms.New(f.mem, f.mem, &sys.FixedClock{T: jan})).WithClock(func() time.Time { return jan })
	r, err := svc.Compute(ctx, director, Query{})
	if err != nil {
		t.Fatal(err)
	}
	if r.Year != 2027 || len(r.ByClass) != 1 || r.ByClass[0].Key != "cls_8a_27" || r.Overview.Classes != 1 {
		t.Fatalf("2027: ano %d, turmas %+v", r.Year, r.ByClass)
	}
	for _, o := range r.Options.Classes {
		if o.ID != "cls_8a_27" {
			t.Fatalf("turma de outro ano no filtro de 2027: %+v", r.Options.Classes)
		}
	}
	if avg(r.Overview.Average) != 3 {
		t.Fatalf("média de 2027 = %v, quer 3 (só a prova de 2027)", avg(r.Overview.Average))
	}

	// 2026 continua consultável, com as encerradas da virada.
	r26, err := svc.Compute(ctx, director, Query{Period: "2026"})
	if err != nil {
		t.Fatal(err)
	}
	// As três de 2026: a 7º A e a 7º B, encerradas na virada, e a 8º A,
	// encerrada no meio do ano. Em ano que já passou toda encerrada conta
	// (a turma do 9º ano que se forma não é passada adiante e só é
	// encerrada; ela não pode sumir do histórico).
	if r26.Year != 2026 || len(r26.ByClass) != 3 || r26.Overview.Classes != 3 {
		t.Fatalf("2026 depois da virada: %+v", r26.ByClass)
	}
	for _, g := range r26.ByClass {
		if g.Key == "cls_8a_27" {
			t.Fatal("turma de 2027 em 2026")
		}
	}
}
