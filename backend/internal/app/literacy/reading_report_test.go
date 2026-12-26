package literacy

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

type fullRecorder struct{ entries []audit.Entry }

func (r *fullRecorder) Record(_ context.Context, _ lessonplan.Actor, e audit.Entry) {
	r.entries = append(r.entries, e)
}

func TestReadingReport(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	rec := &fullRecorder{}
	f.s.audit = rec
	at := measuredReading(t, f, "Tito ganhou uma pipa azul do avô.")
	find := func(a lessonplan.Actor, fl ReportFilter) *ReportClass {
		t.Helper()
		r, err := f.s.ReadingReport(ctx, a, fl)
		if err != nil {
			t.Fatal(err)
		}
		for i := range r.Classes {
			if r.Classes[i].ID == "cls_2a" {
				return &r.Classes[i]
			}
		}
		return nil
	}
	if c := find(prof, ReportFilter{}); c == nil || c.Summary.Readings != 0 || c.Missing != 1 {
		t.Fatalf("leitura não aprovada entrou: %+v", c)
	}
	if _, err := f.s.PublishReading(ctx, prof, at.ID); err != nil {
		t.Fatal(err)
	}
	if c := find(prof, ReportFilter{}); c.Summary.Students != 1 || c.Missing != 0 || c.Students[0].Why != lit.OnlyOneReading {
		t.Fatalf("aprovada = %+v", c)
	}
	f.clock.Advance(20 * 24 * time.Hour)
	second := measuredReading(t, f, "Tito ganhou uma pipa azul do avô. No domingo os dois foram")
	if _, err := f.s.PublishReading(ctx, prof, second.ID); err != nil {
		t.Fatal(err)
	}
	c := find(prof, ReportFilter{ClassID: "cls_2a"})
	if cmp := c.Students[0].Comparison; cmp == nil || !cmp.SameText || cmp.First.AttemptID != at.ID || cmp.Last.AttemptID != second.ID || c.Summary.Compared != 1 {
		t.Fatalf("início e fim = %+v", c.Students[0])
	}
	// O período inclui os dois dias das pontas, no fuso da escola.
	day := func(x *lit.ReadingAttempt) string { return x.SubmittedAt.In(reportZone).Format(time.DateOnly) }
	if c := find(prof, ReportFilter{From: day(at), To: day(at)}); c.Summary.Readings != 1 {
		t.Errorf("só o primeiro dia = %+v", c.Summary)
	}
	r, _ := f.s.ReadingReport(ctx, coord, ReportFilter{})
	if len(r.Grades) != 1 || r.Grades[0].Label != "2º ano" || r.Grades[0].Summary.Readings != 2 {
		t.Errorf("séries = %+v", r.Grades)
	}

	scoped := coord
	scoped.Scope = &lessonplan.ViewScope{Classes: map[string]bool{"cls_7b": true}}
	for name, a := range map[string]lessonplan.Actor{"outro professor": prof2, "coordenação de outra turma": scoped} {
		if c := find(a, ReportFilter{}); c != nil {
			t.Errorf("%s vê a turma", name)
		}
		if _, err := f.s.ReadingReport(ctx, a, ReportFilter{ClassID: "cls_2a"}); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
			t.Errorf("%s abre a turma = %v", name, err)
		}
	}
	if _, err := f.s.ReadingReport(ctx, student("al6"), ReportFilter{}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Errorf("aluno = %v", err)
	}
	for _, bad := range []ReportFilter{{From: "ontem"}, {From: "2026-05-02", To: "2026-05-01"}, {From: "2020-01-01", To: "2026-01-01"}} {
		if _, err := f.s.ReadingReport(ctx, prof, bad); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Errorf("%+v = %v", bad, err)
		}
	}
	n := len(rec.entries)
	if _, err := f.s.ExportReadingReport(ctx, prof, ReportFilter{ClassID: "cls_2a"}, "CSV"); err != nil {
		t.Fatal(err)
	}
	if e := rec.entries[len(rec.entries)-1]; len(rec.entries) != n+1 || e.Action != audit.ReadingExport || len(e.ClassIDs) != 1 || e.Changes[0].After != "2 em CSV" {
		t.Errorf("histórico = %+v", e)
	}
}
