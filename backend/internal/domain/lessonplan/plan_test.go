package lessonplan

import (
	"testing"
	"time"
)

func TestNewRejectsEmptyTitle(t *testing.T) {
	_, err := New("p1", "t1", "u1", OriginManual, Info{Title: "  "}, Content{}, time.Now())
	if err == nil {
		t.Fatal("plano sem título deveria falhar")
	}
}

func TestLifecycleSubmitApproveAndTrash(t *testing.T) {
	now := time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)
	plan, err := New("p1", "t1", "u1", OriginManual, Info{Title: "Frações", Subject: "Matemática", Grade: "5º ano"}, Content{}, now)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Status != StatusDraft {
		t.Fatalf("status = %s", plan.Status)
	}
	if err := plan.Submit(now); err != nil {
		t.Fatal(err)
	}
	if !plan.AwaitingReview {
		t.Fatal("envio para aprovação")
	}
	if err := plan.Approve("coord", "pode publicar", now); err != nil {
		t.Fatal(err)
	}
	if plan.Status != StatusPublished || plan.AwaitingReview {
		t.Fatalf("depois de aprovar = %+v", plan)
	}
	if err := plan.Trash(now); err != nil {
		t.Fatal(err)
	}
	if plan.Status != StatusTrashed {
		t.Fatal("lixeira")
	}
	if err := plan.Restore(now); err != nil {
		t.Fatal(err)
	}
	if plan.Status != StatusPublished {
		t.Fatalf("restaurar = %s", plan.Status)
	}
}

func TestReturnKeepsDraft(t *testing.T) {
	now := time.Now()
	plan, err := New("p1", "t1", "u1", OriginManual, Info{Title: "Frações"}, Content{}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := plan.Submit(now); err != nil {
		t.Fatal(err)
	}
	if err := plan.Return("coord", "faltou objetivo", now); err != nil {
		t.Fatal(err)
	}
	if plan.Status != StatusDraft || plan.AwaitingReview || plan.ReviewComment != "faltou objetivo" {
		t.Fatalf("devolução = %+v", plan)
	}
}

func TestTeacherCannotApproveOwnPlan(t *testing.T) {
	plan, err := New("p1", "t1", "u1", OriginManual, Info{Title: "Frações"}, Content{}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	actor := Actor{TenantID: "t1", UserID: "u1", Role: RoleProfessor}
	if plan.Can(actor, CapApprove) {
		t.Fatal("professor não aprova o próprio plano")
	}
	if !plan.Can(actor, CapEdit) {
		t.Fatal("dono edita o rascunho")
	}
}
