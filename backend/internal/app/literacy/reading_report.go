package literacy

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

// Relatório e exportação da Fluência Leitora (PRD FL-001 FL-013, FL-015).

// maxReportDays limita o período de um relatório: dois anos letivos.
const maxReportDays = 731

var reportZone = func() *time.Location {
	if loc, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return loc
	}
	return time.FixedZone("BRT", -3*60*60)
}()

// ReportFilter é o pedido: datas AAAA-MM-DD, as duas incluídas, pelo dia em que
// o aluno leu. Vazias: do começo do ano até hoje. ClassID vazio são todas as
// turmas que a pessoa acompanha.
type ReportFilter struct{ ClassID, From, To string }

// ReportClass é uma turma do relatório.
type ReportClass struct {
	ID, Name, Grade string
	Enrolled        int
	Missing         int // matriculados sem leitura aprovada no período
	Summary         lit.ReadingSummary
	Students        []lit.StudentReadings
}

// ReportGrade consolida as turmas de uma série.
type ReportGrade struct {
	Label   string
	Classes int
	Summary lit.ReadingSummary
}

// ReadingReport é o relatório pronto.
type ReadingReport struct {
	From, To time.Time // To é o último dia, incluído
	Classes  []ReportClass
	Grades   []ReportGrade
}

func (s *Service) reportPeriod(f ReportFilter) (from, to time.Time, err error) {
	now := s.clock.Now().In(reportZone)
	from = time.Date(now.Year(), 1, 1, 0, 0, 0, 0, reportZone)
	to = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, reportZone)
	for _, d := range []struct {
		field, value string
		into         *time.Time
	}{{"from", f.From, &from}, {"to", f.To, &to}} {
		if d.value == "" {
			continue
		}
		if *d.into, err = time.ParseInLocation(time.DateOnly, d.value, reportZone); err != nil {
			return from, to, lessonplan.Invalid("Data inválida.", lessonplan.FieldError{Field: d.field, Reason: "invalid"})
		}
	}
	if to.Before(from) {
		return from, to, lessonplan.Invalid("O fim do período vem antes do início.", lessonplan.FieldError{Field: "to", Reason: "before_from"})
	}
	if to.Sub(from) > maxReportDays*24*time.Hour {
		return from, to, lessonplan.Invalid("Escolha um período de até dois anos.", lessonplan.FieldError{Field: "from", Reason: "too_long"})
	}
	return from, to, nil
}

// ReadingReport monta o relatório com as leituras aprovadas das turmas que a
// pessoa acompanha: o professor, as dele; a coordenação, as do recorte.
func (s *Service) ReadingReport(ctx context.Context, actor lessonplan.Actor, f ReportFilter) (*ReadingReport, error) {
	if err := s.readingReady(); err != nil {
		return nil, err
	}
	if err := canView(actor); err != nil {
		return nil, err
	}
	from, to, err := s.reportPeriod(f)
	if err != nil {
		return nil, err
	}
	all, err := s.classes.ListClasses(ctx, actor.TenantID, "")
	if err != nil {
		return nil, err
	}
	var classes []*classroom.Class
	var ids []string
	for _, c := range all {
		if (f.ClassID == "" || c.ID == f.ClassID) && s.canSeeClass(actor, c) == nil {
			classes, ids = append(classes, c), append(ids, c.ID)
		}
	}
	if f.ClassID != "" && len(classes) == 0 {
		return nil, lessonplan.NotFound("turma não encontrada")
	}
	records, err := s.reportRecords(ctx, actor.TenantID, ids, from, to.AddDate(0, 0, 1))
	if err != nil {
		return nil, err
	}
	out := &ReadingReport{From: from, To: to, Classes: []ReportClass{}, Grades: []ReportGrade{}}
	byGrade := map[string][]lit.ReadingRecord{}
	count := map[string]int{}
	for _, c := range classes {
		list := records[c.ID]
		if len(list) == 0 && f.ClassID == "" && c.Status.Effective() != classroom.StatusActive {
			continue // turma encerrada só aparece se leu no período
		}
		rc := ReportClass{ID: c.ID, Name: c.Name, Grade: c.Grade, Enrolled: len(c.Students), Students: lit.GroupByStudent(list)}
		rc.Summary = lit.SummarizeReadings(rc.Students)
		for _, st := range c.Students {
			if !slices.ContainsFunc(rc.Students, func(r lit.StudentReadings) bool { return r.StudentID == st.ID }) {
				rc.Missing++
			}
		}
		out.Classes = append(out.Classes, rc)
		if len(list) > 0 {
			byGrade[c.Grade] = append(byGrade[c.Grade], list...)
			count[c.Grade]++
		}
	}
	for label, list := range byGrade {
		out.Grades = append(out.Grades, ReportGrade{Label: label, Classes: count[label], Summary: lit.SummarizeReadings(lit.GroupByStudent(list))})
	}
	order := func(a, b string) int {
		ga, _ := lit.ParseGrade(a)
		gb, _ := lit.ParseGrade(b)
		return cmp.Or(cmp.Compare(ga.Index(), gb.Index()), cmp.Compare(a, b))
	}
	slices.SortFunc(out.Grades, func(a, b ReportGrade) int { return order(a.Label, b.Label) })
	slices.SortFunc(out.Classes, func(a, b ReportClass) int {
		return cmp.Or(order(a.Grade, b.Grade), cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	})
	return out, nil
}

func (s *Service) reportRecords(ctx context.Context, tenantID string, classIDs []string, from, to time.Time) (map[string][]lit.ReadingRecord, error) {
	attempts, err := s.reading.ListReadingResults(ctx, tenantID, classIDs, from, to)
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, t := range attempts {
		ids = append(ids, t.ActivityID)
	}
	slices.Sort(ids)
	activities, err := s.reading.FindReadingActivities(ctx, tenantID, slices.Compact(ids))
	if err != nil {
		return nil, err
	}
	byID := map[string]*lit.ReadingActivity{}
	for _, a := range activities {
		byID[a.ID] = a
	}
	out := map[string][]lit.ReadingRecord{}
	for _, t := range attempts {
		a := byID[t.ActivityID]
		if a == nil {
			continue
		}
		if r, ok := lit.NewReadingRecord(t, a); ok {
			out[t.ClassID] = append(out[t.ClassID], r)
		}
	}
	return out, nil
}

// ExportReadingReport é o relatório para planilha. A saída de dados de alunos
// fica no histórico da escola.
func (s *Service) ExportReadingReport(ctx context.Context, actor lessonplan.Actor, f ReportFilter, format string) (*ReadingReport, error) {
	r, err := s.ReadingReport(ctx, actor, f)
	if err != nil || s.audit == nil {
		return r, err
	}
	ids, readings := []string{}, 0
	for _, c := range r.Classes {
		ids = append(ids, c.ID)
		readings += c.Summary.Readings
	}
	s.audit.Record(ctx, actor, audit.Entry{Action: audit.ReadingExport, ClassIDs: ids, Target: "reading_report",
		TargetLabel: fmt.Sprintf("Fluência Leitora de %s a %s", r.From.Format("02/01/2006"), r.To.Format("02/01/2006")), Origin: audit.OriginApp,
		Changes: []audit.Change{{Field: "Leituras exportadas", After: fmt.Sprintf("%d em %s", readings, format)}}})
	return r, nil
}
