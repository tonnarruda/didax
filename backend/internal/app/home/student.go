package home

import (
	"context"
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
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

// StudentResult é o payload de GET /v1/aluno/home.
type StudentResult struct {
	Stats             StudentStats            `json:"stats"`
	RecentAssessments []StudentAssessmentCard `json:"recent_assessments"`
	RecentGrades      []StudentGradeCard      `json:"recent_grades"`
	UpcomingEvents    []*calevent.Event       `json:"upcoming_events"`
}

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
	published := filterPublishedForClasses(allAssessments, classIDs)

	submissions, err := s.corrections.ListSubmissions(ctx, actor.TenantID, "", ports.CorrectionFilter{StudentID: actor.UserID})
	if err != nil {
		return nil, err
	}
	graded := filterGradedSubmissions(submissions)

	now := s.clock.Now()
	events, err := s.calendar.List(ctx, actor, now, now.AddDate(0, 0, 7))
	if err != nil {
		return nil, err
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

func filterPublishedForClasses(all []*assessment.Assessment, classIDs []string) []*assessment.Assessment {
	if len(classIDs) == 0 {
		return nil
	}
	set := make(map[string]struct{}, len(classIDs))
	for _, id := range classIDs {
		set[id] = struct{}{}
	}
	out := make([]*assessment.Assessment, 0)
	for _, item := range all {
		if item.Status != assessment.StatusPublished {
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
