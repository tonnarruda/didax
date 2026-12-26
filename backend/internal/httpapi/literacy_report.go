package httpapi

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/pkg/xlsx"
)

// Relatório da Fluência Leitora (PRD FL-001 FL-013, FL-015).

type reportSummaryJSON struct {
	Students       int            `json:"students"`
	Readings       int            `json:"readings"`
	WCPM           *float64       `json:"words_per_minute"`
	Accuracy       *float64       `json:"accuracy"`
	Prosody        map[string]int `json:"prosody"`
	Compared       int            `json:"compared"`
	SameText       int            `json:"same_text"`
	OtherRule      int            `json:"other_rule"`
	WCPMChange     *float64       `json:"words_per_minute_change"`
	AccuracyChange *float64       `json:"accuracy_change"`
	ProsodyUp      int            `json:"prosody_up"`
	ProsodyDown    int            `json:"prosody_down"`
}

func toReportSummaryJSON(s lit.ReadingSummary) reportSummaryJSON {
	out := reportSummaryJSON{Students: s.Students, Readings: s.Readings, Prosody: s.Prosody, Compared: s.Compared, SameText: s.SameText, OtherRule: s.OtherRule,
		ProsodyUp: s.ProsodyUp, ProsodyDown: s.ProsodyDown}
	if s.Students > 0 {
		out.WCPM, out.Accuracy = &s.WCPM, &s.Accuracy
	}
	if s.Compared > 0 {
		out.WCPMChange, out.AccuracyChange = &s.WCPMChange, &s.AccuracyChange
	}
	return out
}

type reportReadingJSON struct {
	AttemptID string    `json:"attempt_id"`
	ReadAt    time.Time `json:"read_at"`
	Text      string    `json:"text"`
	WCPM      float64   `json:"words_per_minute"`
	Accuracy  float64   `json:"accuracy"`
	Prosody   string    `json:"prosody_label"`
}

func toReportReadingJSON(r lit.ReadingRecord) reportReadingJSON {
	return reportReadingJSON{AttemptID: r.AttemptID, ReadAt: r.ReadAt, Text: r.TextTitle, WCPM: r.Metrics.WCPM, Accuracy: r.Metrics.Accuracy, Prosody: r.Metrics.Prosody.Label}
}

type reportComparisonJSON struct {
	First     reportReadingJSON `json:"first"`
	Last      reportReadingJSON `json:"last"`
	SameText  bool              `json:"same_text"`
	OtherRule bool              `json:"other_rule"`
}

type reportStudentJSON struct {
	StudentID  string                `json:"student_id"`
	Name       string                `json:"name"`
	Readings   int                   `json:"readings"`
	Last       reportReadingJSON     `json:"last"`
	Comparison *reportComparisonJSON `json:"comparison"`
	Why        string                `json:"no_comparison,omitempty"`
}

type reportClassJSON struct {
	ID       string              `json:"id"`
	Name     string              `json:"name"`
	Grade    string              `json:"grade"`
	Missing  int                 `json:"missing"`
	Summary  reportSummaryJSON   `json:"summary"`
	Students []reportStudentJSON `json:"students,omitempty"` // só com uma turma escolhida
}

func reportFilter(r *http.Request) literacy.ReportFilter {
	q := r.URL.Query()
	return literacy.ReportFilter{ClassID: q.Get("class_id"), From: q.Get("from"), To: q.Get("to")}
}

