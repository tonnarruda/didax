// Package reports monta relatórios, diagnóstico, gestão e boletim.
package reports

import (
	"context"
	"errors"
	"sort"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/gradebook"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

var (
	// ErrForbidden é leitura fora do papel ou módulo desligado.
	ErrForbidden = errors.New("sem permissão")
	// ErrNotFound é recorte inexistente nesta escola.
	ErrNotFound = errors.New("não encontrado")
	// ErrValidation é filtro recusado.
	ErrValidation = errors.New("dados inválidos")
)

const attentionBelow = 6.0

// Store lê o que os relatórios precisam.
type Store interface {
	ListAssessments(ctx context.Context, tenantID string) ([]assessment.Assessment, error)
	ListCorrections(ctx context.Context, tenantID string) ([]correction.Correction, error)
	ListPlans(ctx context.Context, tenantID string) ([]lessonplan.Plan, error)
	ListStudents(ctx context.Context, tenantID string) ([]student.Student, error)
	ListEnrollments(ctx context.Context, tenantID string) ([]student.Enrollment, error)
	FindSchoolByID(ctx context.Context, id string) (school.School, error)
	FindClosure(ctx context.Context, tenantID, classID, periodID, subject string) (gradebook.Closure, error)
}

// Filter recorta o relatório.
type Filter struct {
	ClassID   string
	Subject   string
	StudentID string
}

// ClassRow é o desempenho de uma turma.
type ClassRow struct {
	ClassID   string  `json:"class_id"`
	Name      string  `json:"name"`
	Average   float64 `json:"average"`
	Graded    int     `json:"graded"`
	Attention int     `json:"attention"`
}

// NamedRow é um recorte nomeado.
type NamedRow struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Average float64 `json:"average"`
	Graded  int     `json:"graded"`
}

// Summary é o relatório pedagógico.
type Summary struct {
	Classes     []ClassRow `json:"classes"`
	Subjects    []NamedRow `json:"subjects"`
	Students    []NamedRow `json:"students"`
	Assessments []NamedRow `json:"assessments"`
	Teachers    []NamedRow `json:"teachers"`
}

// SkillRow é o diagnóstico de uma habilidade.
type SkillRow struct {
	Code     string   `json:"code"`
	Average  float64  `json:"average"`
	Students []string `json:"students"`
	Status   string   `json:"status"`
}

// DiagnosisView é o diagnóstico da escola ou da turma.
type DiagnosisView struct {
	Skills    []SkillRow `json:"skills"`
	Attention []NamedRow `json:"attention"`
}

// CoverageSkill é uma habilidade coberta.
type CoverageSkill struct {
	Code  string `json:"code"`
	Plans int    `json:"plans"`
}

// Coverage é a cobertura BNCC.
type Coverage struct {
	Year     int             `json:"year"`
	Bimester int             `json:"bimester"`
	Skills   []CoverageSkill `json:"skills"`
}

// ManagementClass é uma turma que pede atenção.
type ManagementClass struct {
	ClassID string  `json:"class_id"`
	Name    string  `json:"name"`
	Average float64 `json:"average"`
	Reason  string  `json:"reason"`
}

// Management é o painel de gestão.
type Management struct {
	Classes []ManagementClass `json:"classes"`
}

// ReportSubject é uma linha do boletim.
type ReportSubject struct {
	Subject string   `json:"subject"`
	Class   string   `json:"class"`
	Grade   *float64 `json:"grade"`
	Status  string   `json:"status"`
}

// ReportCard é o boletim do aluno.
type ReportCard struct {
	Year     int             `json:"year"`
	Subjects []ReportSubject `json:"subjects"`
}

// RecoveryInput pede a recuperação.
type RecoveryInput struct {
	ClassID   string
	SkillCode string
	Subject   string
	Grade     string
}

// Service executa as regras da Fase 10.
type Service struct {
	store       Store
	campus      *campus.Service
	assessments *assessments.Service
	clock       sys.Clock
}

// New monta o serviço.
func New(store Store, campusSvc *campus.Service, assessmentSvc *assessments.Service, clock sys.Clock) *Service {
	return &Service{store: store, campus: campusSvc, assessments: assessmentSvc, clock: clock}
}

func roleOf(actor campus.Actor) identity.Role {
	if actor.Support {
		return identity.RoleAdmin
	}
	return actor.Role
}

func canReadReports(actor campus.Actor) bool {
	role := roleOf(actor)
	return role == identity.RoleProfessor || role == identity.RoleCoordinator || role == identity.RoleAdmin || role == identity.RoleDirector
}

func canReadGestao(actor campus.Actor) bool {
	return canReadReports(actor)
}

