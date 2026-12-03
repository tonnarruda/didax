package mongo_test

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	domainsettings "github.com/tonnarruda/didax/backend/internal/domain/settings"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func moduleQuestion(t *testing.T, id, owner string) *question.Question {
	t.Helper()
	q, err := question.New(id, tenant, owner, question.Input{
		Prompt: "Qual a capital?", Type: question.TypeOpen,
		Difficulty: question.DifficultyEasy, Subject: "Geografia", Grade: "6º ano",
		SkillCodes: []string{"EF06GE01"}, Tags: []string{"capitais"},
	}, t0)
	if err != nil {
		t.Fatalf("question.New: %v", err)
	}
	return q
}

func moduleAssessment(t *testing.T, id, owner string) *assessment.Assessment {
	t.Helper()
	a, err := assessment.New(id, tenant, owner, assessment.Input{
		Title: "Prova 1", Subject: "História", Grade: "9º ano", ClassIDs: []string{"cls_9a"},
		Items: []assessment.AssessmentItem{{
			Prompt: "Explique a Revolução", Type: question.TypeOpen, Points: 1,
		}},
	}, assessment.OriginManual, t0)
	if err != nil {
		t.Fatalf("assessment.New: %v", err)
	}
	return a
}

func moduleMaterial(t *testing.T, id, owner string) *material.Material {
	t.Helper()
	m, err := material.New(id, tenant, owner, material.Input{
		Title: "Slides Revolução", Type: material.TypeSlides,
		Subject: "História", Grade: "9º ano", ClassIDs: []string{"cls_9a"},
		Outline: []string{"Intro", "Desenvolvimento"},
	}, material.OriginManual, t0)
	if err != nil {
		t.Fatalf("material.New: %v", err)
	}
	return m
}

func moduleSubmission(t *testing.T, id, owner string) *correction.Submission {
	t.Helper()
	s, err := correction.New(id, tenant, owner, correction.Input{
		AssessmentID: "asm_1", ClassID: "cls_9a", StudentID: "stu_1", StudentName: "João",
		Answers: []correction.Answer{{ItemIndex: 0, Text: "resposta"}},
	}, t0)
	if err != nil {
		t.Fatalf("correction.New: %v", err)
	}
	return s
}

func moduleEvent(t *testing.T, id, owner, title string, starts, ends time.Time) *calevent.Event {
	t.Helper()
	e, err := calevent.New(id, tenant, owner, title, calevent.KindClass, starts, ends, "cls_9a", "plan", "lp_1", t0)
	if err != nil {
		t.Fatalf("calevent.New: %v", err)
	}
	return e
}

func moduleClass(t *testing.T, id, owner, name string) *classroom.Class {
	t.Helper()
	c, err := classroom.New(id, tenant, owner, name, "9º ano", "História", t0)
	if err != nil {
		t.Fatalf("classroom.New: %v", err)
	}
	return c
}

func TestConnectInvalidURI(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, _, err := mongoadapter.Connect(ctx, "mongodb://127.0.0.1:1", "didax_test_unreachable")
	if err == nil {
		t.Fatal("Connect deveria falhar quando o servidor não responde")
	}
}

func TestInsertPlanConflict(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()

	p := newPlan("lp_dup", "usr_ana", "Plano")
	if err := repo.Insert(ctx, p); err != nil {
		t.Fatal(err)
	}
	if err := repo.Insert(ctx, p); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Errorf("Insert duplicado: quer conflict, veio %v", err)
	}
}

