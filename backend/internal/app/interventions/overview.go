package interventions

import (
	"context"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/analytics"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// OverviewFilter recorta a Visão geral. Period vazio é o período de hoje.
type OverviewFilter struct {
	Period  string
	ClassID string
	Subject string
}

// Action é o que fazer primeiro: uma habilidade numa turma e disciplina, com
// os alunos em dificuldade sem intervenção. É o recorte de uma intervenção.
type Action struct {
	SkillCode   string `json:"skill_code"`
	Description string `json:"description,omitempty"`
	ClassID     string `json:"class_id"`
	ClassName   string `json:"class_name"`
	Subject     string `json:"subject"`
	// Enrolled são os alunos da turma; Severe, os com acerto abaixo de 25%.
	Enrolled int              `json:"enrolled"`
	Severe   int              `json:"severe"`
	Students []PendingStudent `json:"students"`
}

// OverviewSkill é uma habilidade com aluno em dificuldade, com ou sem
// intervenção.
type OverviewSkill struct {
	SkillCode   string `json:"skill_code"`
	Description string `json:"description,omitempty"`
	Subject     string `json:"subject"`
	Students    int    `json:"students"`
	Severe      int    `json:"severe"`
	Evaluated   int    `json:"evaluated"`
	Enrolled    int    `json:"enrolled"`
}

// Overview é a Visão geral do Radar numa resposta só: tudo sai da mesma
// leitura, então os cartões e as listas não discordam.
type Overview struct {
	UpdatedAt time.Time             `json:"updated_at"`
	Period    analytics.PeriodRef   `json:"period"`
	Periods   []analytics.PeriodRef `json:"periods"`
	Options   analytics.Options     `json:"options"`
	// CurrentPeriod é o período de hoje, para o filtro marcar.
	CurrentPeriod string `json:"current_period"`
	// NewThisWeek: com dificuldade agora e sem nenhuma há sete dias.
	NewThisWeek int `json:"new_this_week"`
	// Priority é a maior entre os alunos com dificuldade; vazia sem nenhum.
	Priority diagnosis.Priority `json:"priority,omitempty"`
	Pending  *PendingResult     `json:"pending"`
	Effect   *EffectResult      `json:"effect"`
	Actions  []Action           `json:"actions"`
	Gaps     []analytics.Gap    `json:"gaps"`
	Skills   []OverviewSkill    `json:"skills"`
}

// severe usa o corte que a prioridade já usa.
func severe(st analytics.AttentionStudent) bool {
	return slices.Contains(st.PriorityReasons, "low_percent")
}

// Overview monta a Visão geral no recorte do ator, o mesmo de Pending e Effect.
func (s *Service) Overview(ctx context.Context, actor lessonplan.Actor, f OverviewFilter) (*Overview, error) {
	if err := s.canView(actor); err != nil {
		return nil, err
	}
	f = OverviewFilter{Period: strings.TrimSpace(f.Period), ClassID: strings.TrimSpace(f.ClassID), Subject: strings.TrimSpace(f.Subject)}
	att, err := s.diag.Attention(ctx, actor, analytics.AttentionQuery{DiagnosisQuery: analytics.DiagnosisQuery{
		Period: f.Period, ClassID: f.ClassID, Subject: f.Subject, Current: true,
	}})
	if err != nil {
		return nil, err
	}
	pending, err := s.pendingFrom(ctx, actor, att)
	if err != nil {
		return nil, err
	}
	effect, err := s.Effect(ctx, actor, EffectFilter{Period: att.Period.ID, ClassID: f.ClassID, Subject: f.Subject})
	if err != nil {
		return nil, err
	}
	res := &Overview{UpdatedAt: att.UpdatedAt, Period: att.Period, Periods: att.Periods, Options: att.Options, CurrentPeriod: att.CurrentPeriod, NewThisWeek: att.Coverage.New,
		Pending: pending, Effect: effect, Actions: []Action{}, Gaps: att.Gaps, Skills: []OverviewSkill{}}

	rank := map[diagnosis.Priority]int{diagnosis.PriorityLow: 1, diagnosis.PriorityMedium: 2, diagnosis.PriorityHigh: 3}
	for _, g := range att.Groups {
		row := OverviewSkill{SkillCode: g.SkillCode, Description: g.Description, Evaluated: g.Evaluated, Enrolled: g.Enrolled}
		for _, st := range g.Students {
			if !st.Current || st.Status != diagnosis.StatusDifficulty {
				continue
			}
			row.Students++
			if row.Subject == "" || st.Subject < row.Subject {
				row.Subject = st.Subject
			}
			if severe(st) {
				row.Severe++
			}
			if rank[st.Priority] > rank[res.Priority] {
				res.Priority = st.Priority
			}
		}
		if row.Students > 0 {
			res.Skills = append(res.Skills, row)
		}
	}
	sort.SliceStable(res.Skills, func(i, j int) bool {
		a, b := res.Skills[i], res.Skills[j]
		if a.Students != b.Students {
			return a.Students > b.Students
		}
		return a.Severe > b.Severe
	})

	type key struct{ skill, class, subject string }
	at := map[key]int{}
	for _, g := range pending.Skills {
		for _, st := range g.Students {
			k := key{g.SkillCode, st.ClassID, st.Subject}
			i, ok := at[k]
			if !ok {
				i = len(res.Actions)
				at[k] = i
				res.Actions = append(res.Actions, Action{SkillCode: g.SkillCode, Description: g.Description, ClassID: st.ClassID,
					ClassName: st.ClassName, Subject: st.Subject, Enrolled: att.Coverage.ByClass[st.ClassID]})
			}
			a := &res.Actions[i]
			a.Students = append(a.Students, st)
			if st.Severe {
				a.Severe++
			}
		}
	}
	// Primeiro quem tem mais aluno em dificuldade severa, depois mais alunos.
	sort.SliceStable(res.Actions, func(i, j int) bool {
		a, b := res.Actions[i], res.Actions[j]
		if a.Severe != b.Severe {
			return a.Severe > b.Severe
		}
		if len(a.Students) != len(b.Students) {
			return len(a.Students) > len(b.Students)
		}
		if a.ClassName != b.ClassName {
			return a.ClassName < b.ClassName
		}
		return a.SkillCode < b.SkillCode
	})
	return res, nil
}
