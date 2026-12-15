// Package api é a interface pública do school-service (SPEC-003): o SchoolClient e os
// eventos que o serviço publica. Só usa a biblioteca padrão e shared/ (AR-04).
package api

import "github.com/tonnarruda/didax/backend/shared/events"

// SchoolCreated é publicado quando o backoffice cadastra uma escola (SPEC-003 BR-39).
// Sai pelo outbox: pode chegar mais de uma vez.
type SchoolCreated struct {
	SchoolID            string `json:"schoolId"`
	SchoolName          string `json:"schoolName"`
	CreatedByUserID     string `json:"createdByUserId"`
	InitialAcademicYear int    `json:"initialAcademicYear"`
	TeacherSeats        int    `json:"teacherSeats"`
	PlanCode            string `json:"planCode"`
	// AIMonthlyCredits é a cota mensal de créditos de IA negociada (SPEC-004 FR-62, D-30).
	AIMonthlyCredits int `json:"aiMonthlyCredits"`
}

// TopicSchoolCreated é o tópico do SchoolCreated.
var TopicSchoolCreated = events.Topic[SchoolCreated]{Name: "SchoolCreated"}

// ClassGroupSubjectsUpdated é publicado quando as disciplinas de uma turma mudam.
type ClassGroupSubjectsUpdated struct {
	SchoolID         string   `json:"schoolId"`
	ClassGroupID     string   `json:"classGroupId"`
	ActiveSubjectIDs []string `json:"activeSubjectIds"`
}

// TopicClassGroupSubjectsUpdated é o tópico do ClassGroupSubjectsUpdated.
var TopicClassGroupSubjectsUpdated = events.Topic[ClassGroupSubjectsUpdated]{Name: "ClassGroupSubjectsUpdated"}
