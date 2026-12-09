package home

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// StudentStats contém contagens do aluno.
type StudentStats struct {
	Classes     int `json:"classes"`
	Assessments int `json:"assessments"`
	Grades      int `json:"grades"`
}

// StudentAssessmentCard resume uma avaliação recente visível ao aluno.
type StudentAssessmentCard struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Subject   string `json:"subject"`
	Grade     string `json:"grade"`
	UpdatedAt string `json:"updated_at"`
}

// StudentGradeCard resume uma nota recente do aluno.
type StudentGradeCard struct {
	ID              string  `json:"id"`
	AssessmentID    string  `json:"assessment_id"`
	AssessmentTitle string  `json:"assessment_title"`
	Score           float64 `json:"score"`
	UpdatedAt       string  `json:"updated_at"`
}

// StudentMaterialCard resume um material publicado para o aluno.
type StudentMaterialCard struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Subject   string `json:"subject"`
	Grade     string `json:"grade"`
	UpdatedAt string `json:"updated_at"`
}

// StudentHomeworkCard resume a tarefa de casa de um plano publicado.
type StudentHomeworkCard struct {
	PlanID    string `json:"plan_id"`
	Title     string `json:"title"`
	Subject   string `json:"subject"`
	Homework  string `json:"homework"`
	UpdatedAt string `json:"updated_at"`
}

// StudentPlanCard resume um plano publicado visível ao aluno.
type StudentPlanCard struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Subject   string `json:"subject"`
	Grade     string `json:"grade"`
	UpdatedAt string `json:"updated_at"`
}

// StudentToday é o recorte “o que tenho para hoje”.
type StudentToday struct {
	Plans       []StudentPlanCard       `json:"plans"`
	Homework    []StudentHomeworkCard   `json:"homework"`
	Assessments []StudentAssessmentCard `json:"assessments"`
	Events      []*calevent.Event       `json:"events"`
}

// StudentResult é o payload de GET /v1/aluno/home.
type StudentResult struct {
	Stats             StudentStats            `json:"stats"`
	RecentAssessments []StudentAssessmentCard `json:"recent_assessments"`
	RecentGrades      []StudentGradeCard      `json:"recent_grades"`
	UpcomingEvents    []*calevent.Event       `json:"upcoming_events"`
	// Materials são os materiais publicados nas turmas do aluno, do mais
	// recente ao mais antigo. Não dependem do dia: ficam até o professor
	// arquivar ou voltar para rascunho.
	Materials []StudentMaterialCard `json:"materials"`
	Today     StudentToday          `json:"today"`
}

// MaxStudentMaterials limita a lista de materiais na home do aluno.
const MaxStudentMaterials = 10

