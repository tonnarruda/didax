package httpapi

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestCreateRequestToInput(t *testing.T) {
	title := "Título"
	subject := "História"
	cr := createRequest{
		Info: infoRequest{Title: &title, Subject: &subject, DurationMinutes: intPtr(50)},
		Content: &contentRequest{
			Objectives:   &[]string{"obj"},
			Competencies: &[]refRequest{{Code: "EF09HI01", Description: "c"}},
			Skills:       &[]refRequest{{Code: "EF09HI02", Description: "s"}},
			Syllabus:     strPtr("prog"),
			Methodology:  strPtr("met"),
			Stages:       &[]stageRequest{{Name: "A", DurationMinutes: 10, Description: "d"}},
			Resources:    &[]string{"r"},
			Assessment:   &[]string{"a"},
			Activities:   &[]activityRequest{{Title: "At", Description: "d", DurationMinutes: 5}},
			Homework:     strPtr("hw"),
			Notes:        strPtr("n"),
		},
	}
	in := cr.toInput()
	if in.Info.Title != title || len(in.Content.Activities) != 1 {
		t.Fatalf("toInput = %+v", in)
	}
}

func TestUpdateRequestToInput(t *testing.T) {
	year := 2027
	ur := updateRequest{
		ExpectedVersion: 2,
		Year:            &year,
		Info:            &infoRequest{Title: strPtr("Novo")},
		Content: &contentRequest{
			Competencies: &[]refRequest{{Code: "X", Description: "Y"}},
			Activities:   &[]activityRequest{{Title: "L", Description: "d", DurationMinutes: 1}},
		},
	}
	in := ur.toInput()
	if in.ExpectedVersion != 2 || in.Patch.Year == nil || in.Patch.Content == nil {
		t.Fatalf("toInput = %+v", in)
	}
}

func TestGenerateRequestToWizard(t *testing.T) {
	w := (generateRequest{
		Subject: "M", Grade: "9", Theme: "F",
		Skills:      []refRequest{{Code: "EF09MA01", Description: "x"}},
		Attachments: []attachmentRequest{{Name: "a.pdf", URL: "http://x"}},
		Methodology: "sala_invertida", Language: "pt-BR", WebSearch: true,
	}).toWizard()
	if w.Theme != "F" || len(w.Attachments) != 1 || !w.WebSearch {
		t.Fatalf("wizard = %+v", w)
	}
}

func TestShareRequestToInput(t *testing.T) {
	in := (shareRequest{Target: "user", TargetID: "u1", Access: "view"}).toInput()
	if in.Target != lessonplan.ShareTargetUser || in.Access != lessonplan.ShareAccessView {
		t.Fatalf("share = %+v", in)
	}
}

func TestApplyInfoAndContentPatch(t *testing.T) {
	info := lessonplan.Info{}
	applyInfo(&info, infoRequest{
		Title: strPtr("T"), Subject: strPtr("História"), Grade: strPtr("9º"),
		ClassIDs: &[]string{"c1"}, DurationMinutes: intPtr(45),
	})
	if info.Title != "T" || info.DurationMinutes != 45 {
		t.Fatalf("applyInfo = %+v", info)
	}

	content := lessonplan.Content{}
	applyContent(&content, contentRequest{
		Objectives:   &[]string{"obj"},
		Competencies: &[]refRequest{{Code: "EF09HI01", Description: "c"}},
		Skills:       &[]refRequest{{Code: "EF09HI02", Description: "s"}},
		Syllabus:     strPtr("prog"),
		Methodology:  strPtr("met"),
		Stages:       &[]stageRequest{{Name: "A", DurationMinutes: 10, Description: "d"}},
		Resources:    &[]string{"r"},
		Assessment:   &[]string{"a"},
		Activities:   &[]activityRequest{{Title: "At", Description: "d", DurationMinutes: 5}},
		Homework:     strPtr("hw"),
		Notes:        strPtr("n"),
	})
	if len(content.Stages) != 1 || content.Homework != "hw" {
		t.Fatalf("applyContent = %+v", content)
	}

	patch := toContentPatch(contentRequest{
		Competencies: &[]refRequest{{Code: "X", Description: "Y"}},
		Skills:       &[]refRequest{{Code: "Z", Description: "W"}},
		Stages:       &[]stageRequest{{Name: "S", DurationMinutes: 5, Description: "d"}},
		Activities:   &[]activityRequest{{Title: "L", Description: "d", DurationMinutes: 1}},
	})
	if patch.Competencies == nil || patch.Stages == nil || patch.Activities == nil {
		t.Fatalf("toContentPatch = %+v", patch)
	}
}

func strPtr(s string) *string { return &s }
func intPtr(n int) *int       { return &n }
