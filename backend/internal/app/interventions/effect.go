package interventions

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/analytics"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// StalledAfter: intervenção em andamento sem nenhum movimento há este tempo
// está parada. É o prazo que o Letramento já usa.
const StalledAfter = 21 * 24 * time.Hour

// Result é o resultado de um aluno numa habilidade, na leitura da gestão
// (F-06). Melhora isolada e pouca evidência caem em "sem evidência suficiente"
// e nunca somam como melhora (F06-2).
type Result string

const (
	ResultReached      Result = "reached"
	ResultImproved     Result = "improved"
	ResultUnchanged    Result = "unchanged"
	ResultWorse        Result = "worse"
	ResultInsufficient Result = "insufficient_evidence"
)

func resultOf(o diagnosis.Outcome) Result {
	switch o {
	case diagnosis.OutcomeReached:
		return ResultReached
	case diagnosis.OutcomeImproving:
		return ResultImproved
	case diagnosis.OutcomeUnchanged:
		return ResultUnchanged
	case diagnosis.OutcomeWorse:
		return ResultWorse
	}
	return ResultInsufficient
}

// EffectCounts soma pares aluno e habilidade.
type EffectCounts struct {
	Total        int `json:"total"`
	Reached      int `json:"reached"`
	Improved     int `json:"improved"`
	Unchanged    int `json:"unchanged"`
	Worse        int `json:"worse"`
	Insufficient int `json:"insufficient_evidence"`
}

func (c *EffectCounts) add(r Result) {
	c.Total++
	switch r {
	case ResultReached:
		c.Reached++
	case ResultImproved:
		c.Improved++
	case ResultUnchanged:
		c.Unchanged++
	case ResultWorse:
		c.Worse++
	default:
		c.Insufficient++
	}
}

// EffectGroup é a mesma soma numa turma, disciplina ou habilidade. Não há
// quebra por professor (F06-5).
type EffectGroup struct {
	Key    string       `json:"key"`
	Label  string       `json:"label"`
	Counts EffectCounts `json:"counts"`
}

// EffectPair é um aluno numa habilidade de uma intervenção concluída.
type EffectPair struct {
	InterventionID string `json:"intervention_id"`
	Title          string `json:"title"`
	StudentID      string `json:"student_id"`
	StudentName    string `json:"student_name"`
	ClassID        string `json:"class_id"`
	ClassName      string `json:"class_name"`
	Subject        string `json:"subject"`
	SkillCode      string `json:"skill_code"`
	Result         Result `json:"result"`
}

// EffectIntervention é uma intervenção na lista por trás de um número.
type EffectIntervention struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	ClassID    string    `json:"class_id"`
	ClassName  string    `json:"class_name"`
	Subject    string    `json:"subject"`
	SkillCodes []string  `json:"skill_codes"`
	Students   int       `json:"students"`
	State      string    `json:"state"`
	LastMoveAt time.Time `json:"last_move_at"`
	IdleDays   int       `json:"idle_days"`
}

// Situações de EffectIntervention. A parada também está em andamento.
const (
	EffectActive  = "active"
	EffectStalled = "stalled"
	EffectDone    = "done"
)

// EffectResult é a resposta. Pairs e Interventions são as listas que cada
// número abre.
type EffectResult struct {
	UpdatedAt time.Time           `json:"updated_at"`
	Period    analytics.PeriodRef `json:"period"`
	Active    int                 `json:"active"`
	Stalled   int                 `json:"stalled"`
	Done      int                 `json:"done"`
	// StudentsActive e ClassesActive são os alunos e as turmas das
	// intervenções em andamento, uma vez cada.
	StudentsActive int                  `json:"students_active"`
	ClassesActive  int                  `json:"classes_active"`
	Counts         EffectCounts         `json:"counts"`
	Classes        []EffectGroup        `json:"classes"`
	Subjects       []EffectGroup        `json:"subjects"`
	Skills         []EffectGroup        `json:"skills"`
	Pairs          []EffectPair         `json:"pairs"`
	Interventions  []EffectIntervention `json:"interventions"`
}