// GetStudentHome agrega indicadores e recentes do aluno matriculado.
func (s *Service) GetStudentHome(ctx context.Context, actor lessonplan.Actor) (*StudentResult, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !lessonplan.IsStudent(actor) {
		return nil, lessonplan.Forbidden("apenas alunos podem acessar esta visão")
	}

	enrolled, err := s.listEnrolledClasses(ctx, actor)
	if err != nil {
		return nil, err
	}
	classIDs := make([]string, len(enrolled))
	for i, c := range enrolled {
		classIDs[i] = c.ID
	}

	allAssessments, err := s.assessments.ListAssessments(ctx, actor.TenantID, "", ports.AssessmentFilter{})
	if err != nil {
		return nil, err
	}
	published := filterPublishedForClasses(allAssessments, classIDs, actor.UserID)

	submissions, err := s.corrections.ListSubmissions(ctx, actor.TenantID, "", ports.CorrectionFilter{StudentID: actor.UserID})
	if err != nil {
		return nil, err
	}
	graded := filterGradedSubmissions(submissions)

	// As turmas vêm da matrícula: é a mesma fonte para eventos e planos.
	listActor := actor
	listActor.ClassIDs = append([]string(nil), classIDs...)

	now := s.clock.Now()
	events, err := s.calendar.List(ctx, listActor, now, now.AddDate(0, 0, 7))
	if err != nil {
		return nil, err
	}

	page, err := s.plans.List(ctx, listActor, lessonplan.Query{Statuses: []lessonplan.Status{lessonplan.StatusPublished}, Limit: lessonplan.MaxLimit}.Normalize())
	if err != nil {
		return nil, err
	}
	todayPlans, homework := studentPlansAndHomework(page.Items, classIDs, now)

	// Sem Engajamento, o aluno não vê materiais na home (SPEC-022).
	publishedMaterials := []StudentMaterialCard{}
	if school.ModuleEnabled(ctx, school.ModuleEngajamento) {
		allMaterials, err := s.materials.ListMaterials(ctx, actor.TenantID, "", ports.MaterialFilter{})
		if err != nil {
			return nil, err
		}
		publishedMaterials = filterPublishedMaterialsForClasses(allMaterials, classIDs, actor.UserID)
	}

	sort.Slice(published, func(i, j int) bool { return published[i].UpdatedAt.After(published[j].UpdatedAt) })
	sort.Slice(graded, func(i, j int) bool { return graded[i].UpdatedAt.After(graded[j].UpdatedAt) })

	recentAssessments := make([]StudentAssessmentCard, 0, 5)
	for i, a := range published {
		if i >= 5 {
			break
		}
		recentAssessments = append(recentAssessments, StudentAssessmentCard{
			ID: a.ID, Title: a.Title, Subject: a.Subject, Grade: a.Grade,
			UpdatedAt: a.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		})
	}
	recentGrades := make([]StudentGradeCard, 0, 5)
	titleByID := make(map[string]string, len(allAssessments))
	for _, a := range allAssessments {
		titleByID[a.ID] = a.Title
	}
	for i, sub := range graded {
		if i >= 5 {
			break
		}
		score := 0.0
		if sub.Score != nil {
			score = *sub.Score
		}
		title := titleByID[sub.AssessmentID]
		if title == "" {
			title = sub.AssessmentID
		}
		recentGrades = append(recentGrades, StudentGradeCard{
			ID: sub.ID, AssessmentID: sub.AssessmentID, AssessmentTitle: title, Score: score,
			UpdatedAt: sub.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		})
	}

	return &StudentResult{
		Stats: StudentStats{
			Classes: len(enrolled), Assessments: len(published), Grades: len(graded),
		},
		RecentAssessments: recentAssessments,
		RecentGrades:      recentGrades,
		UpcomingEvents:    events,
		Materials:         publishedMaterials,
		Today: StudentToday{
			Plans:       todayPlans,
			Homework:    homework,
			Assessments: assessmentsToday(published, now),
			Events:      eventsToday(events, now),
		},
	}, nil
}

func (s *Service) listEnrolledClasses(ctx context.Context, actor lessonplan.Actor) ([]*classroom.Class, error) {
	if s.classes == nil {
		return nil, nil
	}
	all, err := s.classes.ListClasses(ctx, actor.TenantID, "")
	if err != nil {
		return nil, err
	}
	out := make([]*classroom.Class, 0)
	for _, c := range all {
		if c.HasStudent(actor.UserID) {
			out = append(out, c)
		}
	}
	return out, nil
}

// filterPublishedForClasses são as avaliações publicadas das turmas do aluno,
// sem as direcionadas a outros alunos (F2-06).
func filterPublishedForClasses(all []*assessment.Assessment, classIDs []string, studentID string) []*assessment.Assessment {
	if len(classIDs) == 0 {
		return nil
	}
	set := make(map[string]struct{}, len(classIDs))
	for _, id := range classIDs {
		set[id] = struct{}{}
	}
	out := make([]*assessment.Assessment, 0)
	for _, item := range all {
		if item.Status != assessment.StatusPublished || !item.VisibleTo(studentID) {
			continue
		}
		for _, cid := range item.ClassIDs {
			if _, ok := set[cid]; ok {
				out = append(out, item)
				break
			}
		}
	}
	return out
}