func TestCountOwnedAndDeleteVersions(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()

	for _, id := range []string{"lp_1", "lp_2"} {
		if err := repo.Insert(ctx, newPlan(id, "usr_ana", id)); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.Insert(ctx, newPlan("lp_3", "usr_bruno", "C")); err != nil {
		t.Fatal(err)
	}

	n, err := repo.CountOwned(ctx, tenant, "usr_ana")
	if err != nil || n != 2 {
		t.Errorf("CountOwned = %d, %v; quer 2", n, err)
	}

	p := newPlan("lp_v", "usr_ana", "Versões")
	if err := repo.Insert(ctx, p); err != nil {
		t.Fatal(err)
	}
	for num := 1; num <= 3; num++ {
		v := lessonplan.NewVersion("lpv", p, num, lessonplan.ReasonUpdated, professor("usr_ana"), t0)
		if err := repo.InsertVersion(ctx, v); err != nil {
			t.Fatal(err)
		}
	}

	deleted, err := repo.DeleteVersions(ctx, tenant, p.ID)
	if err != nil || deleted != 3 {
		t.Errorf("DeleteVersions = %d, err=%v; quer 3", deleted, err)
	}
}

func TestClassesCRUD(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()

	c1 := moduleClass(t, "cls_1", "usr_ana", "Turma B")
	c1.Students = []classroom.Student{{
		ID: "stu_1", Name: "Maria", Email: "maria@escola.com", CreatedAt: t0,
	}}
	c2 := moduleClass(t, "cls_2", "usr_ana", "Turma A")
	c3 := moduleClass(t, "cls_3", "usr_bruno", "Outra")

	for _, c := range []*classroom.Class{c1, c2, c3} {
		if err := repo.InsertClass(ctx, c); err != nil {
			t.Fatalf("InsertClass(%s): %v", c.ID, err)
		}
	}
	if err := repo.InsertClass(ctx, c1); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Errorf("InsertClass duplicado: quer conflict, veio %v", err)
	}

	got, err := repo.FindClassByID(ctx, tenant, "cls_1")
	if err != nil || got.Name != "Turma B" || len(got.Students) != 1 {
		t.Fatalf("FindClassByID: %+v, err=%v", got, err)
	}
	got.Name = "mutado"
	again, _ := repo.FindClassByID(ctx, tenant, "cls_1")
	if again.Name != "Turma B" {
		t.Error("mutação vazou no clone de turma")
	}

	c1.Name = "Turma B atualizada"
	if err := repo.UpdateClass(ctx, c1); err != nil {
		t.Fatal(err)
	}
	if lessonplan.CodeOf(repo.UpdateClass(ctx, moduleClass(t, "cls_x", "usr_ana", "X"))) != lessonplan.CodeNotFound {
		t.Error("UpdateClass inexistente: quer not_found")
	}

	byOwner, err := repo.ListClasses(ctx, tenant, "usr_ana")
	if err != nil || len(byOwner) != 2 {
		t.Fatalf("ListClasses owner: len=%d, err=%v", len(byOwner), err)
	}
	if byOwner[0].Name != "Turma A" || byOwner[1].Name != "Turma B atualizada" {
		t.Errorf("ordem por nome: %q, %q", byOwner[0].Name, byOwner[1].Name)
	}

	all, err := repo.ListClasses(ctx, tenant, "")
	if err != nil || len(all) != 3 {
		t.Errorf("ListClasses tenant: len=%d, err=%v", len(all), err)
	}

	if err := repo.DeleteClass(ctx, tenant, "cls_1"); err != nil {
		t.Fatal(err)
	}
	if lessonplan.CodeOf(repo.DeleteClass(ctx, tenant, "cls_1")) != lessonplan.CodeNotFound {
		t.Error("DeleteClass inexistente: quer not_found")
	}
	if _, err := repo.FindClassByID(ctx, other, "cls_2"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Error("FindClassByID outro tenant: quer not_found")
	}
}

