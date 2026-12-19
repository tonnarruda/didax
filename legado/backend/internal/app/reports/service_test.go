package reports

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/analytics"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// F1-08: o resumo antigo é só um recorte do serviço de indicadores (o ano
// letivo atual). As regras de cálculo são testadas em app/analytics.
func TestSummaryIsTheAnalyticsYear(t *testing.T) {
	ctx := context.Background()
	mem := memrepo.New()
	now := time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC)
	c, _ := classroom.New("cls_a", "sch_a", "usr_ana", "7º A", "7º ano", "Ciências", now)
	if err := mem.InsertClass(ctx, c); err != nil {
		t.Fatal(err)
	}
	for i, p := range []string{"2026-1", "2026-2"} {
		a := &assessment.Assessment{ID: "asm_" + p, TenantID: "sch_a", OwnerID: "usr_ana", Title: "Prova " + p, Subject: "Ciências",
			ClassIDs: []string{"cls_a"}, Status: assessment.StatusPublished, PeriodID: p, CreatedAt: now, UpdatedAt: now}
		if err := mem.InsertAssessment(ctx, a); err != nil {
			t.Fatal(err)
		}
		score := []float64{4, 7}[i]
		s := &correction.Submission{ID: "sub_" + p, TenantID: "sch_a", OwnerID: "usr_ana", AssessmentID: a.ID, ClassID: "cls_a",
			StudentID: "s1", StudentName: "Bia", Status: correction.StatusGraded, Score: &score, CreatedAt: now, UpdatedAt: now}
		if err := mem.InsertSubmission(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	svc := New(mem, mem, mem).WithClock(func() time.Time { return now })
	ana := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Role: lessonplan.RoleProfessor}
	got, err := svc.Summary(ctx, ana, "")
	if err != nil {
		t.Fatal(err)
	}
	want, err := svc.Analytics().Compute(ctx, ana, analytics.Query{Period: "2026"})
	if err != nil {
		t.Fatal(err)
	}
	// Bia: (4 + 7) / 2 = 5,5 no ano → em atenção. A prova do 1º bimestre tem
	// uma nota só: abaixo da amostra mínima, não é conteúdo difícil (I-09).
	if got.AvgScore == nil || *got.AvgScore != 5.5 || *want.Overview.Average != 5.5 {
		t.Fatalf("média = %v, indicadores = %v; quer 5,5", got.AvgScore, want.Overview.Average)
	}
	if len(got.AtRiskStudents) != 1 || got.AtRiskStudents[0].Name != "Bia" || len(got.HardTopics) != 0 {
		t.Fatalf("resumo = %+v", got)
	}
	if len(got.ClassEvolution) != 2 || got.ClassEvolution[0].Label != "1º bimestre" || got.ClassEvolution[1].Value != 7 {
		t.Fatalf("evolução = %+v", got.ClassEvolution)
	}
}

func TestSummaryWithoutGradesHasNullAverage(t *testing.T) {
	// B4: sem nota, a média é nula (a tela mostra "—", não "0,0").
	mem := memrepo.New()
	got, err := New(mem, mem, mem).Summary(context.Background(), lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}, "")
	if err != nil {
		t.Fatal(err)
	}
	if got.AvgScore != nil {
		t.Fatalf("AvgScore = %v, quer nulo", *got.AvgScore)
	}
}
