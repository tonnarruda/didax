// Package intervention é a intervenção pedagógica (F2-08, PRD §7.3 e §7.4):
// o que a escola faz com um grupo de alunos em dificuldade numa ou mais
// habilidades. Junta o diagnóstico de origem (a foto), os alunos, as
// atividades, o responsável e a situação, e preserva o histórico: a foto
// nunca muda, e concluir ou cancelar não apaga nada.
package intervention

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Status é a situação da intervenção.
type Status string

const (
	// StatusActive: em andamento (nasce assim).
	StatusActive Status = "active"
	// StatusDone: concluída; é o que a reavaliação (F2-09) olha.
	StatusDone Status = "done"
	// StatusCanceled: cancelada; fica no histórico.
	StatusCanceled Status = "canceled"
)

// Valid diz se a situação existe.
func (s Status) Valid() bool {
	return s == StatusActive || s == StatusDone || s == StatusCanceled
}

// Limites.
const (
	MaxSkills = 3
	MaxNotes  = 2000
	MaxTitle  = 120
)

// Intervention é a intervenção pedagógica.
type Intervention struct {
	ID       string
	TenantID string
	ClassID  string
	Subject  string
	Title    string
	// SkillCodes são as habilidades trabalhadas.
	SkillCodes []string
	// StudentIDs são os alunos da intervenção (todos estavam sinalizados no
	// diagnóstico de origem).
	StudentIDs []string
	// Baseline é a foto do diagnóstico que motivou a intervenção. Não muda.
	Baseline *diagnosis.Snapshot
	// ActivityIDs são as atividades (avaliações) da intervenção.
	ActivityIDs []string
	// Notes é o que o professor planejou ou fez fora do Didax (aula de
	// reforço, agrupamento, conversa com a família...).
	Notes string
	// Plan é o plano da intervenção (Radar 4.1); nil quando não há.
	// SuggestionID é a sugestão da IA de onde ele partiu.
	Plan         *Plan
	SuggestionID string
	// ResponsibleID é quem conduz; CreatedBy, quem registrou.
	ResponsibleID   string
	ResponsibleName string
	CreatedBy       string
	Status          Status
	// ClosedAt é quando foi concluída ou cancelada.
	ClosedAt *time.Time
	// Final é a foto da evidência depois (F2-09), congelada ao concluir: o
	// resultado registrado não muda se notas forem corrigidas depois.
	// Reabrir descongela (nil); cancelar não congela.
	Final     *diagnosis.Snapshot
	CreatedAt time.Time
	UpdatedAt time.Time
}

// New cria a intervenção em andamento.
func New(id, tenantID string, baseline *diagnosis.Snapshot, students []string, title, notes string,
	responsibleID, responsibleName, createdBy string, now time.Time) (*Intervention, error) {
	if baseline == nil || baseline.ClassID == "" {
		return nil, lessonplan.Invalid("a intervenção precisa do diagnóstico de origem")
	}
	skills := unique(baseline.SkillCodes)
	if len(skills) == 0 || len(skills) > MaxSkills {
		return nil, lessonplan.Invalid("escolha de 1 a 3 habilidades", lessonplan.FieldError{Field: "skill_codes", Reason: "invalid"})
	}
	students = unique(students)
	if len(students) == 0 {
		return nil, lessonplan.Invalid("marque pelo menos um aluno", lessonplan.FieldError{Field: "student_ids", Reason: "required"})
	}
	flagged := map[string]bool{}
	for _, id := range baseline.StudentIDs() {
		flagged[id] = true
	}
	for _, id := range students {
		if !flagged[id] {
			return nil, lessonplan.Invalid("aluno sem dificuldade nem hipótese nestas habilidades",
				lessonplan.FieldError{Field: "student_ids", Reason: "not_flagged"})
		}
	}
	if strings.TrimSpace(responsibleID) == "" {
		return nil, lessonplan.Invalid("a intervenção precisa de um responsável", lessonplan.FieldError{Field: "responsible_id", Reason: "required"})
	}
	snap := baseline.Only(students, skills)
	it := &Intervention{
		ID: id, TenantID: tenantID, ClassID: baseline.ClassID, Subject: baseline.Subject,
		SkillCodes: skills, StudentIDs: students, Baseline: snap,
		ResponsibleID: responsibleID, ResponsibleName: responsibleName, CreatedBy: createdBy,
		Status: StatusActive, CreatedAt: now, UpdatedAt: now,
	}
	if err := it.SetText(title, notes, now); err != nil {
		return nil, err
	}
	return it, nil
}