func TestQuestionsCRUD(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	q := moduleQuestion(t, "q_1", "usr_ana")

	if err := repo.InsertQuestion(ctx, q); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertQuestion(ctx, q); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Errorf("InsertQuestion duplicado: quer conflict, veio %v", err)
	}

	got, err := repo.FindQuestionByID(ctx, tenant, "q_1")
	if err != nil || got.Prompt != q.Prompt {
		t.Fatalf("FindQuestionByID: %+v, err=%v", got, err)
	}

	q2 := moduleQuestion(t, "q_2", "usr_ana")
	q2.Subject = "História"
	q2.Grade = "9º ano"
	q2.Prompt = "Quem descobriu o Brasil?"
	if err := repo.InsertQuestion(ctx, q2); err != nil {
		t.Fatal(err)
	}

	q.Prompt = "Qual a capital do Brasil?"
	if err := repo.UpdateQuestion(ctx, q); err != nil {
		t.Fatal(err)
	}
	if lessonplan.CodeOf(repo.UpdateQuestion(ctx, moduleQuestion(t, "q_x", "usr_ana"))) != lessonplan.CodeNotFound {
		t.Error("UpdateQuestion inexistente: quer not_found")
	}

	list, err := repo.ListQuestions(ctx, tenant, "usr_ana", ports.QuestionFilter{Subject: "geografia"})
	if err != nil || len(list) != 1 || list[0].ID != "q_1" {
		t.Errorf("ListQuestions subject: len=%d, err=%v", len(list), err)
	}
	list, err = repo.ListQuestions(ctx, tenant, "usr_ana", ports.QuestionFilter{Text: "descobriu"})
	if err != nil || len(list) != 1 || list[0].ID != "q_2" {
		t.Errorf("ListQuestions text: len=%d, err=%v", len(list), err)
	}
	list, err = repo.ListQuestions(ctx, tenant, "usr_ana", ports.QuestionFilter{Grade: "6º ano"})
	if err != nil || len(list) != 1 || list[0].ID != "q_1" {
		t.Errorf("ListQuestions grade: len=%d, err=%v", len(list), err)
	}

	if err := repo.DeleteQuestion(ctx, tenant, "q_1"); err != nil {
		t.Fatal(err)
	}
	if lessonplan.CodeOf(repo.DeleteQuestion(ctx, tenant, "q_1")) != lessonplan.CodeNotFound {
		t.Error("DeleteQuestion inexistente: quer not_found")
	}
	if _, err := repo.FindQuestionByID(ctx, tenant, "q_x"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("FindQuestionByID inexistente: quer not_found, veio %v", err)
	}
}

func TestAssessmentsCRUDAndIdempotency(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()

	a1 := moduleAssessment(t, "asm_1", "usr_ana")
	a1.IdempotencyKey = "idem-1"
	if err := repo.InsertAssessment(ctx, a1); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertAssessment(ctx, a1); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Errorf("InsertAssessment duplicado: quer conflict, veio %v", err)
	}

	a2 := moduleAssessment(t, "asm_2", "usr_ana")
	a2.IdempotencyKey = "idem-1"
	if err := repo.InsertAssessment(ctx, a2); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Errorf("InsertAssessment idempotency: quer conflict, veio %v", err)
	}

	got, err := repo.FindAssessmentByID(ctx, tenant, "asm_1")
	if err != nil || got.Title != a1.Title {
		t.Fatalf("FindAssessmentByID: %+v, err=%v", got, err)
	}

	byKey, err := repo.FindAssessmentByIdempotencyKey(ctx, tenant, "usr_ana", "idem-1")
	if err != nil || byKey.ID != "asm_1" {
		t.Errorf("FindAssessmentByIdempotencyKey: %+v, err=%v", byKey, err)
	}
	if _, err := repo.FindAssessmentByIdempotencyKey(ctx, tenant, "usr_ana", "  "); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("chave vazia: quer not_found, veio %v", err)
	}

	a1.Title = "Prova atualizada"
	if err := repo.UpdateAssessment(ctx, a1); err != nil {
		t.Fatal(err)
	}
	if lessonplan.CodeOf(repo.UpdateAssessment(ctx, moduleAssessment(t, "asm_x", "usr_ana"))) != lessonplan.CodeNotFound {
		t.Error("UpdateAssessment inexistente: quer not_found")
	}

	a3 := moduleAssessment(t, "asm_3", "usr_bruno")
	a3.Status = assessment.StatusPublished
	if err := repo.InsertAssessment(ctx, a3); err != nil {
		t.Fatal(err)
	}

	byOwner, err := repo.ListAssessments(ctx, tenant, "usr_ana", ports.AssessmentFilter{Text: "prova"})
	if err != nil || len(byOwner) != 1 {
		t.Errorf("ListAssessments owner: len=%d, err=%v", len(byOwner), err)
	}
	all, err := repo.ListAssessments(ctx, tenant, "", ports.AssessmentFilter{Status: assessment.StatusPublished})
	if err != nil || len(all) != 1 || all[0].ID != "asm_3" {
		t.Errorf("ListAssessments tenant: len=%d, err=%v", len(all), err)
	}
	filtered, err := repo.ListAssessments(ctx, tenant, "usr_ana", ports.AssessmentFilter{
		Subject: "História", Grade: "9º ano",
	})
	if err != nil || len(filtered) != 1 || filtered[0].ID != "asm_1" {
		t.Errorf("ListAssessments filtros: len=%d, err=%v", len(filtered), err)
	}
	if _, err := repo.FindAssessmentByID(ctx, tenant, "asm_x"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("FindAssessmentByID inexistente: quer not_found, veio %v", err)
	}

	if err := repo.DeleteAssessment(ctx, tenant, "asm_1"); err != nil {
		t.Fatal(err)
	}
	if lessonplan.CodeOf(repo.DeleteAssessment(ctx, tenant, "asm_1")) != lessonplan.CodeNotFound {
		t.Error("DeleteAssessment inexistente: quer not_found")
	}
}