func (s *Service) gestaoOn(ctx context.Context, actor campus.Actor) error {
	sch, err := s.store.FindSchoolByID(ctx, actor.TenantID)
	if err != nil {
		return err
	}
	if !sch.HasModule(school.ModuleGestao) {
		return ErrForbidden
	}
	return nil
}

// Summary monta o relatório pedagógico.
func (s *Service) Summary(ctx context.Context, actor campus.Actor, filter Filter) (Summary, error) {
	if !canReadReports(actor) {
		return Summary{}, ErrForbidden
	}
	classes, assessments, corrections, students, err := s.load(ctx, actor, filter)
	if err != nil {
		return Summary{}, err
	}
	out := Summary{Classes: []ClassRow{}, Subjects: []NamedRow{}, Students: []NamedRow{}, Assessments: []NamedRow{}, Teachers: []NamedRow{}}
	byClass := map[string]*ClassRow{}
	for _, class := range classes {
		row := ClassRow{ClassID: class.ID, Name: class.Name}
		byClass[class.ID] = &row
	}
	studentAvg := map[string][]float64{}
	subjectAvg := map[string][]float64{}
	assessmentAvg := map[string][]float64{}
	assessmentName := map[string]string{}
	teacherAvg := map[string][]float64{}
	teacherName := map[string]string{}
	assessmentByID := map[string]assessment.Assessment{}
	for _, item := range assessments {
		assessmentByID[item.ID] = item
		assessmentName[item.ID] = item.Title
	}
	studentName := map[string]string{}
	for _, st := range students {
		studentName[st.ID] = st.Name
	}
	for _, corr := range corrections {
		if corr.Status != correction.StatusGraded {
			continue
		}
		row, ok := byClass[corr.ClassID]
		if !ok {
			continue
		}
		row.Graded++
		row.Average += corr.Score
		if corr.Score < attentionBelow {
			row.Attention++
		}
		studentAvg[corr.StudentID] = append(studentAvg[corr.StudentID], corr.Score)
		assessmentAvg[corr.AssessmentID] = append(assessmentAvg[corr.AssessmentID], corr.Score)
		if item, ok := assessmentByID[corr.AssessmentID]; ok {
			subjectAvg[item.Subject] = append(subjectAvg[item.Subject], corr.Score)
			teacherAvg[item.OwnerID] = append(teacherAvg[item.OwnerID], corr.Score)
			teacherName[item.OwnerID] = item.OwnerID
		}
	}
	for _, class := range classes {
		row := byClass[class.ID]
		if row.Graded > 0 {
			row.Average = row.Average / float64(row.Graded)
		}
		out.Classes = append(out.Classes, *row)
	}
	out.Subjects = namedFrom(subjectAvg, nil)
	out.Students = namedFrom(studentAvg, studentName)
	out.Assessments = namedFrom(assessmentAvg, assessmentName)
	out.Teachers = namedFrom(teacherAvg, teacherName)
	return out, nil
}

// Diagnosis monta o diagnóstico por habilidade.
func (s *Service) Diagnosis(ctx context.Context, actor campus.Actor, filter Filter) (DiagnosisView, error) {
	if err := s.gestaoOn(ctx, actor); err != nil {
		return DiagnosisView{}, err
	}
	if !canReadGestao(actor) {
		return DiagnosisView{}, ErrForbidden
	}
	classes, assessments, corrections, students, err := s.load(ctx, actor, filter)
	if err != nil {
		return DiagnosisView{}, err
	}
	visibleClass := map[string]bool{}
	for _, class := range classes {
		visibleClass[class.ID] = true
	}
	assessmentByID := map[string]assessment.Assessment{}
	for _, item := range assessments {
		assessmentByID[item.ID] = item
	}
	studentName := map[string]string{}
	for _, st := range students {
		studentName[st.ID] = st.Name
	}
	type acc struct {
		sum   float64
		n     int
		low   map[string]bool
	}
	bySkill := map[string]*acc{}
	studentAvg := map[string][]float64{}
	for _, corr := range corrections {
		if corr.Status != correction.StatusGraded || !visibleClass[corr.ClassID] {
			continue
		}
		item, ok := assessmentByID[corr.AssessmentID]
		if !ok {
			continue
		}
		studentAvg[corr.StudentID] = append(studentAvg[corr.StudentID], corr.Score)
		for i, questionItem := range item.Items {
			if i >= len(corr.Items) {
				continue
			}
			points := questionItem.Points
			if points == 0 {
				points = 1
			}
			pct := corr.Items[i].Score * 10 / points
			for _, code := range questionItem.SkillCodes {
				row := bySkill[code]
				if row == nil {
					row = &acc{low: map[string]bool{}}
					bySkill[code] = row
				}
				row.sum += pct
				row.n++
				if pct < attentionBelow {
					row.low[corr.StudentID] = true
				}
			}
		}
	}
	out := DiagnosisView{Skills: []SkillRow{}, Attention: []NamedRow{}}
	for code, row := range bySkill {
		avg := 0.0
		if row.n > 0 {
			avg = row.sum / float64(row.n)
		}
		status := "ok"
		if avg < attentionBelow {
			status = "difficulty"
		}
		ids := make([]string, 0, len(row.low))
		for id := range row.low {
			ids = append(ids, studentName[id])
		}
		sort.Strings(ids)
		out.Skills = append(out.Skills, SkillRow{Code: code, Average: avg, Students: ids, Status: status})
	}
	sort.Slice(out.Skills, func(i, j int) bool { return out.Skills[i].Code < out.Skills[j].Code })
	for id, scores := range studentAvg {
		avg := mean(scores)
		if avg < attentionBelow {
			out.Attention = append(out.Attention, NamedRow{ID: id, Name: studentName[id], Average: avg, Graded: len(scores)})
		}
	}
	return out, nil
}

