package literacy

import (
	"context"
	"math"
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Inteligência pedagógica e evolução (SPEC-023 Fase 4).

type rubricCache map[string]*lit.Rubric

func (s *Service) rubricFor(ctx context.Context, cache rubricCache, tenantID, rubricID string, version int) *lit.Rubric {
	key := rubricID + "#" + itoa(version)
	if r, ok := cache[key]; ok {
		return r
	}
	r, err := s.rubrics.FindRubricVersion(ctx, tenantID, rubricID, version)
	if err != nil {
		r = nil
	}
	cache[key] = r
	return r
}

// buildProfile monta o perfil a partir das avaliações publicadas (sem checar acesso).
func (s *Service) buildProfile(ctx context.Context, tenantID, studentID, name string, grade lit.Grade, cache rubricCache, titles map[string]string) (*lit.StudentProfile, error) {
	p := &lit.StudentProfile{StudentID: studentID, Name: name, Grade: grade}
	title := func(activityID string) string {
		if t, ok := titles[activityID]; ok {
			return t
		}
		t := ""
		if a, err := s.activities.FindActivity(ctx, tenantID, activityID); err == nil {
			t = a.Prompt.Title
		}
		titles[activityID] = t
		return t
	}
	if s.results != nil {
		results, err := s.results.ListLiteracyResults(ctx, tenantID, ports.ResultFilter{StudentID: studentID, Status: lit.ReviewPublished})
		if err != nil {
			return nil, err
		}
		sort.Slice(results, func(i, j int) bool { return results[i].PublishedAt.Before(*results[j].PublishedAt) })
		var withRubric []lit.ResultWithRubric
		names := map[string]string{}
		for _, r := range results {
			if r.PublishedAt == nil {
				continue
			}
			if r.EnemTotal != nil {
				ep := lit.EnemPoint{ResultID: r.ID, ActivityID: r.ActivityID, Title: title(r.ActivityID), Total: *r.EnemTotal,
					Competency: map[string]int{}, Levels: map[string]string{}, PublishedAt: *r.PublishedAt}
				for _, c := range r.Final.Criteria {
					ep.Competency[c.Key], ep.Levels[c.Key] = c.Points, c.LevelLabel
					names[c.Key] = c.Name
				}
				p.Enem = append(p.Enem, ep)
				continue
			}
			p.Writing = append(p.Writing, lit.WritingPoint{ResultID: r.ID, ActivityID: r.ActivityID, Title: title(r.ActivityID), Score: r.Score,
				Mastery: r.Mastery, PublishedAt: *r.PublishedAt})
			withRubric = append(withRubric, lit.ResultWithRubric{Result: r, Rubric: s.rubricFor(ctx, cache, tenantID, r.RubricID, r.RubricVersion)})
		}
		p.Criteria = lit.CriteriaStats(withRubric)
		if n := len(p.Writing); n > 0 {
			p.WritingLevel = p.Writing[n-1].Mastery
		}
		p.Recommendations = append(p.Recommendations, lit.WritingRecommendations(p.Criteria)...)
		p.Recommendations = append(p.Recommendations, lit.Recommend(p.Enem, names)...)
		for _, c := range p.Criteria {
			if c.AvgRank < 0.34 {
				p.Difficulties = append(p.Difficulties, c.Name)
			}
		}
	}
	if s.reading != nil {
		attempts, err := s.reading.ListReadingAttempts(ctx, tenantID, ports.ReadingAttemptFilter{StudentID: studentID})
		if err != nil {
			return nil, err
		}
		for _, t := range attempts {
			if t.Status != lit.ReadingPublished || t.PublishedAt == nil {
				continue
			}
			tx, ok := t.PartResult(lit.PartText)
			if !ok || tx.Metrics == nil {
				continue
			}
			rt := ""
			if a, err := s.reading.FindReadingActivity(ctx, tenantID, t.ActivityID); err == nil {
				rt = a.Text.Title
			}
			p.Reading = append(p.Reading, lit.ReadingPoint{AttemptID: t.ID, Title: rt, WCPM: tx.Metrics.WCPM, Accuracy: tx.Metrics.Accuracy,
				Prosody: tx.Metrics.Prosody.Label, Profile: t.Profile, PublishedAt: *t.PublishedAt})
		}
		sort.Slice(p.Reading, func(i, j int) bool { return p.Reading[i].PublishedAt.Before(p.Reading[j].PublishedAt) })
		p.Recommendations = append(p.Recommendations, lit.ReadingRecommendations(p.Reading)...)
		if n := len(p.Reading); n > 0 && p.Reading[n-1].Accuracy < 0.9 {
			p.Difficulties = append(p.Difficulties, "Precisão na leitura em voz alta")
		}
	}
	if s.interv != nil {
		list, err := s.interv.ListLiteracyInterventions(ctx, tenantID, ports.LiteracyInterventionFilter{StudentID: studentID})
		if err != nil {
			return nil, err
		}
		p.Interventions = list
	}
	return p, nil
}

func nameIn(classes []*classroom.Class, studentID string) string {
	for _, c := range classes {
		for _, st := range c.Students {
			if st.ID == studentID {
				return st.Name
			}
		}
	}
	return ""
}

// StudentProfile é o perfil de aprendizagem do aluno (RF-031..034).
func (s *Service) StudentProfile(ctx context.Context, actor lessonplan.Actor, studentID string) (*lit.StudentProfile, error) {
	if err := s.activitiesReady(); err != nil {
		return nil, err
	}
	grade, err := s.canSeeStudent(ctx, actor, studentID)
	if err != nil {
		return nil, err
	}
	classes, _ := s.classes.ListClasses(ctx, actor.TenantID, "")
	return s.buildProfile(ctx, actor.TenantID, studentID, nameIn(classes, studentID), grade, rubricCache{}, map[string]string{})
}

// canSeeClass: professor da turma ou gestão (visão da escola).
func (s *Service) canSeeClass(actor lessonplan.Actor, c *classroom.Class) error {
	if actor.Role == lessonplan.RoleStudent || actor.Role == lessonplan.RoleGuardian {
		return lessonplan.Forbidden("sem permissão")
	}
	if access.ScopeOf(actor.Role, access.Literacy, access.View) == access.Tenant || c.HasTeacher(actor.UserID) {
		return nil
	}
	return lessonplan.NotFound("turma não encontrada")
}

// ClassIndicators são os indicadores coletivos da turma (RF-035, PRD §8.5).
func (s *Service) ClassIndicators(ctx context.Context, actor lessonplan.Actor, classID string) (*lit.ClassIndicators, error) {
	if err := s.activitiesReady(); err != nil {
		return nil, err
	}
	c, err := s.classes.FindClassByID(ctx, actor.TenantID, classID)
	if err != nil {
		return nil, err
	}
	if err := s.canSeeClass(actor, c); err != nil {
		return nil, err
	}
	return s.classIndicators(ctx, actor.TenantID, c, rubricCache{}, map[string]string{})
}

func (s *Service) classIndicators(ctx context.Context, tenantID string, c *classroom.Class, cache rubricCache, titles map[string]string) (*lit.ClassIndicators, error) {
	grade, _ := lit.ParseGrade(c.Grade)
	ind := &lit.ClassIndicators{ClassID: c.ID, Students: len(c.Students), LevelDistribution: map[string]int{},
		ProfileDistribution: map[lit.ReaderProfile]int{}, EnemAvg: map[string]float64{}}
	type crit struct {
		name  string
		sum   float64
		count int
	}
	crits := map[string]*crit{}
	months := map[string]*lit.MonthPoint{}
	var wcpmSum, accSum float64
	var readers, enemCount int
	enemSum := map[string]float64{}
	for _, st := range c.Students {
		p, err := s.buildProfile(ctx, tenantID, st.ID, st.Name, grade, cache, titles)
		if err != nil {
			return nil, err
		}
		if len(p.Writing) > 0 || len(p.Reading) > 0 || len(p.Enem) > 0 {
			ind.Participating++
		}
		if p.WritingLevel != "" {
			ind.LevelDistribution[p.WritingLevel]++
		}
		for _, cs := range p.Criteria {
			x := crits[cs.Key]
			if x == nil {
				x = &crit{name: cs.Name}
				crits[cs.Key] = x
			}
			x.sum += cs.AvgRank
			x.count++
		}
		if n := len(p.Reading); n > 0 {
			last := p.Reading[n-1]
			wcpmSum, accSum = wcpmSum+last.WCPM, accSum+last.Accuracy
			readers++
			if last.Profile != "" {
				ind.ProfileDistribution[last.Profile]++
			}
		}
		if n := len(p.Enem); n > 0 {
			last := p.Enem[n-1]
			for k, v := range last.Competency {
				enemSum[k] += float64(v)
			}
			enemSum["total"] += float64(last.Total)
			enemCount++
		}
		for _, w := range p.Writing {
			m := month(months, w.PublishedAt.Format("2006-01"))
			m.AvgScore += w.Score
			m.Productions++
		}
		for _, r := range p.Reading {
			m := month(months, r.PublishedAt.Format("2006-01"))
			m.AvgWCPM += r.WCPM
			m.Readings++
		}
		if reasons := p.NeedsAttention(); len(reasons) > 0 {
			ind.NeedsAttention = append(ind.NeedsAttention, lit.AttentionItem{StudentID: st.ID, Name: st.Name, Reasons: reasons})
		}
	}
	for k, x := range crits {
		avg := x.sum / float64(x.count)
		ind.Criteria = append(ind.Criteria, lit.CriterionStat{Key: k, Name: x.name, Count: x.count, AvgRank: round2(avg), Level: masteryLevel(avg)})
	}
	sort.Slice(ind.Criteria, func(i, j int) bool {
		if ind.Criteria[i].AvgRank != ind.Criteria[j].AvgRank {
			return ind.Criteria[i].AvgRank < ind.Criteria[j].AvgRank
		}
		return ind.Criteria[i].Name < ind.Criteria[j].Name
	})
	ind.ReadingStudents = readers
	if readers > 0 {
		ind.ReadingAvgWCPM, ind.ReadingAvgAccuracy = round1(wcpmSum/float64(readers)), round2(accSum/float64(readers))
	}
	ind.EnemCount = enemCount
	if enemCount > 0 {
		for k, v := range enemSum {
			ind.EnemAvg[k] = round1(v / float64(enemCount))
		}
	}
	for _, m := range months {
		if m.Productions > 0 {
			m.AvgScore = round1(m.AvgScore / float64(m.Productions))
		}
		if m.Readings > 0 {
			m.AvgWCPM = round1(m.AvgWCPM / float64(m.Readings))
		}
		ind.Monthly = append(ind.Monthly, *m)
	}
	sort.Slice(ind.Monthly, func(i, j int) bool { return ind.Monthly[i].Month < ind.Monthly[j].Month })
	sort.Slice(ind.NeedsAttention, func(i, j int) bool {
		ri, rj := len(ind.NeedsAttention[i].Reasons), len(ind.NeedsAttention[j].Reasons)
		if ri != rj {
			return ri > rj
		}
		return ind.NeedsAttention[i].Name < ind.NeedsAttention[j].Name
	})
	return ind, nil
}

func month(m map[string]*lit.MonthPoint, key string) *lit.MonthPoint {
	if p, ok := m[key]; ok {
		return p
	}
	p := &lit.MonthPoint{Month: key}
	m[key] = p
	return p
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func round2(v float64) float64 { return math.Round(v*100) / 100 }

// masteryLevel converte a posição média (0..1) num dos quatro níveis.
func masteryLevel(rank float64) string {
	switch {
	case rank < 0.25:
		return lit.LevelInicial
	case rank < 0.5:
		return lit.LevelEmDesenvolvimento
	case rank < 0.75:
		return lit.LevelAdequado
	}
	return lit.LevelAvancado
}

// ClassSummary é uma linha da visão da escola.
type ClassSummary struct {
	ClassID        string
	Name           string
	Grade          string
	Students       int
	Participating  int
	NeedsAttention int
	AvgWCPM        float64
	Weakest        string
}

// SchoolOverview é o painel da coordenação (PRD §12.3): as turmas com os
// indicadores principais. Professor vê as turmas dele.
func (s *Service) SchoolOverview(ctx context.Context, actor lessonplan.Actor) ([]ClassSummary, error) {
	if err := s.activitiesReady(); err != nil {
		return nil, err
	}
	if err := canView(actor); err != nil {
		return nil, err
	}
	classes, err := s.classes.ListClasses(ctx, actor.TenantID, "")
	if err != nil {
		return nil, err
	}
	cache, titles := rubricCache{}, map[string]string{}
	out := []ClassSummary{}
	for _, c := range classes {
		if c.Status.Effective() != classroom.StatusActive || s.canSeeClass(actor, c) != nil {
			continue
		}
		ind, err := s.classIndicators(ctx, actor.TenantID, c, cache, titles)
		if err != nil {
			return nil, err
		}
		sum := ClassSummary{ClassID: c.ID, Name: c.Name, Grade: c.Grade, Students: ind.Students, Participating: ind.Participating,
			NeedsAttention: len(ind.NeedsAttention), AvgWCPM: ind.ReadingAvgWCPM}
		if len(ind.Criteria) > 0 {
			sum.Weakest = ind.Criteria[0].Name
		}
		out = append(out, sum)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].NeedsAttention > out[j].NeedsAttention || (out[i].NeedsAttention == out[j].NeedsAttention && out[i].Name < out[j].Name)
	})
	return out, nil
}