func TestMaterialsCRUDAndIdempotency(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()

	m1 := moduleMaterial(t, "mat_1", "usr_ana")
	m1.IdempotencyKey = "mat-idem"
	if err := repo.InsertMaterial(ctx, m1); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertMaterial(ctx, m1); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Errorf("InsertMaterial duplicado: quer conflict, veio %v", err)
	}

	m2 := moduleMaterial(t, "mat_2", "usr_ana")
	m2.IdempotencyKey = "mat-idem"
	if err := repo.InsertMaterial(ctx, m2); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Errorf("InsertMaterial idempotency: quer conflict, veio %v", err)
	}

	got, err := repo.FindMaterialByID(ctx, tenant, "mat_1")
	if err != nil || got.Title != m1.Title {
		t.Fatalf("FindMaterialByID: %+v, err=%v", got, err)
	}

	byKey, err := repo.FindMaterialByIdempotencyKey(ctx, tenant, "usr_ana", "mat-idem")
	if err != nil || byKey.ID != "mat_1" {
		t.Errorf("FindMaterialByIdempotencyKey: %+v, err=%v", byKey, err)
	}
	if _, err := repo.FindMaterialByIdempotencyKey(ctx, tenant, "usr_ana", ""); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("chave vazia: quer not_found, veio %v", err)
	}

	m1.Title = "Slides atualizados"
	if err := repo.UpdateMaterial(ctx, m1); err != nil {
		t.Fatal(err)
	}
	if lessonplan.CodeOf(repo.UpdateMaterial(ctx, moduleMaterial(t, "mat_x", "usr_ana"))) != lessonplan.CodeNotFound {
		t.Error("UpdateMaterial inexistente: quer not_found")
	}

	m3 := moduleMaterial(t, "mat_3", "usr_bruno")
	m3.Type = material.TypeWorksheet
	m3.Status = material.StatusPublished
	if err := repo.InsertMaterial(ctx, m3); err != nil {
		t.Fatal(err)
	}

	list, err := repo.ListMaterials(ctx, tenant, "usr_ana", ports.MaterialFilter{
		Type: material.TypeSlides, Subject: "história", Grade: "9º ano", ClassID: "cls_9a", Text: "slides",
	})
	if err != nil || len(list) != 1 || list[0].ID != "mat_1" {
		t.Errorf("ListMaterials filtros: len=%d, err=%v", len(list), err)
	}
	all, err := repo.ListMaterials(ctx, tenant, "", ports.MaterialFilter{Status: material.StatusPublished})
	if err != nil || len(all) != 1 {
		t.Errorf("ListMaterials tenant: len=%d, err=%v", len(all), err)
	}
	noMatch, err := repo.ListMaterials(ctx, tenant, "usr_ana", ports.MaterialFilter{ClassID: "cls_inexistente"})
	if err != nil || len(noMatch) != 0 {
		t.Errorf("ListMaterials classID sem match: len=%d, err=%v", len(noMatch), err)
	}
	if _, err := repo.FindMaterialByID(ctx, tenant, "mat_x"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("FindMaterialByID inexistente: quer not_found, veio %v", err)
	}

	if err := repo.DeleteMaterial(ctx, tenant, "mat_1"); err != nil {
		t.Fatal(err)
	}
	if lessonplan.CodeOf(repo.DeleteMaterial(ctx, tenant, "mat_1")) != lessonplan.CodeNotFound {
		t.Error("DeleteMaterial inexistente: quer not_found")
	}
}

