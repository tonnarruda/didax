package scan

import (
	"testing"
	"time"
)

func TestPageNeedsReviewWhenIllegibleOrUnknown(t *testing.T) {
	now := time.Now()
	page, err := NewPage("p1", "b1", "t1", "folha.png", now)
	if err != nil {
		t.Fatal(err)
	}
	page.Read(ReadResult{Readable: false, QRText: "didax:sheet:tok"}, now)
	if page.Status != StatusNeedsReview || page.Reason != ReasonIllegible {
		t.Fatalf("ilegível = %+v", page)
	}
	page.Read(ReadResult{Readable: true, QRText: ""}, now)
	if page.Status != StatusNeedsReview || page.Reason != ReasonUnidentified {
		t.Fatalf("sem aluno = %+v", page)
	}
}

func TestDuplicateAndDiscard(t *testing.T) {
	now := time.Now()
	page, err := NewPage("p1", "b1", "t1", "folha.png", now)
	if err != nil {
		t.Fatal(err)
	}
	page.MarkDuplicate(now)
	if page.Status != StatusDuplicate {
		t.Fatalf("duplicada = %s", page.Status)
	}
	page.Discard(now)
	if page.Status != StatusDiscarded {
		t.Fatalf("descartada = %s", page.Status)
	}
}