// EffectFilter recorta o efeito.
type EffectFilter struct {
	Period  string
	ClassID string
	Subject string
}

// Effect soma o antes e depois das intervenções que o ator acompanha (F-06).
// As em andamento são as de agora; as concluídas, as encerradas no período,
// com o resultado congelado na conclusão (F06-4).
func (s *Service) Effect(ctx context.Context, actor lessonplan.Actor, f EffectFilter) (*EffectResult, error) {
	if err := s.canView(actor); err != nil {
		return nil, err
	}
	period, in, err := s.diag.PeriodFilter(ctx, actor, strings.TrimSpace(f.Period))
	if err != nil {
		return nil, err
	}
	all, err := s.classes.ListClasses(ctx, actor.TenantID, "")
	if err != nil {
		return nil, err
	}
	classes, ids := map[string]*classroom.Class{}, []string{}
	for _, c := range all {
		if s.viewClass(actor, c) && (f.ClassID == "" || c.ID == f.ClassID) {
			classes[c.ID] = c
			ids = append(ids, c.ID)
		}
	}
	list, err := s.repo.ListInterventions(ctx, actor.TenantID, ports.InterventionFilter{ClassIDs: ids})
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	res := &EffectResult{UpdatedAt: now.UTC(), Period: period, Pairs: []EffectPair{}, Interventions: []EffectIntervention{}}
	kept, active := []*intervention.Intervention{}, []*intervention.Intervention{}
	for _, it := range list {
		if f.Subject != "" && !classroom.SameSubject(f.Subject, it.Subject) {
			continue
		}
		switch {
		case it.IsActive():
			active = append(active, it)
		case it.Status != intervention.StatusDone || it.ClosedAt == nil || !in(*it.ClosedAt):
			continue
		}
		kept = append(kept, it)
	}
	moved, err := s.lastMoves(ctx, actor.TenantID, active)
	if err != nil {
		return nil, err
	}
	byClass, bySubject, bySkill := map[string]*EffectGroup{}, map[string]*EffectGroup{}, map[string]*EffectGroup{}
	add := func(m map[string]*EffectGroup, key, label string, r Result) {
		if m[key] == nil {
			m[key] = &EffectGroup{Key: key, Label: label}
		}
		m[key].Counts.add(r)
	}
	students, inClasses := map[string]bool{}, map[string]bool{}
	for _, it := range kept {
		c := classes[it.ClassID]
		names, visible := map[string]string{}, []string{}
		for _, st := range c.Students {
			names[st.ID] = st.Name
		}
		for _, id := range it.StudentIDs {
			if !c.IsAnonymized(id) {
				visible = append(visible, id)
			}
		}
		row := EffectIntervention{ID: it.ID, Title: it.Title, ClassID: c.ID, ClassName: c.Name, Subject: it.Subject,
			SkillCodes: append([]string{}, it.SkillCodes...), Students: len(visible), State: EffectDone, LastMoveAt: it.UpdatedAt}
		if it.IsActive() {
			row.State, row.LastMoveAt = EffectActive, moved[it.ID]
			idle := now.Sub(row.LastMoveAt)
			row.IdleDays = max(0, int(idle.Hours()/24))
			res.Active++
			inClasses[c.ID] = true
			for _, id := range visible {
				students[id] = true
			}
			if idle > StalledAfter {
				row.State = EffectStalled
				res.Stalled++
			}
			res.Interventions = append(res.Interventions, row)
			continue
		}
		res.Done++
		res.Interventions = append(res.Interventions, row)
		for _, ch := range diagnosis.Compare(it.Baseline.Only(visible, it.SkillCodes), it.Final.Only(visible, it.SkillCodes)).Changes {
			r := resultOf(ch.Outcome)
			name := names[ch.StudentID]
			if name == "" {
				name = "Aluno fora da turma"
			}
			res.Pairs = append(res.Pairs, EffectPair{InterventionID: it.ID, Title: it.Title, StudentID: ch.StudentID, StudentName: name,
				ClassID: c.ID, ClassName: c.Name, Subject: it.Subject, SkillCode: ch.SkillCode, Result: r})
			res.Counts.add(r)
			add(byClass, c.ID, c.Name, r)
			add(bySubject, classroom.SubjectKey(it.Subject), it.Subject, r)
			label := ch.SkillCode
			if s.catalog != nil {
				if _, d, ok := s.catalog.SkillDescription(ch.SkillCode); ok {
					label = d
				}
			}
			add(bySkill, ch.SkillCode, label, r)
		}
	}
	res.StudentsActive, res.ClassesActive = len(students), len(inClasses)
	res.Classes, res.Subjects, res.Skills = sortedGroups(byClass), sortedGroups(bySubject), sortedGroups(bySkill)
	return res, nil
}