func TestSubmissionsCRUD(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()

	s1 := moduleSubmission(t, "sub_1", "usr_ana")
	if err := repo.InsertSubmission(ctx, s1); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertSubmission(ctx, s1); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Errorf("InsertSubmission duplicado: quer conflict, veio %v", err)
	}

	got, err := repo.FindSubmissionByID(ctx, tenant, "sub_1")
	if err != nil || got.StudentName != "João" {
		t.Fatalf("FindSubmissionByID: %+v, err=%v", got, err)
	}

	// F0-08: a cópia da questão e das habilidades sobrevive ao banco. Usa uma
	// submissão própria para não mudar o status das que o resto do teste lista.
	snapSub := moduleSubmission(t, "sub_snap", "usr_ana")
	snapSub.StudentID = "stu_snap"
	if err := repo.InsertSubmission(ctx, snapSub); err != nil {
		t.Fatal(err)
	}
	snap := []correction.ItemScore{
		{ItemIndex: 0, Points: 1, Max: 1, Source: correction.SourceAnswerKey, QuestionID: "q_1", SkillCodes: []string{"EF05MA03", "EF05MA04"}},
		{ItemIndex: 1, Points: 0, Max: 2, Source: correction.SourceAnswerKey},
	}
	if err := snapSub.GradeItems(snap, "ok", true, t0); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpdateSubmission(ctx, snapSub); err != nil {
		t.Fatal(err)
	}
	reread, err := repo.FindSubmissionByID(ctx, tenant, "sub_snap")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(reread.ItemScores, snap) || !reread.HasItemDetail() {
		t.Fatalf("ItemScores depois do banco = %+v, quer %+v", reread.ItemScores, snap)
	}

	s2 := moduleSubmission(t, "sub_2", "usr_bruno")
	s2.ClassID = "cls_7a"
	s2.StudentID = "stu_2"
	if err := repo.InsertSubmission(ctx, s2); err != nil {
		t.Fatal(err)
	}

	list, err := repo.ListSubmissions(ctx, tenant, "usr_ana", ports.CorrectionFilter{
		AssessmentID: "asm_1", ClassID: "cls_9a", StudentID: "stu_1", Status: correction.StatusPending,
	})
	if err != nil || len(list) != 1 || list[0].ID != "sub_1" {
		t.Errorf("ListSubmissions owner: len=%d, err=%v", len(list), err)
	}
	all, err := repo.ListSubmissions(ctx, tenant, "", ports.CorrectionFilter{ClassID: "cls_7a"})
	if err != nil || len(all) != 1 || all[0].ID != "sub_2" {
		t.Errorf("ListSubmissions tenant: len=%d, err=%v", len(all), err)
	}

	score := 8.5
	s1.Score = &score
	s1.Status = correction.StatusGraded
	if err := repo.UpdateSubmission(ctx, s1); err != nil {
		t.Fatal(err)
	}
	if lessonplan.CodeOf(repo.UpdateSubmission(ctx, moduleSubmission(t, "sub_x", "usr_ana"))) != lessonplan.CodeNotFound {
		t.Error("UpdateSubmission inexistente: quer not_found")
	}
	if _, err := repo.FindSubmissionByID(ctx, tenant, "sub_x"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("FindSubmissionByID inexistente: quer not_found, veio %v", err)
	}
}

