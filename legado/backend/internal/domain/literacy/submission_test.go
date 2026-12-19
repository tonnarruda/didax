package literacy

import (
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestWordCount(t *testing.T) {
	cases := map[string]int{"": 0, "  ": 0, "Era uma vez": 3, "guarda-chuva d'água, 2026!": 3, "linha\n\noutra": 2}
	for in, want := range cases {
		if got := WordCount(in); got != want {
			t.Errorf("WordCount(%q) = %d, quer %d", in, got, want)
		}
	}
}

func TestSubmissionDraftSubmitRewrite(t *testing.T) {
	now := time.Now()
	s := NewSubmission("sub1", "sch", "act", "al1", "Ana", "c1", now)
	if err := s.SaveDraft("curto", 0, now); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveDraft("outra aba", 0, now); lessonplan.CodeOf(err) != lessonplan.CodeVersionConflict {
		t.Fatalf("salvamento concorrente = %v", err)
	}
	if _, err := s.Submit("v1", false, now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("enviar com menos de 20 palavras = %v", err)
	}
	long := strings.Repeat("palavra ", 25)
	_ = s.SaveDraft(long, 1, now)
	v, err := s.Submit("v1", true, now)
	if err != nil || v.Number != 1 || v.Source != SourceDigital || v.WordCount != 25 || !s.Late || s.Status != SubmissionSubmitted {
		t.Fatalf("envio = %+v %v", v, err)
	}
	if err := s.SaveDraft("mexer depois", s.DraftVersion, now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("editar depois de enviar = %v", err)
	}
	if err := s.StartRewrite(v.Content, 1, now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("reescrever antes da correção = %v", err)
	}
	s.MarkStatus(SubmissionCompleted, "", now)
	if err := s.StartRewrite(v.Content, 1, now); err != nil || !s.Rewriting || s.DraftContent != v.Content {
		t.Fatalf("abrir reescrita = %v", err)
	}
	v2, err := s.Submit("v2", false, now)
	if err != nil || v2.Number != 2 || v2.Source != SourceRewrite || s.RewriteCount != 1 || s.CurrentVersionID != "v2" {
		t.Fatalf("reescrita = %+v %v", v2, err)
	}
	s.MarkStatus(SubmissionCompleted, "", now)
	if err := s.StartRewrite(v2.Content, 1, now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("passar do limite de reescritas = %v", err)
	}
}
