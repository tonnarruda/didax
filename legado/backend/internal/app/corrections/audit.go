package corrections

import (
	"context"
	"fmt"

	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// WithAudit liga o histórico de alterações da escola (F0-06).
func (s *Service) WithAudit(a ports.AuditRecorder) *Service {
	s.audit = a
	return s
}

// gradeState é a nota antes da alteração, para o histórico mostrar o que mudou.
type gradeState struct {
	score  *float64
	status correction.Status
	points map[int]float64
}

func stateOf(sub *correction.Submission) gradeState {
	st := gradeState{status: sub.Status, points: map[int]float64{}}
	if sub.Score != nil {
		v := *sub.Score
		st.score = &v
	}
	for _, it := range sub.ItemScores {
		st.points[it.ItemIndex] = it.Points
	}
	return st
}

var statusLabel = map[correction.Status]string{
	correction.StatusPending: "pendente",
	correction.StatusGraded:  "corrigida",
}

// recordGrade registra a mudança de nota. Ação: sugestão (a IA preencheu e o
// professor ainda revisa), lançamento (primeira nota final) ou alteração
// (nota final que já existia mudou).
func (s *Service) recordGrade(ctx context.Context, actor lessonplan.Actor, sub *correction.Submission, before gradeState, title, origin string) {
	if s.audit == nil {
		return
	}
	action := audit.GradeSet
	switch {
	case sub.Status != correction.StatusGraded:
		action = audit.GradeSuggest
	case before.status == correction.StatusGraded:
		action = audit.GradeChange
	}
	changes := audit.Diff([]string{"Nota", "Situação"},
		map[string]string{"Nota": audit.FormatScore(before.score), "Situação": statusLabel[before.status]},
		map[string]string{"Nota": audit.FormatScore(sub.Score), "Situação": statusLabel[sub.Status]})
	for _, it := range sub.ItemScores {
		// Só a questão que já tinha pontos e mudou: na primeira correção, a
		// nota total já diz tudo, e listar cada questão seria ruído.
		old, had := before.points[it.ItemIndex]
		if !had || old == it.Points {
			continue
		}
		p := it.Points
		changes = append(changes, audit.Change{Field: fmt.Sprintf("Questão %d", it.ItemIndex+1), Before: audit.FormatScore(&old), After: audit.FormatScore(&p)})
	}
	label := sub.StudentName
	if title != "" {
		label = title + " · " + sub.StudentName
	}
	var classes []string
	if sub.ClassID != "" {
		classes = []string{sub.ClassID}
	}
	s.audit.Record(ctx, actor, audit.Entry{Action: action, ClassIDs: classes, Target: "submission:" + sub.ID, TargetLabel: label,
		Changes: changes, Origin: origin})
}

// assessmentTitle é o título da prova para o histórico; vazio se não carrega.
func (s *Service) assessmentTitle(ctx context.Context, tenantID, id string) string {
	if s.audit == nil || s.assessments == nil {
		return ""
	}
	a, err := s.assessments.FindAssessmentByID(ctx, tenantID, id)
	if err != nil {
		return ""
	}
	return a.Title
}