// Section é o efeito no relatório executivo, com os números da tela (8.4).
func (r *EffectResult) Section() analytics.ExecutiveSection {
	out := analytics.ExecutiveSection{Title: "Efeito das intervenções", Empty: "Nenhuma intervenção concluída neste período.",
		Columns: []string{"Turma", "Atingiram o critério", "Melhoraram depois", "Sem mudança", "Pioraram", "Sem evidência suficiente"},
		Lead:    fmt.Sprintf("Em andamento: %d. Paradas, sem movimento há mais de %d dias: %d. Concluídas no período: %d.", r.Active, int(StalledAfter.Hours()/24), r.Stalled, r.Done)}
	row := func(label string, c EffectCounts) []string {
		return []string{label, strconv.Itoa(c.Reached), strconv.Itoa(c.Improved), strconv.Itoa(c.Unchanged), strconv.Itoa(c.Worse), strconv.Itoa(c.Insufficient)}
	}
	for _, g := range r.Classes {
		out.Rows = append(out.Rows, row(g.Label, g.Counts))
	}
	if len(out.Rows) > 0 {
		out.Rows = append(out.Rows, row("Total", r.Counts))
		out.Lead += " Cada resultado é um aluno numa habilidade, comparando antes e depois da intervenção. Mostra o que mudou depois, não prova o motivo."
	}
	return out
}

// lastMoves é o último movimento de cada intervenção: registro ou edição,
// correção de uma atividade dela, ou resposta de uma investigação ligada.
func (s *Service) lastMoves(ctx context.Context, tenantID string, list []*intervention.Intervention) (map[string]time.Time, error) {
	out := map[string]time.Time{}
	owner, ids := map[string]string{}, []string{}
	for _, it := range list {
		out[it.ID] = it.UpdatedAt
		for _, a := range it.ActivityIDs {
			owner[a] = it.ID
			ids = append(ids, a)
		}
	}
	touch := func(id string, at time.Time) {
		if at.After(out[id]) {
			out[id] = at
		}
	}
	if s.facts != nil && len(ids) > 0 {
		facts, err := s.facts.ListSkillFacts(ctx, tenantID, ports.SkillFactFilter{AssessmentIDs: ids})
		if err != nil {
			return nil, err
		}
		for _, f := range facts {
			touch(owner[f.AssessmentID], f.GradedAt)
		}
	}
	rounds, err := s.rounds(ctx, tenantID, list)
	if err != nil {
		return nil, err
	}
	for id, xs := range rounds {
		if _, ok := out[id]; !ok {
			continue
		}
		for _, x := range xs {
			touch(id, x.UpdatedAt)
		}
	}
	return out, nil
}

// sortedGroups vem em ordem de nome: não é ranking.
func sortedGroups(m map[string]*EffectGroup) []EffectGroup {
	out := make([]EffectGroup, 0, len(m))
	for _, g := range m {
		out = append(out, *g)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Label != out[j].Label {
			return out[i].Label < out[j].Label
		}
		return out[i].Key < out[j].Key
	})
	return out
}
