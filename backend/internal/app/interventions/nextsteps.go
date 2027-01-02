package interventions

import (
	"context"
	"slices"
	"sort"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/tonnarruda/didax/backend/internal/app/analytics"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/nextstep"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Próximo passo de cada turma (F-03 do PRD de acessos): junta correções,
// alunos sem intervenção (F-02), intervenções e avaliações do período, por
// turma e disciplina do professor. A escolha é de nextstep.Choose.

// WithSnoozes liga os passos adiados pelo professor (F03-5).
func (s *Service) WithSnoozes(r ports.NextStepSnoozeRepository) *Service {
	s.snoozes = r
	return s
}

// SkillCount é uma habilidade com alunos sem intervenção.
type SkillCount struct {
	SkillCode string `json:"skill_code"`
	Students  int    `json:"students"`
}

// StepIntervention é a intervenção de que o passo trata.
type StepIntervention struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	SkillCodes []string `json:"skill_codes"`
	Students   int      `json:"students"`
	// WithResult são os alunos com nota depois da abertura.
	WithResult int `json:"with_result"`
	// DraftID é a atividade em rascunho: ela existe, e falta publicar.
	DraftID string `json:"draft_id,omitempty"`
}

// Step é uma situação da turma com os números usados na escolha (F03-2). Só
// vêm os campos da situação.
type Step struct {
	Kind nextstep.Kind `json:"kind"`
	// correct: as entregas sem correção e as avaliações delas, da mais antiga
	// para a mais nova. Em assess, as provas publicadas ainda sem entrega.
	Ungraded    int                            `json:"ungraded,omitempty"`
	Assessments []analytics.UngradedAssessment `json:"assessments,omitempty"`
	// intervene: a habilidade com mais alunos, os alunos dela e as outras.
	// StudentsTotal conta os alunos de todas, uma vez cada.
	Skill         *PendingSkill `json:"skill,omitempty"`
	OtherSkills   []SkillCount  `json:"other_skills,omitempty"`
	StudentsTotal int           `json:"students_total,omitempty"`
	// check_result e create_activity: a intervenção aberta há mais tempo e
	// quantas outras estão na mesma situação.
	Intervention       *StepIntervention `json:"intervention,omitempty"`
	OtherInterventions int               `json:"other_interventions,omitempty"`
	// Until é até quando o passo está adiado.
	Until *time.Time `json:"until,omitempty"`
}

// NextStep é a linha de uma turma e disciplina.
type NextStep struct {
	ClassID   string `json:"class_id"`
	ClassName string `json:"class_name"`
	Grade     string `json:"grade"`
	Subject   string `json:"subject"`
	Students  int    `json:"students"`
	// PublishedInPeriod e GradedInPeriod são avaliações do período atual.
	PublishedInPeriod int `json:"published_in_period"`
	GradedInPeriod    int `json:"graded_in_period"`
	// Waiting são os alunos com intervenção concluída que ainda não foram
	// avaliados de novo (F02-5). Não é um passo, mas não é "tudo certo".
	Waiting int    `json:"students_waiting"`
	Step    Step   `json:"step"`
	Others  []Step `json:"others"`
	Snoozed []Step `json:"snoozed"`
}

// NextStepsResult é a resposta, na ordem da tela (F03-3).
type NextStepsResult struct {
	UpdatedAt time.Time           `json:"updated_at"`
	Period    analytics.PeriodRef `json:"period"`
	// Criteria é a régua do diagnóstico; nula sem o recurso de intervenções.
	Criteria *diagnosis.Criteria `json:"criteria,omitempty"`
	Items    []NextStep          `json:"items"`
}

