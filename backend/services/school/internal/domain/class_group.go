package domain

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/shared/errs"
)

// Limites da FR-41 e da FR-42.
const (
	MaxClassGroupNameLength = 60
	MaxWeeklyLessons        = 20
)

// Shift é o turno da turma (FR-42).
type Shift string

// Turnos.
const (
	ShiftMorning   Shift = "MORNING"
	ShiftAfternoon Shift = "AFTERNOON"
	ShiftEvening   Shift = "EVENING"
	ShiftFullTime  Shift = "FULL_TIME"
)

// Valid diz se s é um turno conhecido.
func (s Shift) Valid() bool {
	switch s {
	case ShiftMorning, ShiftAfternoon, ShiftEvening, ShiftFullTime:
		return true
	}
	return false
}

// ClassGroupStatus é o status da turma.
type ClassGroupStatus string

// Status da turma.
const (
	ClassGroupActive   ClassGroupStatus = "ACTIVE"
	ClassGroupArchived ClassGroupStatus = "ARCHIVED"
)

// Valid diz se s é um status conhecido.
func (s ClassGroupStatus) Valid() bool { return s == ClassGroupActive || s == ClassGroupArchived }

// ClassGroup é uma turma de sch_class_groups. A turma é da escola, nunca de um
// professor (SPEC-003 §2).
type ClassGroup struct {
	ID             string
	SchoolID       string
	AcademicYearID string
	GradeLevelID   string
	Name           string
	NameKey        string
	Shift          Shift
	Status         ClassGroupStatus
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// NameKey é a chave de unicidade do nome (D-26): sem espaços nas pontas,
// espaços internos reduzidos e minúsculo. "6º A" e " 6º  a" dão a mesma chave.
func NameKey(name string) string { return strings.ToLower(collapseSpaces(name)) }

func checkClassGroupName(f *errs.Fields, raw string) string {
	n := collapseSpaces(raw)
	switch count := utf8.RuneCountInString(n); {
	case count == 0:
		f.Add("name", errs.ReasonRequired)
	case count > MaxClassGroupNameLength:
		f.Add("name", errs.ReasonTooLong)
	}
	return n
}

func checkShift(f *errs.Fields, s Shift) {
	switch {
	case s == "":
		f.Add("shift", errs.ReasonRequired)
	case !s.Valid():
		f.Add("shift", errs.ReasonNotAllowed)
	}
}

// NewClassGroupInput são os dados da turma na criação (FR-41). As disciplinas
// vêm à parte, por CheckSubjectRequests e PlanSubjects.
type NewClassGroupInput struct {
	ID             string
	SchoolID       string
	AcademicYearID string
	GradeLevelID   string
	Name           string
	Shift          Shift
}

// NewClassGroup valida nome e turno (FR-42) e devolve a turma ACTIVE com o
// nameKey calculado. Ano e série são conferidos pelo caso de uso.
func NewClassGroup(in NewClassGroupInput, now time.Time) (ClassGroup, error) {
	var f errs.Fields
	f.Check(in.AcademicYearID != "", "academicYearId", errs.ReasonRequired)
	f.Check(in.GradeLevelID != "", "gradeLevelId", errs.ReasonRequired)
	name := checkClassGroupName(&f, in.Name)
	checkShift(&f, in.Shift)
	if err := f.Err(); err != nil {
		return ClassGroup{}, err
	}
	return ClassGroup{
		ID: in.ID, SchoolID: in.SchoolID, AcademicYearID: in.AcademicYearID, GradeLevelID: in.GradeLevelID,
		Name: name, NameKey: NameKey(name), Shift: in.Shift, Status: ClassGroupActive,
		CreatedAt: now, UpdatedAt: now,
	}, nil
}

// ClassGroupChange é o PATCH da turma (FR-47). Campos nil não mudam.
type ClassGroupChange struct {
	Name   *string
	Shift  *Shift
	Status *ClassGroupStatus
}

// Apply valida e aplica a alteração. A permissão (arquivar só SCHOOL_ADMIN) é
// conferida antes, por CanChangeClassGroup; a unicidade, pelo store.
func (cg *ClassGroup) Apply(ch ClassGroupChange, now time.Time) error {
	if ch.Name == nil && ch.Shift == nil && ch.Status == nil {
		return errs.NewInvalid("body", errs.ReasonRequired)
	}
	var f errs.Fields
	name, shift, status := cg.Name, cg.Shift, cg.Status
	if ch.Name != nil {
		name = checkClassGroupName(&f, *ch.Name)
	}
	if ch.Shift != nil {
		shift = *ch.Shift
		checkShift(&f, shift)
	}
	if ch.Status != nil {
		status = *ch.Status
		f.Check(status.Valid(), "status", errs.ReasonNotAllowed)
	}
	if err := f.Err(); err != nil {
		return err
	}
	cg.Name, cg.NameKey, cg.Shift, cg.Status, cg.UpdatedAt = name, NameKey(name), shift, status, now
	return nil
}

// AllowsSubjectChanges aplica a FR-46: turma arquivada não muda de disciplinas.
func (cg ClassGroup) AllowsSubjectChanges() error {
	if cg.Status == ClassGroupArchived {
		return errs.NewConflict("turma arquivada: desarquive antes de mudar as disciplinas")
	}
	return nil
}

// ClassGroupSubject é uma disciplina da turma de sch_class_group_subjects.
// Disciplina retirada fica IsActive=false, nunca é apagada (D-24).
type ClassGroupSubject struct {
	ID            string
	SchoolID      string
	ClassGroupID  string
	SubjectID     string
	TeacherUserID string // vazio = sem professor
	WeeklyLessons int
	IsActive      bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// SubjectRequest é uma disciplina pedida no POST ou no PUT (FR-41, FR-46).
// WeeklyLessons nil = usar o padrão da matriz.
type SubjectRequest struct {
	SubjectID     string
	TeacherUserID string
	WeeklyLessons *int
}

// ReasonDuplicate marca disciplina repetida no pedido (AC-46).
const ReasonDuplicate = "duplicate"

// CheckSubjectRequests confere o formato das disciplinas pedidas (FR-41):
// subjectId obrigatório, sem repetição e weeklyLessons de 0 a 20. Matriz e
// professor dependem de outros serviços e são conferidos pelo caso de uso.
// Os erros saem por posição: subjects[2].subjectId.
func CheckSubjectRequests(reqs []SubjectRequest) error {
	var f errs.Fields
	seen := make(map[string]bool, len(reqs))
	for i, r := range reqs {
		field := func(name string) string { return fmt.Sprintf("subjects[%d].%s", i, name) }
		switch {
		case r.SubjectID == "":
			f.Add(field("subjectId"), errs.ReasonRequired)
		case seen[r.SubjectID]:
			f.Add(field("subjectId"), ReasonDuplicate)
		}
		seen[r.SubjectID] = true
		if r.WeeklyLessons != nil {
			f.Check(*r.WeeklyLessons >= 0 && *r.WeeklyLessons <= MaxWeeklyLessons, field("weeklyLessons"), errs.ReasonOutOfRange)
		}
	}
	return f.Err()
}

// ResolvedSubject é uma disciplina pedida já validada, com a carga semanal
// definida (a pedida ou a padrão da matriz).
type ResolvedSubject struct {
	SubjectID     string
	TeacherUserID string
	WeeklyLessons int
}

// SubjectPlan é o resultado de PlanSubjects.
type SubjectPlan struct {
	// Upserts são os registros criados ou alterados, para o store gravar.
	Upserts []ClassGroupSubject
	// Active é o conjunto ativo resultante, na ordem do pedido.
	Active []ClassGroupSubject
}

// ActiveSubjectIDs são as disciplinas ativas, na ordem do pedido (payload do
// ClassGroupSubjectsUpdated).
func (p SubjectPlan) ActiveSubjectIDs() []string {
	ids := make([]string, len(p.Active))
	for i, s := range p.Active {
		ids[i] = s.SubjectID
	}
	return ids
}

// PlanSubjects substitui o conjunto ativo de disciplinas da turma (FR-46):
// o que está no pedido fica ativo, com professor e carga do pedido; o que era
// ativo e saiu do pedido fica inativo; disciplina que volta reativa o mesmo
// registro, com o mesmo ID (D-24). Registro sem mudança não entra em Upserts.
// Na criação da turma, existing é vazio.
func PlanSubjects(cg ClassGroup, existing []ClassGroupSubject, desired []ResolvedSubject, now time.Time, newID func() string) SubjectPlan {
	bySubject := make(map[string]ClassGroupSubject, len(existing))
	for _, e := range existing {
		bySubject[e.SubjectID] = e
	}
	wanted := make(map[string]bool, len(desired))
	var plan SubjectPlan
	for _, d := range desired {
		wanted[d.SubjectID] = true
		cur, found := bySubject[d.SubjectID]
		if !found {
			cur = ClassGroupSubject{
				ID: newID(), SchoolID: cg.SchoolID, ClassGroupID: cg.ID, SubjectID: d.SubjectID, CreatedAt: now,
			}
		}
		changed := !found || !cur.IsActive || cur.TeacherUserID != d.TeacherUserID || cur.WeeklyLessons != d.WeeklyLessons
		cur.TeacherUserID, cur.WeeklyLessons, cur.IsActive = d.TeacherUserID, d.WeeklyLessons, true
		if changed {
			cur.UpdatedAt = now
			plan.Upserts = append(plan.Upserts, cur)
		}
		plan.Active = append(plan.Active, cur)
	}
	for _, e := range existing {
		if e.IsActive && !wanted[e.SubjectID] {
			e.IsActive, e.UpdatedAt = false, now
			plan.Upserts = append(plan.Upserts, e)
		}
	}
	return plan
}
