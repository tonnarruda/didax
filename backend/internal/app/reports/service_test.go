package reports_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/app/reports"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func setup(t *testing.T) (*reports.Service, *memory.Store, *assessments.Service, campus.Actor, campus.Actor, campus.Actor, string, string) {
	t.Helper()
	store := memory.New()
	ctx := context.Background()
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	_ = store.InsertSchool(ctx, school.School{ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Demo", Status: school.StatusActive, Modules: []school.Module{school.ModuleGestao}})
	class, _ := classroom.New("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a41", "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "5º A", "5º ano", now)
	_ = class.Assign("u-ana", "Matemática", now)
	_ = store.InsertClass(ctx, *class)
	st, _ := student.New("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a42", class.TenantID, student.Input{Name: "Aluno Demo", Email: "aluno@escola.didax"}, now)
	st.UserID = "u-aluno"
	_ = store.InsertStudent(ctx, *st)
	_ = store.InsertEnrollment(ctx, student.Enrollment{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a43", TenantID: class.TenantID, StudentID: st.ID, ClassID: class.ID, SchoolYear: class.Year(), Status: student.EnrollmentActive, StartedAt: now})
	clock := sys.FixedClock{T: now}
	campusSvc := campus.New(store, auth.New(store, clock), clock)
	catalog, err := bncc.LoadFirst("data/bncc.json", "../../data/bncc.json", "../../../data/bncc.json")
	if err != nil {
		t.Fatal(err)
	}
	planSvc := plans.New(store, campusSvc, catalog, ai.Fake{}, clock)
	assessmentSvc := assessments.New(store, campusSvc, planSvc, catalog, ai.Fake{}, clock)
	svc := reports.New(store, campusSvc, assessmentSvc, clock)
	teacher := campus.Actor{TenantID: class.TenantID, UserID: "u-ana", Role: identity.RoleProfessor, Name: "Ana"}
	aluno := campus.Actor{TenantID: class.TenantID, UserID: "u-aluno", Role: identity.RoleStudent, Name: "Aluno"}
	other := campus.Actor{TenantID: "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", UserID: "u-bruno", Role: identity.RoleProfessor, Name: "Bruno"}
	return svc, store, assessmentSvc, teacher, aluno, other, class.ID, st.ID
}

func TestSummaryDiagnosisCoverageAndReportCard(t *testing.T) {
	svc, store, assessmentSvc, teacher, aluno, other, classID, studentID := setup(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	item, err := assessmentSvc.Create(ctx, teacher, assessment.Input{
		Title: "Frações", Subject: "Matemática", Grade: "5º ano", ClassIDs: []string{classID},
		Items: []assessment.Item{{Prompt: "1/2 + 1/2", Type: question.TypeOpen, Points: 10, SkillCodes: []string{"EF05MA03"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	published, err := assessmentSvc.Publish(ctx, teacher, item.ID, assessment.ApplicationDigital)
	if err != nil {
		t.Fatal(err)
	}
	corr, err := correction.New(sys.NewID(), teacher.TenantID, published.ID, studentID, classID, []correction.Item{{Prompt: "1/2 + 1/2", Type: question.TypeOpen, Points: 10}}, []correction.Answer{{ItemIndex: 0, Text: "1"}}, now)
	if err != nil {
		t.Fatal(err)
	}
	corr.Score = 4
	corr.Status = correction.StatusGraded
	corr.Items[0].Score = 4
	corr.Items[0].Status = correction.ItemGraded
	if err := store.InsertCorrection(ctx, *corr); err != nil {
		t.Fatal(err)
	}
	summary, err := svc.Summary(ctx, teacher, reports.Filter{})
	if err != nil || len(summary.Classes) == 0 || summary.Classes[0].Average == 0 {
		t.Fatalf("resumo = %+v %v", summary, err)
	}
	diag, err := svc.Diagnosis(ctx, teacher, reports.Filter{ClassID: classID})
	if err != nil || len(diag.Skills) == 0 {
		t.Fatalf("diagnóstico = %+v %v", diag, err)
	}
	if _, err := svc.Diagnosis(ctx, aluno, reports.Filter{}); !errors.Is(err, reports.ErrForbidden) {
		t.Fatalf("aluno diagnóstico = %v", err)
	}
	hidden, err := svc.Summary(ctx, other, reports.Filter{})
	if err != nil || len(hidden.Classes) != 0 {
		t.Fatalf("outra escola = %+v %v", hidden, err)
	}
	plan, err := lessonplan.New(sys.NewID(), teacher.TenantID, teacher.UserID, lessonplan.OriginManual, lessonplan.Info{Title: "Frações", Subject: "Matemática", Grade: "5º ano", ClassIDs: []string{classID}}, lessonplan.Content{Skills: []lessonplan.Skill{{Code: "EF05MA03"}}}, now)
	if err != nil {
		t.Fatal(err)
	}
	plan.Status = lessonplan.StatusPublished
	if err := store.InsertPlan(ctx, *plan); err != nil {
		t.Fatal(err)
	}
	cov, err := svc.Coverage(ctx, teacher, 2026, 4)
	if err != nil || len(cov.Skills) == 0 {
		t.Fatalf("cobertura = %+v %v", cov, err)
	}
	card, err := svc.ReportCard(ctx, aluno, 2026)
	if err != nil {
		t.Fatal(err)
	}
	if len(card.Subjects) == 0 {
		t.Fatalf("boletim = %+v", card)
	}
	if _, err := svc.ReportCard(ctx, teacher, 2026); !errors.Is(err, reports.ErrForbidden) {
		t.Fatalf("professor no boletim = %v", err)
	}
}

func TestRecoveryCreatesDraft(t *testing.T) {
	svc, _, _, teacher, _, _, classID, _ := setup(t)
	item, err := svc.Recovery(context.Background(), teacher, reports.RecoveryInput{ClassID: classID, SkillCode: "EF05MA03", Subject: "Matemática", Grade: "5º ano"})
	if err != nil || item.ID == "" || item.Status != assessment.StatusDraft {
		t.Fatalf("recuperação = %+v %v", item, err)
	}
}