// SetText troca o título e as anotações. Título vazio vira "Intervenção em
// <habilidades>".
func (it *Intervention) SetText(title, notes string, now time.Time) error {
	title = strings.Join(strings.Fields(title), " ")
	if title == "" {
		title = "Intervenção em " + strings.Join(it.SkillCodes, ", ")
	}
	if utf8.RuneCountInString(title) > MaxTitle {
		return lessonplan.Invalid("o título vai até 120 caracteres", lessonplan.FieldError{Field: "title", Reason: "too_long"})
	}
	notes = strings.TrimSpace(notes)
	if utf8.RuneCountInString(notes) > MaxNotes {
		return lessonplan.Invalid("as anotações vão até 2000 caracteres", lessonplan.FieldError{Field: "notes", Reason: "too_long"})
	}
	it.Title, it.Notes, it.UpdatedAt = title, notes, now
	return nil
}

// SetStatus muda a situação. Concluir e cancelar só a partir de "em
// andamento"; reabrir volta a "em andamento" e apaga a data de fechamento.
func (it *Intervention) SetStatus(to Status, now time.Time) error {
	if !to.Valid() {
		return lessonplan.Invalid("situação inválida", lessonplan.FieldError{Field: "status", Reason: "enum"})
	}
	if to == it.Status {
		return nil
	}
	if to != StatusActive && it.Status != StatusActive {
		return lessonplan.Invalid("reabra a intervenção antes de mudar a situação", lessonplan.FieldError{Field: "status", Reason: "not_active"})
	}
	it.Status = to
	if to == StatusActive {
		it.ClosedAt = nil
		it.Final = nil
	} else {
		t := now
		it.ClosedAt = &t
	}
	it.UpdatedAt = now
	return nil
}

// Freeze grava a foto do depois ao concluir.
func (it *Intervention) Freeze(final *diagnosis.Snapshot) {
	if it.Status == StatusDone {
		it.Final = final.Clone()
	}
}

// IsActive diz se está em andamento.
func (it *Intervention) IsActive() bool { return it.Status == StatusActive }

// AddActivity liga uma atividade; repetida não duplica. Intervenção fechada
// não recebe atividade nova.
func (it *Intervention) AddActivity(id string, now time.Time) error {
	if !it.IsActive() {
		return lessonplan.Invalid("a intervenção não está em andamento", lessonplan.FieldError{Field: "status", Reason: "not_active"})
	}
	for _, a := range it.ActivityIDs {
		if a == id {
			return nil
		}
	}
	it.ActivityIDs = append(it.ActivityIDs, id)
	it.UpdatedAt = now
	return nil
}

// RemoveActivity desliga a atividade (ela continua existindo).
func (it *Intervention) RemoveActivity(id string, now time.Time) bool {
	for i, a := range it.ActivityIDs {
		if a == id {
			it.ActivityIDs = append(it.ActivityIDs[:i:i], it.ActivityIDs[i+1:]...)
			it.UpdatedAt = now
			return true
		}
	}
	return false
}

// HasStudent diz se o aluno faz parte.
func (it *Intervention) HasStudent(id string) bool {
	for _, s := range it.StudentIDs {
		if s == id {
			return true
		}
	}
	return false
}

// HasSkill diz se a habilidade é trabalhada.
func (it *Intervention) HasSkill(code string) bool {
	for _, s := range it.SkillCodes {
		if s == code {
			return true
		}
	}
	return false
}

func unique(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, v := range in {
		v = strings.TrimSpace(v)
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}
