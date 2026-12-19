package httpapi

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestPlanResponseHelpers(t *testing.T) {
	now := time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)
	p := &lessonplan.Plan{
		ID: "lp_1", TenantID: "t", OwnerID: "u", Status: lessonplan.StatusDraft,
		Origin: lessonplan.OriginManual, Version: 1, Year: 2026,
		Info: lessonplan.Info{Title: "T", Subject: "História", Grade: "9º", ClassIDs: []string{"c1"}, DurationMinutes: 50},
		Content: lessonplan.Content{
			Objectives: []string{"obj"},
			Stages:     []lessonplan.Stage{{Name: "S", DurationMinutes: 10, Description: "d"}},
			Activities: []lessonplan.Activity{{Title: "A", Description: "d", DurationMinutes: 5}},
		},
		Shares:    []lessonplan.Share{{ID: "sh_1", Target: lessonplan.ShareTargetUser, TargetID: "u2", Access: lessonplan.ShareAccessView, SharedBy: "u", CreatedAt: now}},
		CreatedAt: now, UpdatedAt: now,
	}
	resp := newPlanResponse(p)
	if resp.ID != "lp_1" || len(resp.Shares) != 1 {
		t.Fatalf("planResponse = %+v", resp)
	}
	content := newContentResponse(p.Content)
	if len(content.Activities) != 1 {
		t.Fatalf("contentResponse = %+v", content)
	}

	v := lessonplan.NewVersion("v1", p, 1, lessonplan.ReasonCreated, lessonplan.Actor{UserID: "u", Name: "N", Role: lessonplan.RoleProfessor}, now)
	vResp := newVersionResponse(v)
	if vResp.Number != 1 {
		t.Fatalf("versionResponse = %+v", vResp)
	}

	diff := plans.VersionDiff{Changes: []lessonplan.Change{{Field: "info.title", Before: "a", After: "b"}}}
	dResp := newDiffResponse(diff)
	if len(dResp.Changes) != 1 {
		t.Fatalf("diffResponse = %+v", dResp)
	}

	h, err := p.BuildHandoff(lessonplan.ActionGenerateSlides)
	if err != nil {
		t.Fatal(err)
	}
	hResp := newHandoffResponse(&h)
	if hResp.Module == "" {
		t.Fatalf("handoffResponse = %+v", hResp)
	}

	h2, err := p.BuildHandoff(lessonplan.ActionGenerateAssessment)
	if err != nil {
		t.Fatal(err)
	}
	h2.Seed.Competencies = []lessonplan.BNCCRef{{Code: "EF09HI01", Description: "Comp"}}
	h2.Seed.Skills = []lessonplan.BNCCRef{{Code: "EF09HI02", Description: "Skill"}}
	h2.Seed.Objectives = []string{"Obj"}
	h2.Seed.Outline = []string{"Intro"}
	hResp2 := newHandoffResponse(&h2)
	if len(hResp2.Seed.Competencies) != 1 || len(hResp2.Seed.Objectives) != 1 {
		t.Fatalf("handoffResponse completo = %+v", hResp2)
	}
}