func TestCalendarEventsCRUD(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()

	from := t0
	to := t0.Add(24 * time.Hour)
	e1 := moduleEvent(t, "evt_1", "usr_ana", "Aula 1", t0.Add(time.Hour), t0.Add(2*time.Hour))
	e2 := moduleEvent(t, "evt_2", "usr_ana", "Aula 2", t0.Add(3*time.Hour), t0.Add(4*time.Hour))
	eOther := moduleEvent(t, "evt_3", "usr_bruno", "Outro", t0.Add(time.Hour), t0.Add(2*time.Hour))

	for _, e := range []*calevent.Event{e1, e2, eOther} {
		if err := repo.InsertCalendarEvent(ctx, e); err != nil {
			t.Fatalf("InsertCalendarEvent(%s): %v", e.ID, err)
		}
	}
	if err := repo.InsertCalendarEvent(ctx, e1); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Errorf("InsertCalendarEvent duplicado: quer conflict, veio %v", err)
	}

	got, err := repo.FindCalendarEventByID(ctx, tenant, "evt_1")
	if err != nil || got.Title != "Aula 1" {
		t.Fatalf("FindCalendarEventByID: %+v, err=%v", got, err)
	}

	e1.Title = "Aula 1 atualizada"
	if err := repo.UpdateCalendarEvent(ctx, e1); err != nil {
		t.Fatal(err)
	}
	if lessonplan.CodeOf(repo.UpdateCalendarEvent(ctx, moduleEvent(t, "evt_x", "usr_ana", "X", t0, t0.Add(time.Hour)))) != lessonplan.CodeNotFound {
		t.Error("UpdateCalendarEvent inexistente: quer not_found")
	}

	list, err := repo.ListCalendarEvents(ctx, tenant, "usr_ana", from, to)
	if err != nil || len(list) != 2 {
		t.Fatalf("ListCalendarEvents: len=%d, err=%v", len(list), err)
	}
	if !list[0].StartsAt.Before(list[1].StartsAt) {
		t.Error("eventos deveriam estar ordenados por StartsAt")
	}

	if err := repo.DeleteCalendarEvent(ctx, tenant, "evt_1"); err != nil {
		t.Fatal(err)
	}
	if lessonplan.CodeOf(repo.DeleteCalendarEvent(ctx, tenant, "evt_1")) != lessonplan.CodeNotFound {
		t.Error("DeleteCalendarEvent inexistente: quer not_found")
	}
	if _, err := repo.FindCalendarEventByID(ctx, tenant, "evt_x"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("FindCalendarEventByID inexistente: quer not_found, veio %v", err)
	}
}

