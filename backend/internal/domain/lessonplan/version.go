package lessonplan

import (
	"strings"
	"time"
)

// Motivos de versão. Aparecem no histórico para explicar cada snapshot.
const (
	ReasonCreated    = "created"
	ReasonUpdated    = "updated"
	ReasonPublished  = "published"
	ReasonApproved   = "approved"
	ReasonDuplicated = "duplicated"
	reasonRestored   = "restored:"
	reasonAI         = "ai:"
	// ReasonAdapted marca a versão adaptada criada a partir de outro plano (P3.3).
	ReasonAdapted = "adapted"
	// ReasonSequenced marca o rascunho criado pela sequência da unidade (P1.2).
	ReasonSequenced = "sequenced"
	// ReasonCompleted marca o plano completo gerado sobre um rascunho (P1.2).
	ReasonCompleted = reasonAI + "complete"
)

// ReasonRestored monta o motivo de uma restauração de versão — FR-16.
func ReasonRestored(from int) string { return reasonRestored + itoa(from) }

// ReasonAI monta o motivo de uma alteração feita por IA — FR-31, FR-32.
func ReasonAI(action AIAction) string { return reasonAI + string(action) }

// Author identifica quem produziu a versão.
type Author struct {
	UserID string
	Name   string
	Role   Role
}

// Version é o snapshot imutável de um plano — FR-14, BR-09.
type Version struct {
	ID        string
	PlanID    string
	TenantID  string
	Number    int
	Status    Status
	Info      Info
	Content   Content
	Reason    string
	Author    Author
	CreatedAt time.Time
}

// NewVersion monta o snapshot da versão seguinte do plano.
func NewVersion(id string, p *Plan, number int, reason string, actor Actor, now time.Time) *Version {
	return &Version{
		ID:       id,
		PlanID:   p.ID,
		TenantID: p.TenantID,
		Number:   number,
		Status:   p.Status,
		Info:     p.Info.Clone(),
		Content:  p.Content.Clone(),
		Reason:   reason,
		Author: Author{
			UserID: actor.UserID,
			Name:   actor.Name,
			Role:   actor.Role,
		},
		CreatedAt: now,
	}
}

// Snapshot devolve o par versionável da versão.
func (v *Version) Snapshot() Snapshot {
	return Snapshot{Info: v.Info.Clone(), Content: v.Content.Clone()}
}

// ------------------------------------------------------------------- diff ----

// Change é um campo que difere entre duas versões — FR-17.
type Change struct {
	Field  string
	Before any
	After  any
}

