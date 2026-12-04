package gradebook

import (
	"context"
	"sort"
	"strings"

	domain "github.com/tonnarruda/didax/backend/internal/domain/gradebook"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
)

// Situações do resultado anual (BL-10). O sistema não reprova: aponta.
const (
	SituationApproved   = "aprovado"
	SituationBelowGrade = "abaixo_da_media"
	SituationLowAtt     = "frequencia_insuficiente"
	SituationBoth       = "abaixo_da_media_e_frequencia"
	SituationNoData     = "sem_dados"
)

// ReportItem é uma avaliação dentro da nota fechada.
type ReportItem struct {
	Title  string   `json:"title"`
	Kind   string   `json:"kind"`
	Counts bool     `json:"counts_for_grade"`
	Weight float64  `json:"weight"`
	Score  *float64 `json:"score"`
}

// ReportCell é a nota de uma disciplina num período.
type ReportCell struct {
	PeriodID string `json:"period_id"`
	// Status "closed" traz a nota; "open" é "em andamento", sem nota (princípio 3).
	Status     domain.Status `json:"status"`
	Average    *float64      `json:"average"`
	Attendance *float64      `json:"attendance"`
	Present    int           `json:"present"`
	Sessions   int           `json:"sessions"`
	ClosedAt   string        `json:"closed_at,omitempty"`
	Items      []ReportItem  `json:"items"`
}

// ReportAnnual é o resultado do ano na disciplina.
type ReportAnnual struct {
	// Complete só com todos os períodos fechados.
	Complete   bool     `json:"complete"`
	Average    *float64 `json:"average"`
	Attendance *float64 `json:"attendance"`
	Situation  string   `json:"situation"`
}

// ReportSubject é uma linha do boletim.
type ReportSubject struct {
	ClassID   string       `json:"class_id"`
	ClassName string       `json:"class_name"`
	Subject   string       `json:"subject"`
	Cells     []ReportCell `json:"cells"`
	Annual    ReportAnnual `json:"annual"`
}

// ReportCard é o boletim do aluno.
type ReportCard struct {
	Year          int             `json:"year"`
	StudentName   string          `json:"student_name"`
	Periods       []PeriodInfo    `json:"periods"`
	MinGrade      float64         `json:"min_grade"`
	MinAttendance float64         `json:"min_attendance"`
	Subjects      []ReportSubject `json:"subjects"`
}

// StudentReport monta o boletim do próprio aluno (BL-09, BL-10, BL-11). O
// aluno vem da sessão, nunca da requisição.
func (s *Service) StudentReport(ctx context.Context, actor lessonplan.Actor, year int) (*ReportCard, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !lessonplan.IsStudent(actor) {
		return nil, lessonplan.Forbidden("o boletim é do aluno")
	}
	tm, err := s.terms.Get(ctx, actor, year)
	if err != nil {
		return nil, err
	}
	out := &ReportCard{Year: tm.Year, StudentName: actor.Name, MinGrade: tm.MinGrade, MinAttendance: tm.MinAttendance,
		Periods: []PeriodInfo{}, Subjects: []ReportSubject{}}
	for _, p := range tm.Periods {
		out.Periods = append(out.Periods, PeriodInfo{ID: p.ID, Name: p.Name, Start: p.Start, End: p.End})
	}
	classIDs, err := s.classes.EnrolledClassIDs(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return nil, err
	}
	if len(classIDs) == 0 {
		return out, nil
	}
	closures, err := s.repo.ListClosures(ctx, actor.TenantID, classIDs)
	if err != nil {
		return nil, err
	}
	closed := map[string]*domain.Closure{}
	for _, c := range closures {
		if c.IsClosed() {
			closed[c.ClassID+"/"+c.Subject+"/"+c.PeriodID] = c
		}
	}
	results, err := s.repo.ListStudentResults(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return nil, err
	}
	snap := map[string]domain.StudentResult{}
	for _, r := range results {
		key := r.ClassID + "/" + r.Subject + "/" + r.PeriodID
		if c := closed[key]; c != nil && r.Version == c.Version {
			snap[key] = r
		}
	}
	for _, classID := range classIDs {
		class, err := s.classes.Get(ctx, actor, classID)
		if err != nil {
			continue // turma removida no meio do caminho: fica fora
		}
		// Só a turma do ano pedido (F1-18): depois da virada o aluno está na
		// de 2026 e na de 2027, e cada boletim mostra a sua.
		if class.Year() != tm.Year {
			continue
		}
		// Uma linha por disciplina da turma (F1-02).
		for _, t := range class.Teachers {
			out.Subjects = append(out.Subjects, reportRow(class.ID, class.Name, t.Subject, tm.Periods, snap, tm.MinGrade, tm.MinAttendance))
		}
	}
	sort.SliceStable(out.Subjects, func(i, j int) bool {
		return strings.ToLower(out.Subjects[i].Subject) < strings.ToLower(out.Subjects[j].Subject)
	})
	return out, nil
}

// reportRow monta a linha de uma disciplina com as fotos dos fechamentos.
func reportRow(classID, className, subject string, periods []term.Period, snap map[string]domain.StudentResult, minGrade, minAtt float64) ReportSubject {
	row := ReportSubject{ClassID: classID, ClassName: className, Subject: subject, Cells: []ReportCell{}}
	allClosed := true
	var avgSum float64
	var avgN, present, sessions int
	for _, p := range periods {
		cell := ReportCell{PeriodID: p.ID, Status: domain.StatusOpen, Items: []ReportItem{}}
		r, ok := snap[classID+"/"+subject+"/"+p.ID]
		if !ok {
			allClosed = false
			row.Cells = append(row.Cells, cell)
			continue
		}
		cell.Status, cell.Average, cell.Attendance = domain.StatusClosed, r.Average, r.Attendance
		cell.Present, cell.Sessions = r.Present, r.Sessions
		cell.ClosedAt = r.ClosedAt.UTC().Format("2006-01-02T15:04:05Z07:00")
		for _, it := range r.Items {
			cell.Items = append(cell.Items, ReportItem{Title: it.Title, Kind: it.Kind, Counts: it.Counts, Weight: it.Weight, Score: it.Score})
		}
		if r.Average != nil {
			avgSum += *r.Average
			avgN++
		}
		present += r.Present
		sessions += r.Sessions
		row.Cells = append(row.Cells, cell)
	}
	row.Annual = annual(allClosed, avgSum, avgN, present, sessions, minGrade, minAtt)
	return row
}

// annual calcula o resultado do ano: média simples das médias dos períodos
// e frequência sobre todas as aulas (BL-10).
func annual(complete bool, avgSum float64, avgN, present, sessions int, minGrade, minAtt float64) ReportAnnual {
	a := ReportAnnual{Complete: complete}
	if !complete {
		return a
	}
	if avgN > 0 {
		v := round1(avgSum / float64(avgN))
		a.Average = &v
	}
	if sessions > 0 {
		v := round1(float64(present) * 100 / float64(sessions))
		a.Attendance = &v
	}
	switch {
	case a.Average == nil:
		a.Situation = SituationNoData
	case *a.Average < minGrade && a.Attendance != nil && *a.Attendance < minAtt:
		a.Situation = SituationBoth
	case *a.Average < minGrade:
		a.Situation = SituationBelowGrade
	case a.Attendance != nil && *a.Attendance < minAtt:
		a.Situation = SituationLowAtt
	default:
		a.Situation = SituationApproved
	}
	return a
}
