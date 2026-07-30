package lessonplan

import (
	"strings"
	"testing"
)

func TestInfoValidateLimits(t *testing.T) {
	ok := Info{Title: "Aula", DurationMinutes: 50}
	if err := ok.Validate(); err != nil {
		t.Fatalf("válido: %v", err)
	}
	cases := []Info{
		{Title: "", DurationMinutes: 0},
		{Title: strings.Repeat("a", maxTitleLen+1)},
		{Title: "Ok", DurationMinutes: -1},
		{Title: "Ok", DurationMinutes: maxDurationMinute + 1},
		{Title: "Ok", ClassIDs: []string{""}},
	}
	for i, info := range cases {
		if err := info.Validate(); CodeOf(err) != CodeValidation {
			t.Fatalf("case %d: %v", i, err)
		}
	}
	tooMany := make([]string, maxClassIDs+1)
	for i := range tooMany {
		tooMany[i] = "c"
	}
	if err := (Info{Title: "Ok", ClassIDs: tooMany}).Validate(); CodeOf(err) != CodeValidation {
		t.Fatalf("too many class ids: %v", err)
	}
}

func TestContentValidateStagesAndLists(t *testing.T) {
	if err := (Content{}).Validate(); err != nil {
		t.Fatalf("vazio deveria ser válido: %v", err)
	}
	if err := (Content{Stages: []Stage{{Name: "", DurationMinutes: 10}}}).Validate(); CodeOf(err) != CodeValidation {
		t.Fatal("stage sem nome")
	}
	if err := (Content{Stages: []Stage{{Name: "A", DurationMinutes: -1}}}).Validate(); CodeOf(err) != CodeValidation {
		t.Fatal("stage duração negativa")
	}
	stages := make([]Stage, maxStages+1)
	for i := range stages {
		stages[i] = Stage{Name: "S"}
	}
	if err := (Content{Stages: stages}).Validate(); CodeOf(err) != CodeValidation {
		t.Fatal("too many stages")
	}
	objs := make([]string, maxListItems+1)
	for i := range objs {
		objs[i] = "o"
	}
	if err := (Content{Objectives: objs}).Validate(); CodeOf(err) != CodeValidation {
		t.Fatal("too many objectives")
	}
	if err := (Content{Competencies: []BNCCRef{{Code: "", Description: "x"}}}).Validate(); CodeOf(err) != CodeValidation {
		t.Fatal("BNCC code blank")
	}
}