// DiffSnapshots compara dois snapshots e devolve os campos que diferem.
//
// Listas de texto e de referências BNCC são comparadas inteiras (um Change com
// as duas listas), porque um diff item a item de lista reordenável produz ruído
// sem valor para o professor. Etapas e atividades, que têm identidade posicional
// e campos internos, são comparadas elemento a elemento.
func DiffSnapshots(from, to Snapshot) []Change {
	var out []Change

	add := func(field string, before, after any) {
		out = append(out, Change{Field: field, Before: before, After: after})
	}

	// Informações gerais.
	if from.Info.Title != to.Info.Title {
		add("info.title", from.Info.Title, to.Info.Title)
	}
	if from.Info.Subject != to.Info.Subject {
		add("info.subject", from.Info.Subject, to.Info.Subject)
	}
	if from.Info.Grade != to.Info.Grade {
		add("info.grade", from.Info.Grade, to.Info.Grade)
	}
	if !equalStrings(from.Info.ClassIDs, to.Info.ClassIDs) {
		add("info.class_ids", from.Info.ClassIDs, to.Info.ClassIDs)
	}
	if from.Info.DurationMinutes != to.Info.DurationMinutes {
		add("info.duration_minutes", from.Info.DurationMinutes, to.Info.DurationMinutes)
	}

	// Conteúdo: campos de texto.
	if from.Content.Syllabus != to.Content.Syllabus {
		add("content.syllabus", from.Content.Syllabus, to.Content.Syllabus)
	}
	if from.Content.Methodology != to.Content.Methodology {
		add("content.methodology", from.Content.Methodology, to.Content.Methodology)
	}
	if from.Content.Homework != to.Content.Homework {
		add("content.homework", from.Content.Homework, to.Content.Homework)
	}
	if from.Content.Notes != to.Content.Notes {
		add("content.notes", from.Content.Notes, to.Content.Notes)
	}

	// Conteúdo: listas comparadas inteiras.
	if !equalStrings(from.Content.Objectives, to.Content.Objectives) {
		add("content.objectives", from.Content.Objectives, to.Content.Objectives)
	}
	if !equalStrings(from.Content.Resources, to.Content.Resources) {
		add("content.resources", from.Content.Resources, to.Content.Resources)
	}
	if !equalStrings(from.Content.Assessment, to.Content.Assessment) {
		add("content.assessment", from.Content.Assessment, to.Content.Assessment)
	}
	if !equalRefs(from.Content.Competencies, to.Content.Competencies) {
		add("content.competencies", from.Content.Competencies, to.Content.Competencies)
	}
	if !equalRefs(from.Content.Skills, to.Content.Skills) {
		add("content.skills", from.Content.Skills, to.Content.Skills)
	}

	out = append(out, diffStages(from.Content.Stages, to.Content.Stages)...)
	out = append(out, diffActivities(from.Content.Activities, to.Content.Activities)...)
	out = append(out, diffAnnual(from.Content.Annual, to.Content.Annual)...)

	return out
}

func diffStages(from, to []Stage) []Change {
	var out []Change
	for i := 0; i < max(len(from), len(to)); i++ {
		path := indexed("content.stages", i)
		switch {
		case i >= len(from):
			out = append(out, Change{Field: path, Before: nil, After: to[i]})
		case i >= len(to):
			out = append(out, Change{Field: path, Before: from[i], After: nil})
		default:
			a, b := from[i], to[i]
			if a.Name != b.Name {
				out = append(out, Change{Field: path + ".name", Before: a.Name, After: b.Name})
			}
			if a.DurationMinutes != b.DurationMinutes {
				out = append(out, Change{
					Field:  path + ".duration_minutes",
					Before: a.DurationMinutes, After: b.DurationMinutes,
				})
			}
			if a.Description != b.Description {
				out = append(out, Change{
					Field:  path + ".description",
					Before: a.Description, After: b.Description,
				})
			}
			if a.TeacherScript != b.TeacherScript {
				out = append(out, Change{Field: path + ".teacher_script", Before: a.TeacherScript, After: b.TeacherScript})
			}
			if a.StudentAction != b.StudentAction {
				out = append(out, Change{Field: path + ".student_action", Before: a.StudentAction, After: b.StudentAction})
			}
			if strings.Join(a.Skills, ",") != strings.Join(b.Skills, ",") {
				out = append(out, Change{Field: path + ".skills", Before: a.Skills, After: b.Skills})
			}
		}
	}
	return out
}

func diffActivities(from, to []Activity) []Change {
	var out []Change
	for i := 0; i < max(len(from), len(to)); i++ {
		path := indexed("content.activities", i)
		switch {
		case i >= len(from):
			out = append(out, Change{Field: path, Before: nil, After: to[i]})
		case i >= len(to):
			out = append(out, Change{Field: path, Before: from[i], After: nil})
		default:
			a, b := from[i], to[i]
			if a.Title != b.Title {
				out = append(out, Change{Field: path + ".title", Before: a.Title, After: b.Title})
			}
			if a.Description != b.Description {
				out = append(out, Change{
					Field:  path + ".description",
					Before: a.Description, After: b.Description,
				})
			}
			if a.DurationMinutes != b.DurationMinutes {
				out = append(out, Change{
					Field:  path + ".duration_minutes",
					Before: a.DurationMinutes, After: b.DurationMinutes,
				})
			}
		}
	}
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func equalRefs(a, b []BNCCRef) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
