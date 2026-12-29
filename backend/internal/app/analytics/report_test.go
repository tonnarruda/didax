package analytics

import (
	"context"
	"slices"
	"strings"
	"testing"
)

func report(t *testing.T, f *fixture, kind string, q Query) *Report {
	t.Helper()
	r, err := f.svc.Report(context.Background(), director, kind, q)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func cells(r *Report, key string) []string {
	for _, row := range r.Rows {
		if row.Key == key {
			return row.Cells
		}
	}
	return nil
}

// F1-12: os seis relatórios saem do mesmo cálculo (fixture de service_test).
func TestSixReports(t *testing.T) {
	f := newFixture(t)
	if got := cells(report(t, f, ReportClass, Query{}), "cls_7a"); !slices.Equal(got, []string{"7º A", "3", "7,0", "1", "4", "7", "1"}) {
		t.Fatalf("turma 7º A = %v", got)
	}
	if got := cells(report(t, f, ReportSubject, Query{}), "Ciências"); !slices.Equal(got, []string{"Ciências", "3", "7,4", "1", "3", "5", "1"}) {
		t.Fatalf("Ciências = %v", got)
	}
	if got := cells(report(t, f, ReportTeacher, Query{}), "usr_beto"); got == nil || got[2] != "9,0" {
		t.Fatalf("Beto = %v", got)
	}
	st := report(t, f, ReportStudent, Query{})
	if got := cells(st, "s1"); !slices.Equal(got, []string{"Aluno s1", "7º A", "2", "5,8", "Abaixo de 6,0"}) {
		t.Fatalf("aluno s1 = %v", got)
	}
	// Relatório de um aluno: as avaliações dele, com o ID.
	one := report(t, f, ReportAssessment, Query{StudentID: "s1"})
	if len(one.Rows) != 3 || !strings.Contains(one.Subtitle, "Aluno Aluno s1") {
		t.Fatalf("avaliações do s1 = %d linhas, subtítulo %q", len(one.Rows), one.Subtitle)
	}
	if got := cells(one, "A3"); !slices.Equal(got, []string{"Avaliação A3", "A3", "Simulado", "Matemática", "7º A", "Não", "1", "2,0", "0"}) {
		t.Fatalf("A3 do s1 = %v", got)
	}
	evo := report(t, f, ReportEvolution, Query{})
	if len(evo.Rows) != 4 || evo.Rows[0].Cells[1] != "10,0" || evo.Rows[2].Cells[1] != "—" {
		t.Fatalf("evolução = %+v", evo.Rows)
	}
	if _, err := f.svc.Report(context.Background(), director, "inexistente", Query{}); err == nil {
		t.Fatal("relatório inexistente aceito")
	}
	empty := report(t, f, ReportClass, Query{Period: "2026-3"})
	if !empty.Empty || !strings.Contains(empty.Note, "Sem dados suficientes") {
		t.Fatalf("vazio = %v %q", empty.Empty, empty.Note)
	}
}

// pdfMatches diz se todas as células da tela aparecem no PDF, na ordem. A
// marca de amostra pequena, que na tela é uma etiqueta, no PDF é um asterisco no nome.
func pdfMatches(rep *Report, drawn []string) (bool, string) {
	i := 0
	for _, row := range rep.Rows {
		for _, c := range row.Cells {
			for i < len(drawn) && strings.TrimSuffix(drawn[i], smallMark) != c {
				i++
			}
			if i == len(drawn) {
				return false, c
			}
			i++
		}
	}
	return true, ""
}

// F1-13, aceite: os números do PDF são os da tela, para os mesmos filtros.
func TestReportPDFMatchesScreen(t *testing.T) {
	f := newFixture(t)
	for _, kind := range ReportKinds {
		rep := report(t, f, kind, Query{Period: "2026"})
		d := RenderReportPDF(rep)
		if ok, missing := pdfMatches(rep, d.Drawn()); !ok {
			t.Fatalf("%s: célula %q da tela não está no PDF", kind, missing)
		}
		if _, err := d.Bytes(); err != nil {
			t.Fatal(err)
		}
	}
	// Falsificação: um número diferente no PDF é pego.
	rep := report(t, f, ReportClass, Query{})
	d := RenderReportPDF(rep)
	rep.Rows[0].Cells[2] = "9,9"
	if ok, _ := pdfMatches(rep, d.Drawn()); ok {
		t.Fatal("a comparação não pegou a média trocada")
	}
	exp, err := f.svc.ReportPDF(context.Background(), director, ReportClass, Query{})
	if err != nil || exp.ContentType != "application/pdf" || !strings.HasPrefix(string(exp.Body), "%PDF") || exp.Filename != "relatorio-turma-2026-2.pdf" {
		t.Fatalf("export = %+v, %v", exp, err)
	}
}