// NextSteps devolve o próximo passo de cada turma e disciplina do professor.
// As leituras são em lote: o número delas não depende do número de turmas.
func (s *Service) NextSteps(ctx context.Context, actor lessonplan.Actor) (*NextStepsResult, error) {
	res := nextstep.Resources{
		Assessments:   school.ModuleEnabled(ctx, school.ModuleAvaliacoes),
		Correction:    school.ModuleEnabled(ctx, school.ModuleCorrecao),
		Interventions: school.ModuleEnabled(ctx, school.ModuleRadar),
	}
	cy, err := s.diag.Cycle(ctx, actor, res.Interventions)
	if err != nil {
		return nil, err
	}
	out := &NextStepsResult{UpdatedAt: cy.UpdatedAt, Period: cy.Period, Items: []NextStep{}}
	if len(cy.Rows) == 0 {
		return out, nil
	}
	now := s.clock.Now()

	var list []*intervention.Intervention
	var snoozes []nextstep.Snooze
	g, gctx := errgroup.WithContext(ctx)
	if res.Interventions {
		g.Go(func() (err error) {
			ids := []string{}
			for _, r := range cy.Rows {
				ids = append(ids, r.Class.ID)
			}
			slices.Sort(ids)
			list, err = s.repo.ListInterventions(gctx, actor.TenantID, ports.InterventionFilter{ClassIDs: slices.Compact(ids)})
			return err
		})
	}
	if s.snoozes != nil {
		g.Go(func() (err error) {
			snoozes, err = s.snoozes.ListSnoozes(gctx, actor.TenantID, actor.UserID, now)
			return err
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}

	pend := map[rowKey]*rowPending{}
	open := map[rowKey]openInterventions{}
	if res.Interventions {
		out.Criteria = &cy.Attention.Criteria
		pend = pendingByRow(cy.Attention, list)
		if open, err = s.openByRow(ctx, actor, cy, list); err != nil {
			return nil, err
		}
	}
	byRow := map[rowKey][]nextstep.Snooze{}
	for _, z := range snoozes {
		k := rowKey{z.ClassID, z.Subject}
		byRow[k] = append(byRow[k], z)
	}

	for _, r := range cy.Rows {
		k := rowKey{r.Class.ID, r.Subject}
		p, o := pend[k], open[k]
		if p == nil {
			p = &rowPending{}
		}
		it := NextStep{ClassID: r.Class.ID, ClassName: r.Class.Name, Grade: r.Class.Grade, Subject: r.Subject,
			PublishedInPeriod: r.PublishedInPeriod, GradedInPeriod: r.GradedInPeriod, Waiting: len(p.waiting), Others: []Step{}, Snoozed: []Step{}}
		for _, st := range r.Class.Students {
			if !st.Anonymized() {
				it.Students++
			}
		}
		sit := nextstep.Situation{Students: it.Students, UngradedInPeriod: r.UngradedInPeriod, GradedInPeriod: r.GradedInPeriod,
			WithoutIntervention: len(p.students), ResultsReady: len(o.ready), WithoutActivity: len(o.idle)}
		for _, a := range r.Ungraded {
			sit.Ungraded += a.Ungraded
		}
		step := func(kind nextstep.Kind) Step {
			st := Step{Kind: kind}
			switch kind {
			case nextstep.Correct:
				st.Ungraded, st.Assessments = sit.Ungraded, r.Ungraded
			case nextstep.Assess:
				st.Assessments = r.Awaiting
			case nextstep.Intervene:
				skills := sortedSkills(p.skills)
				st.Skill, st.StudentsTotal = &skills[0], len(p.students)
				for _, sk := range skills[1:] {
					st.OtherSkills = append(st.OtherSkills, SkillCount{SkillCode: sk.SkillCode, Students: len(sk.Students)})
				}
			case nextstep.CheckResult:
				st.Intervention, st.OtherInterventions = &o.ready[0], len(o.ready)-1
			case nextstep.CreateActivity:
				st.Intervention, st.OtherInterventions = &o.idle[0], len(o.idle)-1
			}
			return st
		}
		choice := nextstep.Choose(sit, res, byRow[k], now)
		it.Step = step(choice.Step)
		for _, x := range choice.Others {
			it.Others = append(it.Others, step(x))
		}
		for _, z := range choice.Snoozed {
			st := step(z.Kind)
			until := z.Until
			st.Until = &until
			it.Snoozed = append(it.Snoozed, st)
		}
		out.Items = append(out.Items, it)
	}
	// Dentro da mesma situação, fica a ordem de turma e disciplina.
	sort.SliceStable(out.Items, func(i, j int) bool { return out.Items[i].Step.Kind.Rank() < out.Items[j].Step.Kind.Rank() })
	return out, nil
}

// rowKey é uma turma e disciplina.
type rowKey struct{ class, subject string }

// rowPending são os alunos sem intervenção da linha.
type rowPending struct {
	skills            map[string]*PendingSkill
	students, waiting map[string]bool
}

// pendingByRow aplica a regra da F-02 e separa por turma e disciplina. É a
// mesma conta da lista de alunos sem intervenção.
func pendingByRow(att *analytics.AttentionResult, list []*intervention.Intervention) map[rowKey]*rowPending {
	flags, rows, descriptions := flagsOf(att)
	out := map[rowKey]*rowPending{}
	for _, p := range intervention.Pending(flags, list) {
		if p.Status != diagnosis.StatusDifficulty {
			continue
		}
		st := rows[flagKey{p.ClassID, p.StudentID, p.SkillCode}]
		k := rowKey{st.ClassID, st.Subject}
		r := out[k]
		if r == nil {
			r = &rowPending{skills: map[string]*PendingSkill{}, students: map[string]bool{}, waiting: map[string]bool{}}
			out[k] = r
		}
		if p.Waiting {
			r.waiting[p.StudentID] = true
			continue
		}
		r.students[p.StudentID] = true
		g := r.skills[p.SkillCode]
		if g == nil {
			g = &PendingSkill{SkillCode: p.SkillCode, Description: descriptions[p.SkillCode]}
			r.skills[p.SkillCode] = g
		}
		g.Students = append(g.Students, pendingStudent(st, p))
	}
	return out
}

// openInterventions são as intervenções em andamento que pedem uma ação, da
// aberta há mais tempo para a mais nova.
type openInterventions struct{ ready, idle []StepIntervention }

// openByRow separa as intervenções em andamento que o professor conduz: com
// resultado para conferir, e sem atividade que os alunos tenham recebido. A
// que espera entrega ou correção não pede nada dele por aqui.
func (s *Service) openByRow(ctx context.Context, actor lessonplan.Actor, cy *analytics.Cycle, list []*intervention.Intervention) (map[rowKey]openInterventions, error) {
	classes := map[string]*classroom.Class{}
	for _, r := range cy.Rows {
		classes[r.Class.ID] = r.Class
	}
	var mine []*intervention.Intervention
	missing := []string{}
	for _, it := range list {
		if !it.IsActive() || !s.canManage(actor, it, classes[it.ClassID]) {
			continue
		}
		mine = append(mine, it)
		for _, id := range it.ActivityIDs {
			if _, ok := cy.Statuses[id]; !ok {
				missing = append(missing, id)
			}
		}
	}
	// O recorte só traz as publicadas e arquivadas: os rascunhos ligados às
	// intervenções vêm numa leitura só, para todas.
	statuses := map[string]assessment.Status{}
	for id, st := range cy.Statuses {
		statuses[id] = st
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		asms, err := s.assessments.ListAssessments(ctx, actor.TenantID, "", ports.AssessmentFilter{IDs: slices.Compact(missing)})
		if err != nil {
			return nil, err
		}
		for _, a := range asms {
			statuses[a.ID] = a.Status
		}
	}
	facts := map[string][]correction.SkillFact{}
	for _, f := range cy.Facts {
		facts[f.AssessmentID] = append(facts[f.AssessmentID], f)
	}
	rounds, err := s.rounds(ctx, actor.TenantID, mine)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(mine, func(i, j int) bool { return mine[i].CreatedAt.Before(mine[j].CreatedAt) })

	out := map[rowKey]openInterventions{}
	for _, it := range mine {
		c := classes[it.ClassID]
		ref := StepIntervention{ID: it.ID, Title: it.Title, SkillCodes: it.SkillCodes}
		for _, id := range it.StudentIDs {
			if !c.IsAnonymized(id) {
				ref.Students++
			}
		}
		var acts []intervention.ActivityEvidence
		withResult := map[string]bool{}
		for _, id := range it.ActivityIDs {
			st, ok := statuses[id]
			if !ok || st == assessment.StatusTrashed {
				continue
			}
			ev := intervention.ActivityEvidence{ID: id, Draft: st == assessment.StatusDraft}
			for _, f := range facts[id] {
				if f.ClassID != it.ClassID || !it.HasStudent(f.StudentID) || c.IsAnonymized(f.StudentID) || !it.HasSkill(f.SkillCode) {
					continue
				}
				if f.GradedAt.Before(it.CreatedAt) {
					ev.Before = true
				} else {
					ev.After = true
					withResult[f.StudentID] = true
				}
			}
			acts = append(acts, ev)
		}
		// A investigação feita como reavaliação também é uma atividade: em
		// andamento, espera; concluída, tem resultado.
		for _, x := range rounds[it.ID] {
			f := x.Finding()
			if f.Conclusive() && !c.IsAnonymized(x.StudentID) {
				withResult[x.StudentID] = true
			}
			acts = append(acts, intervention.ActivityEvidence{ID: x.ID, After: f.Conclusive()})
		}
		ref.WithResult = len(withResult)
		stage, draft := intervention.StageOf(acts)
		k := rowKey{it.ClassID, it.Subject}
		o := out[k]
		switch stage {
		case intervention.StageResult:
			o.ready = append(o.ready, ref)
		case intervention.StageActivity, intervention.StagePublish:
			ref.DraftID = draft
			o.idle = append(o.idle, ref)
		default:
			continue
		}
		out[k] = o
	}
	return out, nil
}

// SnoozeInput identifica o passo de uma turma e disciplina.
type SnoozeInput struct {
	ClassID string
	Subject string
	Step    nextstep.Kind
}

// Snooze adia o passo por sete dias, só para quem pede (F03-5).
func (s *Service) Snooze(ctx context.Context, actor lessonplan.Actor, in SnoozeInput) (*nextstep.Snooze, error) {
	in, err := s.snoozeTarget(ctx, actor, in)
	if err != nil {
		return nil, err
	}
	z, err := nextstep.NewSnooze(actor.TenantID, actor.UserID, in.ClassID, in.Subject, in.Step, s.clock.Now().UTC())
	if err != nil {
		return nil, err
	}
	if err := s.snoozes.SaveSnooze(ctx, z); err != nil {
		return nil, err
	}
	return &z, nil
}

// Resume desfaz o adiamento.
func (s *Service) Resume(ctx context.Context, actor lessonplan.Actor, in SnoozeInput) error {
	in, err := s.snoozeTarget(ctx, actor, in)
	if err != nil {
		return err
	}
	return s.snoozes.DeleteSnooze(ctx, actor.TenantID, actor.UserID, in.ClassID, in.Subject, in.Step)
}

// snoozeTarget confere que o professor dá a disciplina na turma, que precisa
// estar ativa.
func (s *Service) snoozeTarget(ctx context.Context, actor lessonplan.Actor, in SnoozeInput) (SnoozeInput, error) {
	in.ClassID, in.Subject = strings.TrimSpace(in.ClassID), strings.TrimSpace(in.Subject)
	if err := actor.Validate(); err != nil {
		return in, err
	}
	if actor.Role != lessonplan.RoleProfessor {
		return in, lessonplan.Forbidden("o próximo passo das turmas é do professor")
	}
	if s.snoozes == nil {
		return in, lessonplan.Internal("adiamento indisponível", nil)
	}
	if in.ClassID == "" {
		return in, lessonplan.Invalid("escolha a turma", lessonplan.FieldError{Field: "class_id", Reason: "required"})
	}
	c, err := s.classes.FindClassByID(ctx, actor.TenantID, in.ClassID)
	if err != nil {
		return in, err
	}
	if !c.IsActive() || in.Subject == "" || !slices.Contains(c.SubjectsTaughtBy(actor), in.Subject) {
		return in, lessonplan.NotFound("turma não encontrada")
	}
	return in, nil
}