// ------------------------------------------------------- intervenções ----

func (s *Service) interventionsReady() error {
	if s.interv == nil {
		return lessonplan.Internal("intervenções do Letramento indisponíveis", nil)
	}
	return nil
}

// CreateIntervention registra a recomendação aceita (ou editada) pelo
// professor, ou uma intervenção nova (RF-033, RF-036, RN-019).
func (s *Service) CreateIntervention(ctx context.Context, actor lessonplan.Actor, studentIDs []string, origin string, rec lit.Recommendation) (*lit.Intervention, error) {
	if err := s.interventionsReady(); err != nil {
		return nil, err
	}
	if err := canManage(actor); err != nil {
		return nil, err
	}
	for _, id := range studentIDs {
		if _, err := s.canSeeStudent(ctx, actor, id); err != nil {
			return nil, err
		}
	}
	// O grupo é de uma turma só: a que tem todos os alunos (a do professor, se houver).
	classID := ""
	classes, err := s.classes.ListClasses(ctx, actor.TenantID, "")
	if err != nil {
		return nil, err
	}
	for _, c := range classes {
		all := len(studentIDs) > 0
		for _, id := range studentIDs {
			all = all && c.HasStudent(id)
		}
		if all && (classID == "" || c.HasTeacher(actor.UserID)) {
			classID = c.ID
		}
	}
	if classID == "" && len(studentIDs) > 1 {
		return nil, lessonplan.Invalid("os alunos da intervenção precisam ser da mesma turma", lessonplan.FieldError{Field: "student_ids", Reason: "mixed_classes"})
	}
	i, err := lit.NewIntervention(s.ids.NewID("lin"), actor.TenantID, studentIDs, classID, actor.UserID, origin, rec, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.baseline(ctx, actor.TenantID, i); err != nil {
		return nil, err
	}
	return i, s.interv.InsertLiteracyIntervention(ctx, i)
}

// UpdateIntervention muda a situação da intervenção, com registro.
func (s *Service) UpdateIntervention(ctx context.Context, actor lessonplan.Actor, id string, st lit.InterventionStatus, note string) (*lit.Intervention, error) {
	if err := s.interventionsReady(); err != nil {
		return nil, err
	}
	if err := canManage(actor); err != nil {
		return nil, err
	}
	i, err := s.interv.FindLiteracyIntervention(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if _, err := s.canSeeStudent(ctx, actor, i.StudentIDs[0]); err != nil {
		return nil, err
	}
	if err := i.SetStatus(st, note, actor.UserID, s.clock.Now()); err != nil {
		return nil, err
	}
	return i, s.interv.UpdateLiteracyIntervention(ctx, i)
}

// InterventionView é uma intervenção com os nomes, para a lista geral.
type InterventionView struct {
	*lit.Intervention
	StudentNames []string
	ClassName    string
	ClassGrade   lit.Grade         // série da turma (para escolher proposta ou texto)
	Activities   []LinkedActivity  // só na intervenção aberta (GetIntervention)
	Progress     []StudentProgress // idem
}

// Interventions lista as intervenções do Letramento que a pessoa acompanha:
// as das turmas do professor; a escola toda para a gestão. status vazio são
// todas.
func (s *Service) Interventions(ctx context.Context, actor lessonplan.Actor, status lit.InterventionStatus) ([]InterventionView, error) {
	if err := s.interventionsReady(); err != nil {
		return nil, err
	}
	if err := canView(actor); err != nil {
		return nil, err
	}
	classes, err := s.classes.ListClasses(ctx, actor.TenantID, "")
	if err != nil {
		return nil, err
	}
	whole := access.ScopeOf(actor.Role, access.Literacy, access.View) == access.Tenant
	names, classNames := map[string]string{}, map[string]string{}
	for _, c := range classes {
		if !whole && !c.HasTeacher(actor.UserID) {
			continue
		}
		classNames[c.ID] = c.Name
		for _, st := range c.Students {
			names[st.ID] = st.Name
		}
	}
	list, err := s.interv.ListLiteracyInterventions(ctx, actor.TenantID, ports.LiteracyInterventionFilter{})
	if err != nil {
		return nil, err
	}
	out := []InterventionView{}
	for _, i := range list {
		if _, ok := classNames[i.ClassID]; !ok || (status != "" && i.Status != status) {
			continue
		}
		v := InterventionView{Intervention: i, ClassName: classNames[i.ClassID]}
		for _, id := range i.StudentIDs {
			v.StudentNames = append(v.StudentNames, names[id])
		}
		out = append(out, v)
	}
	return out, nil
}

// GetIntervention devolve uma intervenção com os nomes dos alunos e da turma,
// para a página da intervenção. Só quem acompanha a turma (o professor dela ou
// a gestão da escola) a vê.
func (s *Service) GetIntervention(ctx context.Context, actor lessonplan.Actor, id string) (*InterventionView, error) {
	if err := s.interventionsReady(); err != nil {
		return nil, err
	}
	if err := canView(actor); err != nil {
		return nil, err
	}
	i, err := s.interv.FindLiteracyIntervention(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	c, err := s.classes.FindClassByID(ctx, actor.TenantID, i.ClassID)
	if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
		return nil, lessonplan.NotFound("intervenção não encontrada")
	}
	if err != nil {
		return nil, err
	}
	whole := access.ScopeOf(actor.Role, access.Literacy, access.View) == access.Tenant
	if !whole && !c.HasTeacher(actor.UserID) {
		return nil, lessonplan.NotFound("intervenção não encontrada")
	}
	names := map[string]string{}
	for _, st := range c.Students {
		names[st.ID] = st.Name
	}
	g, _ := lit.ParseGrade(c.Grade)
	v := &InterventionView{Intervention: i, ClassName: c.Name, ClassGrade: g, Activities: s.linkedActivities(ctx, actor.TenantID, i)}
	for _, sid := range i.StudentIDs {
		v.StudentNames = append(v.StudentNames, names[sid])
	}
	if v.Progress, err = s.progress(ctx, actor.TenantID, i, names); err != nil {
		return nil, err
	}
	return v, nil
}

// ClassInterventions lista as intervenções da turma (PRD §15.6), com o nome
// de cada aluno.
func (s *Service) ClassInterventions(ctx context.Context, actor lessonplan.Actor, classID string) ([]*lit.Intervention, map[string]string, error) {
	if err := s.interventionsReady(); err != nil {
		return nil, nil, err
	}
	c, err := s.classes.FindClassByID(ctx, actor.TenantID, classID)
	if err != nil {
		return nil, nil, err
	}
	if err := s.canSeeClass(actor, c); err != nil {
		return nil, nil, err
	}
	list, err := s.interv.ListLiteracyInterventions(ctx, actor.TenantID, ports.LiteracyInterventionFilter{ClassID: classID})
	if err != nil {
		return nil, nil, err
	}
	names := map[string]string{}
	for _, st := range c.Students {
		names[st.ID] = st.Name
	}
	return list, names, nil
}
