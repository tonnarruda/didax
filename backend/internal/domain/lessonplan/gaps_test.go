package lessonplan

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestTransformedValidate(t *testing.T) {
	valid := Transformed{Content: Content{
		Stages: []Stage{{Name: "Abertura", DurationMinutes: 10, Description: "x"}},
	}}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid: %v", err)
	}
	if err := (Transformed{Content: Content{Stages: []Stage{{Name: ""}}}}).Validate(); CodeOf(err) != CodeValidation {
		t.Fatalf("invalid: %v", err)
	}
}

func TestTotalDuration(t *testing.T) {
	c := Content{Stages: []Stage{
		{Name: "A", DurationMinutes: 20},
		{Name: "B", DurationMinutes: 30},
	}}
	if got := c.TotalDuration(); got != 50 {
		t.Fatalf("TotalDuration = %d, quer 50", got)
	}
	if (Content{}).TotalDuration() != 0 {
		t.Fatal("vazio deveria ser 0")
	}
}

func TestSetFavoriteAndApplySnapshot(t *testing.T) {
	p := draft()
	p.SetFavorite(true, t0)
	if !p.Favorite {
		t.Fatal("favorite não aplicado")
	}
	snap := p.Snapshot()
	snap.Info.Title = "Novo título"
	p.ApplySnapshot(snap, t0.Add(time.Hour))
	if p.Info.Title != "Novo título" {
		t.Fatalf("title = %q", p.Info.Title)
	}
}

func TestApplyContentSuccess(t *testing.T) {
	p := draft()
	c := Content{
		Objectives: []string{"Obj"},
		Stages:     []Stage{{Name: "Etapa", DurationMinutes: 10, Description: "Desc"}},
	}
	if err := p.ApplyContent(c, t0); err != nil {
		t.Fatal(err)
	}
	if len(p.Content.Objectives) != 1 {
		t.Fatal("conteúdo não aplicado")
	}
}

func TestEnsurePurgeable(t *testing.T) {
	p := draft()
	if err := p.EnsurePurgeable(); CodeOf(err) != CodeConflict {
		t.Fatalf("ativo: %v", err)
	}
	_ = p.Trash(t0, ttl)
	if err := p.EnsurePurgeable(); err != nil {
		t.Fatalf("trashed: %v", err)
	}
}

func TestApplyAllContentFields(t *testing.T) {
	p := draft()
	obj := []string{"obj"}
	comp := []BNCCRef{{Code: "EF09MA01", Description: "c"}}
	skills := []BNCCRef{{Code: "EF09MA02", Description: "s"}}
	syll := "programa"
	method := "metodologia"
	stages := []Stage{{Name: "S", DurationMinutes: 10, Description: "d"}}
	resources := []string{"r"}
	assessment := []string{"a"}
	activities := []Activity{{Title: "At", Description: "d", DurationMinutes: 5}}
	homework := "tarefa"
	notes := "notas"
	year := 2027
	fav := true

	versioned, err := p.Apply(Patch{
		Info: &InfoPatch{
			Title:           strPtr("Novo"),
			Subject:         strPtr("Mat"),
			Grade:           strPtr("5º"),
			ClassIDs:        &[]string{"cls_1"},
			DurationMinutes: intPtr(80),
		},
		Content: &ContentPatch{
			Objectives:   &obj,
			Competencies: &comp,
			Skills:       &skills,
			Syllabus:     &syll,
			Methodology:  &method,
			Stages:       &stages,
			Resources:    &resources,
			Assessment:   &assessment,
			Activities:   &activities,
			Homework:     &homework,
			Notes:        &notes,
		},
		Year:     &year,
		Favorite: &fav,
	}, t0)
	if err != nil || !versioned {
		t.Fatalf("Apply: versioned=%v err=%v", versioned, err)
	}
	if p.Info.Title != "Novo" || p.Year != 2027 || !p.Favorite {
		t.Fatalf("patch incompleto: %+v", p.Info)
	}
}

func TestApplyEmptyPatch(t *testing.T) {
	p := draft()
	versioned, err := p.Apply(Patch{}, t0)
	if err != nil || versioned {
		t.Fatalf("empty patch: versioned=%v err=%v", versioned, err)
	}
}

func TestDuplicateCopiesWizard(t *testing.T) {
	src := draft()
	src.WizardInput = &WizardInput{Theme: "Frações", Subject: "Mat", Grade: "9º"}
	src.Content.Syllabus = "conteúdo"
	dup := src.Duplicate("lp_2", professor("usr_ana"), t0)
	if dup.WizardInput == nil || dup.WizardInput.Theme != "Frações" {
		t.Fatalf("wizard = %+v", dup.WizardInput)
	}
	if dup.Origin != OriginDuplicate || dup.SourcePlanID != src.ID {
		t.Fatalf("origem = %q source = %q", dup.Origin, dup.SourcePlanID)
	}
}

