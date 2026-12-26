package httpapi

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/literacy"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

func TestReadingReportSheets(t *testing.T) {
	brt := time.FixedZone("BRT", -3*60*60)
	at := time.Date(2026, 3, 2, 1, 0, 0, 0, time.UTC) // 1º de março na escola
	r := lit.ReadingRecord{AttemptID: "1", StudentID: "a", StudentName: "=SOMA(A1); Ana", ReadAt: at, PublishedAt: at, TextTitle: "A pipa", TextGrade: "EF2", Kind: lit.ReadingSimple,
		Metrics: lit.ReadingMetrics{TotalWords: 18, Correct: 17, WCPM: 61.25, Accuracy: 0.944, Prosody: lit.ProsodyEstimate{Label: "media"}}}
	students := lit.GroupByStudent([]lit.ReadingRecord{r})
	rep := &literacy.ReadingReport{From: time.Date(2026, 1, 1, 0, 0, 0, 0, brt), Classes: []literacy.ReportClass{{Name: "2º A", Grade: "2º ano", Students: students, Summary: lit.SummarizeReadings(students)}, {Name: "2º B"}}}
	var b bytes.Buffer
	if err := writeReportCSV(&b, reportReadingRows(rep)); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(b.String()), "\n")
	if len(lines) != 2 || !strings.HasPrefix(b.String(), "\xEF\xBB\xBF") {
		t.Fatalf("csv = %q", b.String())
	}
	want := `2º A;2º ano;"'=SOMA(A1); Ana";01/03/2026;01/03/2026;A pipa;2º ano;não informada;leitura de texto;18;17;0;0;0;94,4%;61,2;média;;;;;`
	if lines[1] != want {
		t.Errorf("linha =\n%s\nquer\n%s", lines[1], want)
	}
	for name, rows := range map[string][][]any{"leituras": reportReadingRows(rep), "comparação": reportComparisonRows(rep), "turmas": reportClassRows(rep), "séries": reportGradeRows(rep)} {
		for i, row := range rows {
			if len(row) != len(rows[0]) {
				t.Errorf("%s: linha %d com %d colunas, cabeçalho com %d", name, i, len(row), len(rows[0]))
			}
		}
	}
	if rows := reportClassRows(rep); rows[2][5] != nil || rows[2][6] != nil {
		t.Errorf("turma sem leitura aparece com média: %v", rows[2])
	}
}
