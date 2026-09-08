package blobkey_test

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/blobkey"
)

func TestSafeAcceptsRelativeKey(t *testing.T) {
	got, err := blobkey.Safe("sch_a/scan_1.jpg")
	if err != nil || got != "sch_a/scan_1.jpg" {
		t.Fatalf("Safe = %q, %v", got, err)
	}
}

func TestSafeRejectsTraversalAndAbsolute(t *testing.T) {
	cases := []string{
		"..",
		"../etc/passwd",
		"a/../../etc/passwd",
		"/etc/passwd",
		"",
		"   ",
	}
	for _, in := range cases {
		_, err := blobkey.Safe(in)
		if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Errorf("Safe(%q) = %v, quer validation", in, err)
		}
	}
}
