package analytics

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// F4-04: dois períodos lado a lado, do mais antigo para o mais novo, com a
// diferença e o destaque quando as quantidades de avaliações diferem.
//
// Fixture: 1º bimestre de 2026 só tem A7 (s1 10 na 7º A): média 10,0, 1
// avaliação. 2º bimestre: média 7,8 da escola (ver service_test), 5
// avaliações. Diferença = 7,8 − 10,0 = −2,2.
func TestComparePeriods(t *testing.T) {
	f := newFixture(t)
	r := report(t, f, ReportCompare, Query{}) // A = período atual (2026-2); B padrão = o anterior
	if r.Compare == nil || r.Compare.ID != "2026-1" || r.Period.ID != "2026-2" || !r.SameYear {
		t.Fatalf("períodos: A %+v B %+v mesmo ano %v", r.Period, r.Compare, r.SameYear)
	}
	if got := r.Columns[2].Label + " | " + r.Columns[3].Label; got != "Média · 1º bimestre | Média · 2º bimestre" {
		t.Fatalf("colunas do mais antigo para o mais novo: %s", got)
	}
	school := cells(r, "Escola|all")
	if strings.Join(school, ";") != "Escola;Todas as turmas do recorte;10,0;7,8;−2,2;0;1;1;5" {
		t.Fatalf("escola = %v", school)
	}
	if !rowAlert(r, "Escola|all") {
		t.Fatal("1 × 5 avaliações tem que ficar em destaque")
	}
	// Turma só do 2º bimestre (7º B): o 1º lado fica vazio, sem virar zero de média.
	if c := cells(r, "Turma|cls_7b"); strings.Join(c[2:5], ";") != "—;10,0;—" || c[7] != "0" || c[8] != "1" {
		t.Fatalf("7º B = %v", c)
	}
	if cells(r, "Série|7º ano") == nil || cells(r, "Disciplina|Ciências") == nil {
		t.Fatalf("faltam série ou disciplina: %+v", r.Rows)
	}
	if !strings.HasPrefix(r.Note, "Atenção: em ") {
		t.Fatalf("nota sem o aviso de quantidades diferentes: %s", r.Note)
	}
	// Ordem do pedido não importa: B mais novo que A dá a mesma tabela.
	r2 := report(t, f, ReportCompare, Query{Period: "2026-1", Compare: "2026-2"})
	if strings.Join(cells(r2, "Escola|all"), ";") != strings.Join(school, ";") {
		t.Fatalf("invertido = %v", cells(r2, "Escola|all"))
	}
	// Mesmas quantidades: sem destaque.
	same := report(t, f, ReportCompare, Query{Period: "2026-3", Compare: "2026-4"})
	// 3º e 4º bimestres não têm avaliação: as turmas ativas (7º A e 7º B)
	// não viram linha, e sobra só a da escola.
	if len(same.Rows) != 1 || same.Rows[0].Key != "Escola|all" {
		t.Fatalf("linhas vazias nos dois lados: %+v", same.Rows)
	}
	for _, row := range same.Rows {
		if row.Alert {
			t.Fatalf("0 × 0 avaliações em destaque: %+v", row)
		}
	}
}

// Entre anos letivos: sem linha nem filtro de turma (as turmas são outras).
func TestCompareYears(t *testing.T) {
	f := newFixture(t)
	r := report(t, f, ReportCompare, Query{Period: "2026"})
	if r.Compare == nil || r.Compare.ID != "2025" || r.SameYear {
		t.Fatalf("ano × ano padrão: %+v mesmo ano %v", r.Compare, r.SameYear)
	}
	for _, row := range r.Rows {
		if strings.HasPrefix(row.Key, "Turma|") {
			t.Fatalf("linha de turma entre anos: %+v", row)
		}
	}
	if len(r.Options.Classes) != 0 || !strings.Contains(r.Note, "Entre anos letivos") {
		t.Fatalf("filtro de turma ou nota: %+v / %s", r.Options.Classes, r.Note)
	}
	// Ano todo de 2026: s1 = (8·1 + 5·3 + 10·1) / 5 = 6,6; s2 = 6,25; s3 = 9;
	// s4 = 10 → (6,6 + 6,25 + 9 + 10) / 4 = 7,96 → 8,0. 2025 não tem nota.
	if c := cells(r, "Escola|all"); c[2] != "—" || c[3] != "8,0" || c[4] != "—" || c[8] != "6" {
		t.Fatalf("2025 sem nota × 2026 = %v", c)
	}
	if got := r.Columns[2].Label; got != "Média · Ano de 2025" {
		t.Fatalf("rótulo do ano: %s", got)
	}
}

func TestCompareRejects(t *testing.T) {
	f := newFixture(t)
	for name, q := range map[string]Query{
		"mesmo período":    {Period: "2026-2", Compare: "2026-2"},
		"período com ano":  {Period: "2026-2", Compare: "2025"},
		"período inválido": {Period: "2026-2", Compare: "abc"},
	} {
		_, err := f.svc.Report(context.Background(), director, ReportCompare, q)
		var e *lessonplan.Error
		if !errors.As(err, &e) || e.Code != lessonplan.CodeValidation {
			t.Errorf("%s: %v", name, err)
		}
	}
	// Turma entre anos: o filtro é ignorado, e a nota diz isso.
	x := report(t, f, ReportCompare, Query{Period: "2026", Compare: "2025", ClassID: "cls_7a"})
	if x.Filters.ClassID != "" || !strings.Contains(x.Note, "filtro de turma não vale") || cells(x, "Escola|all")[3] != "8,0" {
		t.Fatalf("turma entre anos: filtro %q, nota %s, escola %v", x.Filters.ClassID, x.Note, cells(x, "Escola|all"))
	}
	// Turma dentro do mesmo ano vale.
	if r := report(t, f, ReportCompare, Query{Period: "2026-2", Compare: "2026-1", ClassID: "cls_7a"}); cells(r, "Turma|cls_7a") == nil {
		t.Fatal("turma no mesmo ano")
	}
}

func rowAlert(r *Report, key string) bool {
	for _, row := range r.Rows {
		if row.Key == key {
			return row.Alert
		}
	}
	return false
}

// Achado no teste no navegador da F4-04: o PDF cortava os cabeçalhos
// ("Em atenção ·", "Avaliações · 3"), e não dava para saber de qual
// período era a coluna. Agora o cabeçalho quebra linha e sai inteiro.
func TestComparePDFHeadersWhole(t *testing.T) {
	f := newFixture(t)
	for _, q := range []Query{{Period: "2026-2", Compare: "2026-1"}, {Period: "2026", Compare: "2025"}} {
		rep := report(t, f, ReportCompare, q)
		d := RenderReportPDF(rep)
		drawn := strings.Join(d.Drawn(), " ")
		for _, c := range rep.Columns {
			if !strings.Contains(drawn, c.Label) {
				t.Fatalf("%v: cabeçalho %q não saiu inteiro no PDF", q, c.Label)
			}
		}
		if _, err := d.Bytes(); err != nil {
			t.Fatal(err)
		}
	}
}
