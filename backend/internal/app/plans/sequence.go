package plans

import (
	"context"
	"fmt"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Sequência didática a partir do plano anual (P1.2). Uma chamada à IA monta o
// esboço das aulas de uma unidade; cada esboço vira um plano de aula em
// rascunho, já com turma e data no calendário. O plano completo de cada aula
// é gerado depois, sob demanda (CompleteLesson): gerar tudo de uma vez custaria
// uma chamada por aula.

// SequenceRequest pede as aulas de uma unidade do plano anual.
type SequenceRequest struct {
	PeriodIndex int
	UnitIndex   int
	ClassID     string
	// Dates são os dias das aulas (AAAA-MM-DD), uma por aula. A quantidade de
	// datas é a quantidade de aulas geradas.
	Dates []string
	// DurationMinutes de cada aula. Zero usa 50.
	DurationMinutes int
}

// SequenceResult são os rascunhos criados e as aulas no calendário, na ordem.
type SequenceResult struct {
	Plans   []*lessonplan.Plan
	Lessons []*calevent.Event
}

// GenerateSequence cria os rascunhos das aulas de uma unidade.
func (s *Service) GenerateSequence(ctx context.Context, actor lessonplan.Actor, annualID string, req SequenceRequest) (*SequenceResult, error) {
	if err := s.scheduleReady(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Plan, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores criam aulas")
	}
	annual, err := s.load(ctx, actor, annualID, lessonplan.CapView)
	if err != nil {
		return nil, err
	}
	period, unit, err := annualUnit(annual, req.PeriodIndex, req.UnitIndex)
	if err != nil {
		return nil, err
	}
	class, err := s.ownClass(ctx, actor, req.ClassID)
	if err != nil {
		return nil, err
	}
	dates, err := normalizeDates(req.Dates)
	if err != nil {
		return nil, err
	}
	minutes := req.DurationMinutes
	if minutes == 0 {
		minutes = defaultLessonMinutes
	}

	in := lessonplan.SequenceInput{
		Subject: annual.Info.Subject, Grade: annual.Info.Grade,
		PeriodName: period.Name, UnitTitle: unit.Title,
		Contents: unit.Contents, Skills: unit.Skills, Methodology: unit.Methodology,
		Lessons: len(dates), DurationMinutes: minutes, Language: lessonplan.LanguagePTBR,
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	outline, err := s.ai.Sequence(ctx, in)
	if err != nil {
		return nil, wrapAIError(err)
	}
	if err := outline.Validate(len(dates)); err != nil {
		return nil, err
	}

	now := s.clock.Now()
	out := &SequenceResult{}
	for i, l := range outline.Lessons {
		info := lessonplan.Info{
			Title: l.Title, Subject: annual.Info.Subject, Grade: annual.Info.Grade,
			ClassIDs: []string{class.ID}, DurationMinutes: minutes,
		}
		content := lessonplan.Content{
			Objectives: l.Objectives,
			Skills:     unitSkills(l.Skills, unit.Skills),
			Syllabus:   l.Summary,
		}
		p, err := lessonplan.NewPlan(s.ids.NewUUID(), actor, lessonplan.OriginAI, info, content, now)
		if err != nil {
			return nil, lessonplan.AIInvalidOutput(aiValidationMessage(err), err)
		}
		p.StartAITrack(string(usage.FeaturePlanSequence), now)
		p.Sequence = &lessonplan.SequenceRef{
			AnnualPlanID: annual.ID, PeriodIndex: req.PeriodIndex, UnitIndex: req.UnitIndex,
			UnitTitle: unit.Title, Position: i + 1, Total: len(dates),
		}
		p.SearchTerms = lessonplan.SearchTerms(p.Info, p.Content, unit.Title)
		ev, err := s.newLessonEvent(actor, p, class.ID, dates[i], class.LessonStart())
		if err != nil {
			return nil, err
		}
		if err := s.persistNew(ctx, p, lessonplan.ReasonSequenced, actor); err != nil {
			return nil, err
		}
		if err := s.calendar.InsertCalendarEvent(ctx, ev); err != nil {
			return nil, err
		}
		out.Plans = append(out.Plans, p)
		out.Lessons = append(out.Lessons, ev)
		s.track(ctx, ports.EventCreated, actor, p, map[string]any{"origin": string(p.Origin), "sequence": true})
	}
	return out, nil
}

// CompleteLesson gera o plano completo sobre um rascunho, mantendo o título,
// os objetivos e as habilidades que já estão nele como ponto de partida.
func (s *Service) CompleteLesson(ctx context.Context, actor lessonplan.Actor, planID string, expectedVersion int) (*lessonplan.Plan, error) {
	p, err := s.load(ctx, actor, planID, lessonplan.CapEdit)
	if err != nil {
		return nil, err
	}
	if err := p.EnsureMutable(); err != nil {
		return nil, err
	}
	if err := s.checkExpectedVersion(p, expectedVersion); err != nil {
		return nil, err
	}
	if p.Kind.OrLesson() != lessonplan.KindLesson {
		return nil, lessonplan.Invalid("só plano de aula pode ser completado",
			lessonplan.FieldError{Field: "plan", Reason: "not_a_lesson"})
	}

	wizard := completionWizard(p, s.previousLessonRecords(ctx, actor, p)).Normalize()
	if err := wizard.Validate(); err != nil {
		return nil, err
	}
	// Mesma geração do wizard: nada vazio, nova tentativa se vier inválida.
	gen, removed, err := s.generateValid(ctx, wizard)
	if err != nil {
		return nil, err
	}
	keepTeacherContent(&gen.Content, p.Content)
	if err := p.ApplyContent(gen.Content, s.clock.Now()); err != nil {
		return nil, lessonplan.AIInvalidOutput(aiValidationMessage(err), err)
	}
	// A aula da sequência nasce esboço; o que a IA completa é o "gerado" da
	// qualidade (F2-10), senão o roteiro inteiro contaria como edição do
	// professor. Depois de publicada, o registro não muda.
	if p.Origin == lessonplan.OriginAI && p.PublishedAt == nil {
		feature := string(usage.FeaturePlanSequence)
		if p.AITrack != nil && p.AITrack.Feature != "" {
			feature = p.AITrack.Feature
		}
		p.StartAITrack(feature, s.clock.Now())
	}
	if err := s.persistChange(ctx, p, true, lessonplan.ReasonCompleted, actor); err != nil {
		return nil, err
	}
	p.BNCCRemoved = removed
	s.track(ctx, ports.EventGeneratedAI, actor, p, map[string]any{
		"subject": p.Info.Subject, "grade": p.Info.Grade, "theme": p.Info.Title, "kind": "complete",
	})
	return p, nil
}

// keepTeacherContent preserva o que o professor já tinha no rascunho: os
// objetivos ficam exatamente como ele escreveu (a IA os devolvia reescritos e
// apagava os que ele acrescentou, QA IA-PROFESSOR A-14) e as habilidades dele
// continuam no plano, antes das que a IA somar.
func keepTeacherContent(gen *lessonplan.Content, draft lessonplan.Content) {
	var objectives []string
	for _, o := range draft.Objectives {
		if strings.TrimSpace(o) != "" {
			objectives = append(objectives, o)
		}
	}
	if len(objectives) > 0 {
		gen.Objectives = objectives
	}
	if len(draft.Skills) == 0 {
		return
	}
	seen := map[string]bool{}
	skills := make([]lessonplan.BNCCRef, 0, len(draft.Skills)+len(gen.Skills))
	for _, list := range [][]lessonplan.BNCCRef{draft.Skills, gen.Skills} {
		for _, sk := range list {
			code := strings.ToUpper(strings.TrimSpace(sk.Code))
			if code == "" || seen[code] {
				continue
			}
			seen[code] = true
			skills = append(skills, sk)
		}
	}
	gen.Skills = skills
}

// completionWizard monta o pedido de geração a partir do rascunho e do lugar
// dele na sequência da unidade.
func completionWizard(p *lessonplan.Plan, previous []string) lessonplan.WizardInput {
	var ctxLines []string
	if q := p.Sequence; q != nil {
		ctxLines = append(ctxLines, fmt.Sprintf("Esta é a aula %d de %d da unidade \"%s\" do plano anual.", q.Position, q.Total, q.UnitTitle))
	}
	if strings.TrimSpace(p.Content.Syllabus) != "" {
		ctxLines = append(ctxLines, "Esboço da aula: "+strings.TrimSpace(p.Content.Syllabus))
	}
	// P3.1: o que aconteceu na aula anterior muda esta (retomar o que faltou).
	if len(previous) > 0 {
		ctxLines = append(ctxLines, "Registro do professor sobre a aula anterior — retome o que ficou pendente antes de avançar:")
		ctxLines = append(ctxLines, previous...)
	}
	return lessonplan.WizardInput{
		Subject:            p.Info.Subject,
		Grade:              p.Info.Grade,
		Theme:              p.Info.Title,
		Skills:             p.Content.Skills,
		LearningObjectives: strings.Join(p.Content.Objectives, "\n"),
		KnowledgeObjects:   strings.Join(ctxLines, "\n"),
		DurationMinutes:    p.Info.DurationMinutes,
		Language:           lessonplan.LanguagePTBR,
		ClassIDs:           p.Info.ClassIDs,
	}
}

// annualUnit devolve o período e a unidade do plano anual pelos índices.
func annualUnit(p *lessonplan.Plan, period, unit int) (lessonplan.AnnualPeriod, lessonplan.AnnualUnit, error) {
	if p.Kind.OrLesson() != lessonplan.KindAnnual || p.Content.Annual == nil {
		return lessonplan.AnnualPeriod{}, lessonplan.AnnualUnit{}, lessonplan.Invalid("as aulas saem de um plano anual",
			lessonplan.FieldError{Field: "plan", Reason: "not_annual"})
	}
	periods := p.Content.Annual.Periods
	if period < 0 || period >= len(periods) {
		return lessonplan.AnnualPeriod{}, lessonplan.AnnualUnit{}, lessonplan.Invalid("período inexistente",
			lessonplan.FieldError{Field: "period_index", Reason: "out_of_range"})
	}
	units := periods[period].Units
	if unit < 0 || unit >= len(units) {
		return lessonplan.AnnualPeriod{}, lessonplan.AnnualUnit{}, lessonplan.Invalid("unidade inexistente",
			lessonplan.FieldError{Field: "unit_index", Reason: "out_of_range"})
	}
	return periods[period], units[unit], nil
}

// normalizeDates valida, ordena e rejeita datas repetidas.
func normalizeDates(in []string) ([]string, error) {
	if len(in) == 0 {
		return nil, lessonplan.Invalid("escolha ao menos uma data",
			lessonplan.FieldError{Field: "dates", Reason: "required"})
	}
	if len(in) > lessonplan.MaxSequenceLessons {
		return nil, lessonplan.Invalid(fmt.Sprintf("no máximo %d aulas por vez", lessonplan.MaxSequenceLessons),
			lessonplan.FieldError{Field: "dates", Reason: "too_many"})
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for i, d := range in {
		d = strings.TrimSpace(d)
		if _, err := time.Parse("2006-01-02", d); err != nil {
			return nil, lessonplan.Invalid("data inválida: use AAAA-MM-DD",
				lessonplan.FieldError{Field: fmt.Sprintf("dates[%d]", i), Reason: "invalid"})
		}
		if seen[d] {
			return nil, lessonplan.Invalid("data repetida",
				lessonplan.FieldError{Field: fmt.Sprintf("dates[%d]", i), Reason: "duplicate"})
		}
		seen[d] = true
		out = append(out, d)
	}
	sort.Strings(out)
	return out, nil
}

// unitSkills mantém só as habilidades da unidade que a IA citou, com a
// descrição da unidade. A IA não pode trazer código de fora da unidade; se a
// unidade não tiver habilidades, vale o que veio.
func unitSkills(got, unit []lessonplan.BNCCRef) []lessonplan.BNCCRef {
	if len(unit) == 0 {
		return got
	}
	byCode := make(map[string]lessonplan.BNCCRef, len(unit))
	for _, u := range unit {
		byCode[u.Code] = u
	}
	out := make([]lessonplan.BNCCRef, 0, len(got))
	for _, g := range got {
		if u, ok := byCode[g.Code]; ok {
			out = append(out, u)
		}
	}
	return out
}