func TestRemoveShare(t *testing.T) {
	p := draft()
	share := Share{ID: "sh_1", Target: ShareTargetUser, TargetID: "usr_b", Access: ShareAccessView, SharedBy: "usr_ana"}
	if err := p.AddShare(share, t0); err != nil {
		t.Fatal(err)
	}
	if err := p.RemoveShare(share.ID, t0); err != nil {
		t.Fatal(err)
	}
	if len(p.Shares) != 0 {
		t.Fatal("share deveria ter sido removido")
	}
	if err := p.RemoveShare("missing", t0); CodeOf(err) != CodeNotFound {
		t.Fatalf("remove missing: %v", err)
	}
}

func TestVersionSnapshot(t *testing.T) {
	p := draft()
	v := NewVersion("v_1", p, 1, ReasonCreated, professor("usr_ana"), t0)
	snap := v.Snapshot()
	if snap.Content.Methodology != p.Content.Methodology {
		t.Fatal("snapshot não copiou conteúdo")
	}
}

func TestWizardSuggestedTitleAndAttachments(t *testing.T) {
	if (WizardInput{}).SuggestedTitle() != "Plano de aula" {
		t.Fatal("título padrão")
	}
	w := WizardInput{Theme: "Geometria", Attachments: []Attachment{{Name: "a.pdf"}, {Name: "b.pdf"}}}
	if w.SuggestedTitle() != "Geometria" {
		t.Fatal("título do tema")
	}
	names := w.AttachmentNames()
	if len(names) != 2 || names[0] != "a.pdf" {
		t.Fatalf("names = %v", names)
	}
	if (WizardInput{}).AttachmentNames() != nil {
		t.Fatal("sem anexos deveria ser nil")
	}
}

func TestWizardNormalizeDedupesSkills(t *testing.T) {
	w := WizardInput{
		Subject: "M", Grade: "9", Theme: "T",
		Skills: []BNCCRef{
			{Code: " EF01 ", Description: "A"},
			{Code: "ef01", Description: "A"},
		},
	}.Normalize()
	if len(w.Skills) != 1 || w.Skills[0].Code != "EF01" {
		t.Fatalf("skills = %+v", w.Skills)
	}
}

func TestDomainErrorsHelpers(t *testing.T) {
	vc := VersionConflict(1, 2)
	if vc.Code != CodeVersionConflict || !strings.Contains(vc.Error(), "versão") {
		t.Fatalf("VersionConflict: %v", vc)
	}
	if vc.Unwrap() != nil {
		t.Fatal("unwrap deveria ser nil")
	}
	cause := errors.New("root")
	internal := Internal("falha", cause)
	if internal.Error() == "" || internal.Unwrap() != cause {
		t.Fatalf("Internal: %v", internal)
	}
	unsupported := UnsupportedExportFormat("pdf")
	if unsupported.Code != CodeUnsupportedExportFormat {
		t.Fatalf("UnsupportedExportFormat: %v", unsupported)
	}
	if CodeOf(errors.New("generic")) != CodeInternal {
		t.Fatal("CodeOf genérico")
	}
}

func TestAuthorizeCapabilityLabels(t *testing.T) {
	p := draft()
	bruno := professor("usr_bruno")
	for _, c := range []Capability{
		CapView, CapEdit, CapPublish, CapApprove, CapArchive,
		CapDelete, CapDuplicate, CapShare, CapExport,
	} {
		if err := p.Authorize(bruno, c); CodeOf(err) != CodeNotFound {
			t.Fatalf("%s: quer not_found, veio %v", c, err)
		}
	}
	share := Share{ID: "sh_1", Target: ShareTargetUser, TargetID: bruno.UserID, Access: ShareAccessView, SharedBy: "usr_ana"}
	if err := p.AddShare(share, t0); err != nil {
		t.Fatal(err)
	}
	if err := p.Authorize(bruno, CapEdit); CodeOf(err) != CodeForbidden {
		t.Fatalf("view não edita: %v", err)
	}
}

func TestDiffSnapshotsHomeworkAndNotes(t *testing.T) {
	from := Snapshot{Content: Content{Homework: "A", Notes: "N1"}}
	to := Snapshot{Content: Content{Homework: "B", Notes: "N2"}}
	got := map[string]bool{}
	for _, c := range DiffSnapshots(from, to) {
		got[c.Field] = true
	}
	if !got["content.homework"] || !got["content.notes"] {
		t.Fatalf("diff = %v", got)
	}
}

func TestContentStageDurationTooLarge(t *testing.T) {
	err := (Content{Stages: []Stage{{Name: "A", DurationMinutes: maxDurationMinute + 1}}}).Validate()
	if CodeOf(err) != CodeValidation {
		t.Fatalf("stage too large: %v", err)
	}
}

func TestQueryEncodeRoundTrip(t *testing.T) {
	c := Cursor{UpdatedAt: t0, ID: "lp_1"}
	enc := c.Encode()
	if enc == "" {
		t.Fatal("Encode vazio")
	}
	dec, err := DecodeCursor(enc)
	if err != nil || dec.ID != c.ID {
		t.Fatalf("Decode: %+v, %v", dec, err)
	}
}

func strPtr(s string) *string { return &s }
func intPtr(n int) *int       { return &n }