func TestSettingsAndAttendance(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()

	if _, err := repo.GetSettings(ctx, tenant, "usr_x"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("GetSettings inexistente: quer not_found, veio %v", err)
	}

	want := domainsettings.New("usr_1", tenant, "Ana", t0)
	want.QuickActions = []string{"plan", "class"}
	want.NotifyEvents = true
	want.NotifyGrades = true
	if err := repo.UpsertSettings(ctx, want); err != nil {
		t.Fatal(err)
	}
	got, err := repo.GetSettings(ctx, tenant, "usr_1")
	if err != nil || got.DisplayName != "Ana" || len(got.QuickActions) != 2 {
		t.Fatalf("GetSettings: %+v, err=%v", got, err)
	}

	session, err := attendance.New("att_1", tenant, "cls_1", "", "usr_1", "2026-07-30", nil, t0)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.UpsertAttendance(ctx, session); err != nil {
		t.Fatal(err)
	}

	session2, err := attendance.New("att_2", tenant, "cls_1", "", "usr_1", "2026-07-29", []attendance.Mark{
		{StudentID: "stu_1", Present: true},
	}, t0.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.UpsertAttendance(ctx, session2); err != nil {
		t.Fatal(err)
	}

	replaced, err := attendance.New("att_new", tenant, "cls_1", "", "usr_1", "2026-07-30", []attendance.Mark{
		{StudentID: "stu_1", Present: false},
	}, t0.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.UpsertAttendance(ctx, replaced); err != nil {
		t.Fatal(err)
	}

	items, err := repo.ListAttendance(ctx, tenant, "cls_1")
	if err != nil || len(items) != 2 {
		t.Fatalf("ListAttendance: len=%d, err=%v", len(items), err)
	}
	if items[0].Date != "2026-07-30" {
		t.Errorf("ordem desc por data: primeiro = %s", items[0].Date)
	}
	for _, it := range items {
		if it.Date == "2026-07-30" && it.ID != "att_1" {
			t.Errorf("Upsert deveria preservar ID att_1, veio %s", it.ID)
		}
	}
}

func bnccSampleSkills(n int) []bncc.Skill {
	skills := make([]bncc.Skill, 0, n)
	for i := 0; i < n; i++ {
		skills = append(skills, bncc.Skill{
			Code:          fmt.Sprintf("EF%05d", i),
			Stage:         "EF",
			Description:   fmt.Sprintf("Habilidade %d", i),
			SourcePage:    i + 1,
			Years:         "6",
			YearsLabel:    "6º ano",
			Component:     "MA",
			ComponentName: "Matemática",
			Area:          "CN",
			AreaName:      "Ciências",
			AgeGroup:      "11-12",
			Field:         "NUM",
			FieldName:     "Números",
		})
	}
	return skills
}

func TestSeedBNCC(t *testing.T) {
	if os.Getenv("MONGO_URI") == "" {
		t.Skip("MONGO_URI não definida")
	}

	repo := setup(t)
	ctx := context.Background()

	skills := bnccSampleSkills(3)
	n, err := repo.SeedBNCC(ctx, skills)
	if err != nil {
		t.Fatalf("SeedBNCC inicial: %v", err)
	}
	if n == 0 {
		t.Error("primeira seed deveria gravar documentos")
	}

	skip, err := repo.SeedBNCC(ctx, skills)
	if err != nil {
		t.Fatalf("SeedBNCC idempotente: %v", err)
	}
	if skip != 0 {
		t.Errorf("segunda seed com mesma quantidade: quer 0 upserted, veio %d", skip)
	}

	expanded := bnccSampleSkills(5)
	n2, err := repo.SeedBNCC(ctx, expanded)
	if err != nil {
		t.Fatalf("SeedBNCC expandido: %v", err)
	}
	if n2 == 0 {
		t.Error("seed expandido deveria upsertar novos documentos")
	}
}

func TestSeedBNCCBatching(t *testing.T) {
	if os.Getenv("MONGO_URI") == "" {
		t.Skip("MONGO_URI não definida")
	}

	repo := setup(t)
	ctx := context.Background()

	skills := bnccSampleSkills(600)
	n, err := repo.SeedBNCC(ctx, skills)
	if err != nil {
		t.Fatalf("SeedBNCC batch: %v", err)
	}
	if n == 0 {
		t.Error("seed em lote deveria gravar documentos")
	}
}

// MAT-S2: slides com notas voltam iguais do banco; material sem slides não
// grava o campo.
func TestMaterialSlidesRoundTrip(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()

	m := moduleMaterial(t, "mat_slides", "usr_ana")
	m.Slides = []material.Slide{
		{Title: "Abertura", Bullets: []string{"Tema", "Objetivo"}, Notes: "Pergunte o que sabem."},
		{Title: "Síntese", Bullets: []string{"Resumo"}},
	}
	if err := repo.InsertMaterial(ctx, m); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindMaterialByID(ctx, m.TenantID, m.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Slides) != 2 || got.Slides[0].Notes != "Pergunte o que sabem." || len(got.Slides[0].Bullets) != 2 || got.Slides[1].Notes != "" {
		t.Fatalf("slides = %+v", got.Slides)
	}

	plain := moduleMaterial(t, "mat_plain", "usr_ana")
	if err := repo.InsertMaterial(ctx, plain); err != nil {
		t.Fatal(err)
	}
	back, err := repo.FindMaterialByID(ctx, plain.TenantID, plain.ID)
	if err != nil {
		t.Fatal(err)
	}
	if back.Slides != nil {
		t.Fatalf("material sem slides voltou com %+v", back.Slides)
	}
}