func (s *Server) readingReport(w http.ResponseWriter, r *http.Request) {
	f := reportFilter(r)
	rep, err := s.literacy.ReadingReport(r.Context(), actorFrom(r.Context()), f)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	classes, grades := []reportClassJSON{}, []map[string]any{}
	for _, c := range rep.Classes {
		cj := reportClassJSON{ID: c.ID, Name: c.Name, Grade: c.Grade, Missing: c.Missing, Summary: toReportSummaryJSON(c.Summary)}
		if f.ClassID != "" {
			for _, st := range c.Students {
				sj := reportStudentJSON{StudentID: st.StudentID, Name: st.Name, Readings: len(st.Readings), Last: toReportReadingJSON(st.Last()), Why: string(st.Why)}
				if cmp := st.Comparison; cmp != nil {
					sj.Comparison = &reportComparisonJSON{First: toReportReadingJSON(cmp.First), Last: toReportReadingJSON(cmp.Last), SameText: cmp.SameText, OtherRule: cmp.OtherRule}
				}
				cj.Students = append(cj.Students, sj)
			}
		}
		classes = append(classes, cj)
	}
	for _, g := range rep.Grades {
		grades = append(grades, map[string]any{"label": g.Label, "classes": g.Classes, "summary": toReportSummaryJSON(g.Summary)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"class_id": f.ClassID, "from": rep.From.Format(time.DateOnly), "to": rep.To.Format(time.DateOnly), "classes": classes, "grades": grades})
}

// exportReadingReport baixa o relatório: format=csv tem uma linha por leitura;
// format=xlsx soma as abas de comparação, turmas e séries.
func (s *Server) exportReadingReport(w http.ResponseWriter, r *http.Request) {
	format := r.URL.Query().Get("format")
	if format != "csv" && format != "xlsx" {
		s.writeError(w, r, lessonplan.Invalid("formato inválido: use csv ou xlsx", lessonplan.FieldError{Field: "format", Reason: "invalid"}))
		return
	}
	rep, err := s.literacy.ExportReadingReport(r.Context(), actorFrom(r.Context()), reportFilter(r), map[string]string{"csv": "CSV", "xlsx": "Excel"}[format])
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	var buf bytes.Buffer
	ct := "text/csv; charset=utf-8"
	if format == "csv" {
		err = writeReportCSV(&buf, reportReadingRows(rep))
	} else {
		ct = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
		err = xlsx.Write(&buf, []xlsx.Sheet{{Name: "Leituras", Rows: reportReadingRows(rep)}, {Name: "Início e fim", Rows: reportComparisonRows(rep)},
			{Name: "Turmas", Rows: reportClassRows(rep)}, {Name: "Séries", Rows: reportGradeRows(rep)}})
	}
	if err != nil {
		s.writeError(w, r, lessonplan.Internal("falha ao montar a planilha", err))
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="fluencia-%s-a-%s.%s"`, rep.From.Format(time.DateOnly), rep.To.Format(time.DateOnly), format))
	_, _ = w.Write(buf.Bytes())
}

// writeReportCSV usa ";", BOM e vírgula decimal: o Excel em português abre direto.
func writeReportCSV(buf *bytes.Buffer, rows [][]any) error {
	buf.WriteString("\xEF\xBB\xBF")
	cw := csv.NewWriter(buf)
	cw.Comma = ';'
	comma := func(v float64) string { return strings.Replace(strconv.FormatFloat(v, 'f', 1, 64), ".", ",", 1) }
	for _, row := range rows {
		out := make([]string, len(row))
		for i, v := range row {
			switch x := v.(type) {
			case nil:
			case float64:
				out[i] = comma(x)
			case xlsx.Percent:
				out[i] = comma(float64(x)*100) + "%"
			case xlsx.Date:
				out[i] = time.Time(x).Format("02/01/2006")
			case string:
				out[i] = csvSafe(x)
			default:
				out[i] = fmt.Sprint(x)
			}
		}
		if err := cw.Write(out); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

var (
	difficultyLabel = map[string]string{"": "não informada", "facil": "fácil", "media": "média", "dificil": "difícil"}
	prosodyLabel    = map[string]string{"baixa": "baixa", "media": "média", "boa": "boa"}
	kindLabel       = map[lit.ReadingKind]string{lit.ReadingSimple: "leitura de texto", lit.ReadingTest: "teste de fluência"}
	whyLabel        = map[lit.NoComparison]string{lit.OnlyOneReading: "só uma leitura no período", lit.OtherTexts: "textos não equivalentes"}
)

func reportReadingRows(rep *literacy.ReadingReport) [][]any {
	rows := [][]any{{"Turma", "Série da turma", "Aluno", "Data da leitura", "Aprovada em", "Texto", "Série do texto", "Dificuldade", "Avaliação", "Palavras do texto", "Corretas", "Trocas", "Omissões", "Adições",
		"Precisão", "Palavras corretas por minuto", "Expressividade", "Compreensão", "Perfil de leitor", "Confiança da análise (0 a 100)", "Regra de medição", "Modelo"}}
	for _, c := range rep.Classes {
		for _, st := range c.Students {
			for _, r := range st.Readings {
				m := r.Metrics
				var comprehension, confidence any
				if r.Comprehension != nil {
					comprehension = xlsx.Percent(*r.Comprehension)
				}
				if m.Confidence != nil {
					confidence = m.Confidence.Score
				}
				rows = append(rows, []any{c.Name, c.Grade, r.StudentName, xlsx.Date(r.ReadAt.In(rep.From.Location())), xlsx.Date(r.PublishedAt.In(rep.From.Location())), r.TextTitle, r.TextGrade.Label(), difficultyLabel[r.Difficulty], kindLabel[r.Kind],
					m.TotalWords, m.Correct, m.Substitutions, m.Omissions, m.Insertions, xlsx.Percent(m.Accuracy), m.WCPM, prosodyLabel[m.Prosody.Label], comprehension, lit.ProfileLabels[r.Profile], confidence, r.Rule, r.Model})
			}
		}
	}
	return rows
}

func reportComparisonRows(rep *literacy.ReadingReport) [][]any {
	rows := [][]any{{"Turma", "Aluno", "Leituras no período", "Início", "Texto inicial", "Fim", "Texto final", "Palavras por minuto no início", "Palavras por minuto no fim", "Variação", "Precisão no início", "Precisão no fim",
		"Expressividade no início", "Expressividade no fim", "Observação"}}
	for _, c := range rep.Classes {
		for _, st := range c.Students {
			cmp := st.Comparison
			if cmp == nil {
				rows = append(rows, []any{c.Name, st.Name, len(st.Readings), nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, "Sem comparação: " + whyLabel[st.Why]})
				continue
			}
			var notes []string
			if cmp.SameText {
				notes = append(notes, "mesmo texto relido")
			}
			if cmp.OtherRule {
				notes = append(notes, "medidas por versões diferentes do sistema")
			}
			f, l, loc := cmp.First, cmp.Last, rep.From.Location()
			rows = append(rows, []any{c.Name, st.Name, len(st.Readings), xlsx.Date(f.ReadAt.In(loc)), f.TextTitle, xlsx.Date(l.ReadAt.In(loc)), l.TextTitle, f.Metrics.WCPM, l.Metrics.WCPM, cmp.WCPMChange(),
				xlsx.Percent(f.Metrics.Accuracy), xlsx.Percent(l.Metrics.Accuracy), prosodyLabel[f.Metrics.Prosody.Label], prosodyLabel[l.Metrics.Prosody.Label], strings.Join(notes, "; ")})
		}
	}
	return rows
}

var summaryHeader = []any{"Alunos com leitura", "Leituras", "Palavras por minuto (média)", "Precisão (média)", "Expressividade boa", "Expressividade média", "Expressividade baixa", "Alunos comparados", "Variação de palavras por minuto (média)",
	"Expressividade subiu", "Expressividade caiu"}

func summaryCells(s lit.ReadingSummary) []any {
	var wcpm, accuracy, change any
	if s.Students > 0 {
		wcpm, accuracy = s.WCPM, xlsx.Percent(s.Accuracy)
	}
	if s.Compared > 0 {
		change = s.WCPMChange
	}
	return []any{s.Students, s.Readings, wcpm, accuracy, s.Prosody["boa"], s.Prosody["media"], s.Prosody["baixa"], s.Compared, change, s.ProsodyUp, s.ProsodyDown}
}

func reportClassRows(rep *literacy.ReadingReport) [][]any {
	rows := [][]any{append([]any{"Turma", "Série", "Matriculados sem leitura"}, summaryHeader...)}
	for _, c := range rep.Classes {
		rows = append(rows, append([]any{c.Name, c.Grade, c.Missing}, summaryCells(c.Summary)...))
	}
	return rows
}

func reportGradeRows(rep *literacy.ReadingReport) [][]any {
	rows := [][]any{append([]any{"Série", "Turmas com leitura"}, summaryHeader...)}
	for _, g := range rep.Grades {
		rows = append(rows, append([]any{g.Label, g.Classes}, summaryCells(g.Summary)...))
	}
	return rows
}