// Coverage lista habilidades de planos publicados.
func (s *Service) Coverage(ctx context.Context, actor campus.Actor, year, bimester int) (Coverage, error) {
	if !canReadReports(actor) {
		return Coverage{}, ErrForbidden
	}
	if year == 0 {
		year = s.clock.Now().Year()
	}
	plans, err := s.store.ListPlans(ctx, actor.TenantID)
	if err != nil {
		return Coverage{}, err
	}
	count := map[string]int{}
	for _, plan := range plans {
		if plan.Status != lessonplan.StatusPublished {
			continue
		}
		if roleOf(actor) == identity.RoleProfessor && plan.OwnerID != actor.UserID {
			continue
		}
		for _, skill := range plan.Content.Skills {
			if skill.Code != "" {
				count[skill.Code]++
			}
		}
	}
	out := Coverage{Year: year, Bimester: bimester, Skills: []CoverageSkill{}}
	for code, n := range count {
		out.Skills = append(out.Skills, CoverageSkill{Code: code, Plans: n})
	}
	sort.Slice(out.Skills, func(i, j int) bool { return out.Skills[i].Code < out.Skills[j].Code })
	return out, nil
}

// Management monta o painel de gestão.
func (s *Service) Management(ctx context.Context, actor campus.Actor) (Management, error) {
	role := roleOf(actor)
	if role != identity.RoleAdmin && role != identity.RoleCoordinator && role != identity.RoleDirector {
		return Management{}, ErrForbidden
	}
	summary, err := s.Summary(ctx, actor, Filter{})
	if err != nil {
		return Management{}, err
	}
	out := Management{Classes: []ManagementClass{}}
	for _, row := range summary.Classes {
		if row.Attention > 0 || (row.Graded > 0 && row.Average < attentionBelow) {
			reason := "Há alunos em atenção."
			if row.Average < attentionBelow && row.Graded > 0 {
				reason = "A média da turma está abaixo do mínimo."
			}
			out.Classes = append(out.Classes, ManagementClass{ClassID: row.ClassID, Name: row.Name, Average: row.Average, Reason: reason})
		}
	}
	return out, nil
}