func filterGradedSubmissions(all []*correction.Submission) []*correction.Submission {
	out := make([]*correction.Submission, 0)
	for _, sub := range all {
		if sub.Status == correction.StatusGraded && sub.Score != nil {
			out = append(out, sub)
		}
	}
	return out
}

func studentPlansAndHomework(plans []*lessonplan.Plan, classIDs []string, now time.Time) ([]StudentPlanCard, []StudentHomeworkCard) {
	plansOut := make([]StudentPlanCard, 0)
	homework := make([]StudentHomeworkCard, 0)
	for _, p := range plans {
		if !intersectsIDs(p.Info.ClassIDs, classIDs) {
			continue
		}
		day := p.UpdatedAt
		if p.PublishedAt != nil {
			day = *p.PublishedAt
		}
		if !sameSchoolDay(day, now) {
			continue
		}
		updated := p.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z")
		plansOut = append(plansOut, StudentPlanCard{
			ID: p.ID, Title: p.Info.Title, Subject: p.Info.Subject, Grade: p.Info.Grade, UpdatedAt: updated,
		})
		if hw := strings.TrimSpace(p.Content.Homework); hw != "" {
			homework = append(homework, StudentHomeworkCard{
				PlanID: p.ID, Title: p.Info.Title, Subject: p.Info.Subject, Homework: hw, UpdatedAt: updated,
			})
		}
	}
	return plansOut, homework
}

func filterPublishedMaterialsForClasses(all []*material.Material, classIDs []string, studentID string) []StudentMaterialCard {
	visible := make([]*material.Material, 0)
	for _, item := range all {
		if item.Status == material.StatusPublished && intersectsIDs(item.ClassIDs, classIDs) && item.VisibleTo(studentID) {
			visible = append(visible, item)
		}
	}
	sort.SliceStable(visible, func(i, j int) bool { return visible[i].UpdatedAt.After(visible[j].UpdatedAt) })
	if len(visible) > MaxStudentMaterials {
		visible = visible[:MaxStudentMaterials]
	}
	out := make([]StudentMaterialCard, 0, len(visible))
	for _, item := range visible {
		out = append(out, StudentMaterialCard{
			ID: item.ID, Title: item.Title, Subject: item.Subject, Grade: item.Grade,
			UpdatedAt: item.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		})
	}
	return out
}

func assessmentsToday(all []*assessment.Assessment, now time.Time) []StudentAssessmentCard {
	out := make([]StudentAssessmentCard, 0)
	for _, a := range all {
		if a == nil || !sameSchoolDay(a.UpdatedAt, now) {
			continue
		}
		out = append(out, StudentAssessmentCard{
			ID: a.ID, Title: a.Title, Subject: a.Subject, Grade: a.Grade,
			UpdatedAt: a.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		})
	}
	return out
}

func eventsToday(events []*calevent.Event, now time.Time) []*calevent.Event {
	out := make([]*calevent.Event, 0)
	for _, event := range events {
		if event != nil && sameSchoolDay(event.StartsAt, now) {
			out = append(out, event)
		}
	}
	return out
}

// schoolZone é o fuso do "hoje" da escola: Brasília (UTC−3). Fuso fixo de
// propósito: o Brasil não tem horário de verão desde 2019, e assim não há
// dependência da base de fusos do sistema no container.
var schoolZone = time.FixedZone("America/Sao_Paulo", -3*60*60)

// sameSchoolDay compara o dia no fuso da escola. Antes comparava em UTC, e das
// 21h às 23h59 o "hoje" do aluno virava o dia seguinte (M4).
func sameSchoolDay(a, b time.Time) bool {
	ay, am, ad := a.In(schoolZone).Date()
	by, bm, bd := b.In(schoolZone).Date()
	return ay == by && am == bm && ad == bd
}

func intersectsIDs(left, right []string) bool {
	if len(left) == 0 || len(right) == 0 {
		return false
	}
	set := make(map[string]struct{}, len(right))
	for _, id := range right {
		set[id] = struct{}{}
	}
	for _, id := range left {
		if _, ok := set[id]; ok {
			return true
		}
	}
	return false
}