// ReportCard monta o boletim do aluno.
func (s *Service) ReportCard(ctx context.Context, actor campus.Actor, year int) (ReportCard, error) {
	if err := s.gestaoOn(ctx, actor); err != nil {
		return ReportCard{}, err
	}
	if roleOf(actor) != identity.RoleStudent {
		return ReportCard{}, ErrForbidden
	}
	if year == 0 {
		year = s.clock.Now().Year()
	}
	students, err := s.store.ListStudents(ctx, actor.TenantID)
	if err != nil {
		return ReportCard{}, err
	}
	studentID := ""
	for _, st := range students {
		if st.UserID == actor.UserID || st.ID == actor.UserID {
			studentID = st.ID
			break
		}
	}
	if studentID == "" {
		return ReportCard{Year: year, Subjects: []ReportSubject{}}, nil
	}
	enrollments, err := s.store.ListEnrollments(ctx, actor.TenantID)
	if err != nil {
		return ReportCard{}, err
	}
	classes, err := s.campus.ListClasses(ctx, actor, false, year)
	if err != nil {
		return ReportCard{}, err
	}
	classByID := map[string]classroom.Class{}
	for _, class := range classes {
		classByID[class.ID] = class
	}
	assessments, err := s.store.ListAssessments(ctx, actor.TenantID)
	if err != nil {
		return ReportCard{}, err
	}
	corrections, err := s.store.ListCorrections(ctx, actor.TenantID)
	if err != nil {
		return ReportCard{}, err
	}
	assessmentByID := map[string]assessment.Assessment{}
	for _, item := range assessments {
		assessmentByID[item.ID] = item
	}
	scores := map[string][]float64{}
	subjects := map[string]string{}
	for _, enrollment := range enrollments {
		if enrollment.StudentID != studentID || !enrollment.IsActive() {
			continue
		}
		class, ok := classByID[enrollment.ClassID]
		if !ok {
			continue
		}
		for _, teacher := range class.Teachers {
			key := class.ID + "|" + teacher.Subject
			subjects[key] = class.Name
			if _, ok := scores[key]; !ok {
				scores[key] = []float64{}
			}
		}
	}
	for _, corr := range corrections {
		if corr.StudentID != studentID || corr.Status != correction.StatusGraded {
			continue
		}
		item, ok := assessmentByID[corr.AssessmentID]
		if !ok {
			continue
		}
		key := corr.ClassID + "|" + item.Subject
		if _, ok := subjects[key]; ok {
			scores[key] = append(scores[key], corr.Score)
		}
	}
	term, _ := s.campus.GetTerm(ctx, actor, year)
	periodID := ""
	if len(term.Periods) > 0 {
		periodID = term.Periods[len(term.Periods)-1].ID
	}
	out := ReportCard{Year: year, Subjects: []ReportSubject{}}
	for key, className := range subjects {
		parts := strings.SplitN(key, "|", 2)
		subject := parts[1]
		status := "em andamento"
		var grade *float64
		if periodID != "" {
			if closure, err := s.store.FindClosure(ctx, actor.TenantID, parts[0], periodID, subject); err == nil && closure.IsClosed() {
				status = "fechado"
				if len(scores[key]) > 0 {
					avg := mean(scores[key])
					grade = &avg
				}
			}
		}
		out.Subjects = append(out.Subjects, ReportSubject{Subject: subject, Class: className, Grade: grade, Status: status})
	}
	sort.Slice(out.Subjects, func(i, j int) bool { return out.Subjects[i].Subject < out.Subjects[j].Subject })
	return out, nil
}

// Recovery gera uma avaliação de recuperação em rascunho.
func (s *Service) Recovery(ctx context.Context, actor campus.Actor, in RecoveryInput) (assessment.Assessment, error) {
	if err := s.gestaoOn(ctx, actor); err != nil {
		return assessment.Assessment{}, err
	}
	role := roleOf(actor)
	if role != identity.RoleProfessor && role != identity.RoleCoordinator && role != identity.RoleAdmin {
		return assessment.Assessment{}, ErrForbidden
	}
	if strings.TrimSpace(in.ClassID) == "" || strings.TrimSpace(in.SkillCode) == "" {
		return assessment.Assessment{}, ErrValidation
	}
	if _, err := s.campus.GetClass(ctx, actor, in.ClassID); err != nil {
		return assessment.Assessment{}, ErrNotFound
	}
	if s.assessments == nil {
		return assessment.Assessment{}, ErrForbidden
	}
	title := "Recuperação · " + in.SkillCode
	return s.assessments.Create(ctx, actor, assessment.Input{
		Title: title, Subject: in.Subject, Grade: in.Grade, ClassIDs: []string{in.ClassID},
		Items: []assessment.Item{{Prompt: "Explique a habilidade " + in.SkillCode + " com um exemplo.", Type: question.TypeOpen, Points: 10, SkillCodes: []string{in.SkillCode}}},
	})
}

// Export devolve o relatório em texto simples para download.
func (s *Service) Export(ctx context.Context, actor campus.Actor, filter Filter) (string, error) {
	summary, err := s.Summary(ctx, actor, filter)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("Relatório pedagógico\n")
	for _, row := range summary.Classes {
		b.WriteString(row.Name)
		b.WriteString("\n")
	}
	return b.String(), nil
}

func (s *Service) load(ctx context.Context, actor campus.Actor, filter Filter) ([]classroom.Class, []assessment.Assessment, []correction.Correction, []student.Student, error) {
	classes, err := s.campus.ListClasses(ctx, actor, false, 0)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	if filter.ClassID != "" {
		filtered := []classroom.Class{}
		for _, class := range classes {
			if class.ID == filter.ClassID {
				filtered = append(filtered, class)
			}
		}
		classes = filtered
	}
	assessments, err := s.store.ListAssessments(ctx, actor.TenantID)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	corrections, err := s.store.ListCorrections(ctx, actor.TenantID)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	students, err := s.store.ListStudents(ctx, actor.TenantID)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	return classes, assessments, corrections, students, nil
}

func namedFrom(values map[string][]float64, names map[string]string) []NamedRow {
	out := []NamedRow{}
	for id, scores := range values {
		name := id
		if names != nil && names[id] != "" {
			name = names[id]
		}
		out = append(out, NamedRow{ID: id, Name: name, Average: mean(scores), Graded: len(scores)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func mean(scores []float64) float64 {
	if len(scores) == 0 {
		return 0
	}
	var sum float64
	for _, score := range scores {
		sum += score
	}
	return sum / float64(len(scores))
}
