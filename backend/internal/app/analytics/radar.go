package analytics

import (
	"context"
	"sort"
	"strconv"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/investigation"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/skilllink"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Radar pedagógico: o que se soma ao diagnóstico das provas. A investigação
// encerrada (R3), as ligações aprovadas entre habilidades (R2) e as
// habilidades trabalhadas em aula sem nenhuma questão corrigida (1.4).

// WorkedSkill é uma habilidade trabalhada em plano publicado e já dado.
type WorkedSkill struct {
	Code        string `json:"skill_code"`
	Description string `json:"description,omitempty"`
	Subject     string `json:"subject,omitempty"`
}

// WorkedSkills lista as habilidades trabalhadas numa turma no intervalo.
type WorkedSkills func(ctx context.Context, actor lessonplan.Actor, classID, subject string, from, to time.Time) ([]WorkedSkill, error)

// WithInvestigations liga as conclusões das investigações.
func (s *Service) WithInvestigations(r ports.InvestigationRepository) *Service {
	s.investigations = r
	return s
}

// WithSkillLinks liga os pré-requisitos aprovados.
func (s *Service) WithSkillLinks(r ports.SkillLinkRepository) *Service {
	s.links = r
	return s
}

// WithWorkedSkills liga as habilidades trabalhadas em aula.
func (s *Service) WithWorkedSkills(f WorkedSkills) *Service {
	s.worked = f
	return s
}

// PrerequisiteCheck é um pré-requisito aprovado e a situação dele no mesmo
// recorte.
type PrerequisiteCheck struct {
	SkillCode     string `json:"skill_code"`
	Description   string `json:"description,omitempty"`
	Justification string `json:"justification"`
	// Status vazio: nenhuma questão corrigida do pré-requisito no recorte.
	Status    diagnosis.Status `json:"status,omitempty"`
	Percent   float64          `json:"percent"`
	Questions int              `json:"questions"`
	// PossibleCause: a habilidade e o pré-requisito estão em dificuldade ou
	// hipótese. É uma hipótese, nunca uma afirmação.
	PossibleCause bool `json:"possible_cause"`
	LinkVersion   int  `json:"link_version"`
}

type studentClass struct{ student, class string }

// loadRadar lê as conclusões e as ligações do recorte. O acesso é o mesmo dos
// fatos: turma visível e, para o professor, disciplina que ele dá nela.
func (s *Service) loadRadar(ctx context.Context, actor lessonplan.Actor, d *diagLoad, q DiagnosisQuery) error {
	d.findings = map[studentClass]map[string]*diagnosis.Finding{}
	if s.links != nil {
		links, err := s.links.ListSkillLinks(ctx, skilllink.StatusApproved)
		if err != nil {
			return err
		}
		d.graph = skilllink.NewGraph(links)
	}
	if s.investigations == nil {
		return nil
	}
	ids := make([]string, 0, len(d.sc.classes))
	for id := range d.sc.classes {
		if q.ClassID == "" || q.ClassID == id {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	list, err := s.investigations.ListInvestigations(ctx, actor.TenantID, ports.InvestigationFilter{ClassIDs: ids, StudentID: q.StudentID,
		SkillCode: q.SkillCode, Status: investigation.StatusDone})
	if err != nil {
		return err
	}
	for _, x := range list {
		f := x.Finding()
		c := d.sc.classes[x.ClassID]
		if f == nil || c == nil || !seesSubject(actor, c, x.Subject) || (q.Subject != "" && !classroom.SameSubject(q.Subject, x.Subject)) || !d.sc.covers(f.At) {
			continue
		}
		k := studentClass{x.StudentID, x.ClassID}
		if d.findings[k] == nil {
			d.findings[k] = map[string]*diagnosis.Finding{}
		}
		if was := d.findings[k][x.SkillCode]; was == nil || f.At.After(was.At) {
			d.findings[k][x.SkillCode] = f
			d.findingSubject[k.class+"|"+k.student+"|"+x.SkillCode] = x.Subject
		}
	}
	return nil
}

// seesSubject: o professor só vê a disciplina que dá na turma.
func seesSubject(actor lessonplan.Actor, c *classroom.Class, subject string) bool {
	if actor.Role != lessonplan.RoleProfessor {
		return true
	}
	for _, s := range c.SubjectsTaughtBy(actor) {
		if classroom.SameSubject(s, subject) {
			return true
		}
	}
	return false
}

// covers diz se a data cai no período (ou no ano) do recorte.
func (sc *scoped) covers(at time.Time) bool {
	return inPeriod(sc.tm, sc.selected, sc.whole, at)
}

// inPeriod usa a regra das avaliações: fora de todos os períodos (férias),
// vale o anterior mais próximo.
func inPeriod(tm *term.Term, selected PeriodRef, whole bool, at time.Time) bool {
	return at.Year() == tm.Year && (whole || tm.PeriodAt(at).ID == selected.ID)
}

// PeriodFilter resolve o período pedido (vazio é o ano letivo atual) e diz se
// uma data cai nele. É o que o efeito das intervenções usa.
func (s *Service) PeriodFilter(ctx context.Context, actor lessonplan.Actor, period string) (PeriodRef, func(time.Time) bool, error) {
	year := s.terms.Today().Year()
	whole := period == "" || yearOnly.MatchString(period)
	if yearOnly.MatchString(period) {
		year, _ = strconv.Atoi(period)
	} else if period != "" {
		y, ok := term.YearOfPeriod(period)
		if !ok {
			return PeriodRef{}, nil, lessonplan.Invalid("período inválido")
		}
		year = y
	}
	tm, err := s.terms.ForTenant(ctx, actor.TenantID, year)
	if err != nil {
		return PeriodRef{}, nil, err
	}
	ref := PeriodRef{ID: strconv.Itoa(year), Name: "Ano todo"}
	if !whole {
		p, ok := tm.Period(period)
		if !ok {
			return PeriodRef{}, nil, lessonplan.Invalid("período não existe no ano letivo")
		}
		ref = PeriodRef{ID: p.ID, Name: p.Name}
	}
	return ref, func(at time.Time) bool { return inPeriod(tm, ref, whole, at) }, nil
}

// studentResults é o diagnóstico de um aluno: as provas e, por cima, a
// investigação. Diagnóstico, alunos em atenção, visão geral, pendências e
// próximo passo usam esta função, e nenhuma outra.
func (d *diagLoad) studentResults(k studentClass, facts []correction.SkillFact) []diagnosis.Result {
	return withFindings(diagnosis.Summarize(facts, d.criteria), facts, d.findings[k])
}

// withFindings põe as conclusões das investigações por cima das provas.
func withFindings(out []diagnosis.Result, facts []correction.SkillFact, found map[string]*diagnosis.Finding) []diagnosis.Result {
	if len(found) == 0 {
		return out
	}
	last := map[string]time.Time{}
	for _, f := range facts {
		if f.GradedAt.After(last[f.SkillCode]) {
			last[f.SkillCode] = f.GradedAt
		}
	}
	done := map[string]bool{}
	for i, r := range out {
		if f := found[r.SkillCode]; f != nil {
			out[i] = diagnosis.WithFinding(r, f, last[r.SkillCode])
			done[r.SkillCode] = true
		}
	}
	// Investigada sem nenhuma prova corrigida ainda.
	for code, f := range found {
		if !done[code] {
			out = append(out, diagnosis.WithFinding(diagnosis.Result{SkillCode: code, Students: 1, Status: diagnosis.StatusInsufficient,
				Confidence: diagnosis.ConfidenceLow}, f, time.Time{}))
		}
	}
	diagnosis.SortResults(out)
	return out
}

// students junta quem tem prova corrigida e quem só tem investigação.
func (d *diagLoad) students() map[studentClass][]correction.SkillFact {
	out := map[studentClass][]correction.SkillFact{}
	for _, f := range d.facts {
		k := studentClass{f.StudentID, f.ClassID}
		out[k] = append(out[k], f)
	}
	for k := range d.findings {
		if _, ok := out[k]; !ok {
			out[k] = nil
		}
	}
	return out
}

// explain acrescenta os pré-requisitos aprovados e a prioridade. Com uma
// habilidade só no recorte não dá para dizer a situação do pré-requisito, e a
// lista não vem.
func (s *Service) explain(d *diagLoad, list []SkillDiagnosis, single bool) []SkillDiagnosis {
	by := map[string]*SkillDiagnosis{}
	for i := range list {
		by[list[i].SkillCode] = &list[i]
	}
	flagged := func(st diagnosis.Status) bool {
		return st == diagnosis.StatusDifficulty || st == diagnosis.StatusHypothesis
	}
	for i := range list {
		r := &list[i]
		r.Dependents = d.graph.Dependents(r.SkillCode)
		r.Priority, r.PriorityReasons = diagnosis.Prioritize(r.Result, r.Dependents)
		if single {
			continue
		}
		for _, l := range d.graph.Requires(r.SkillCode) {
			p := PrerequisiteCheck{SkillCode: l.Requires, Justification: l.Justification, LinkVersion: l.Version, Description: s.skillText(l.Requires)}
			if x := by[l.Requires]; x != nil {
				p.Status, p.Percent, p.Questions = x.Status, x.Percent, x.Questions
				p.PossibleCause = flagged(r.Status) && flagged(x.Status)
			}
			r.Prerequisites = append(r.Prerequisites, p)
		}
	}
	return list
}

func (s *Service) skillText(code string) string {
	if s.catalog == nil {
		return ""
	}
	_, desc, _ := s.catalog.SkillDescription(code)
	return desc
}

// notAssessed são as habilidades trabalhadas em aula na turma sem nenhuma
// questão corrigida (do aluno, com aluno pedido). Não é dificuldade: é falta
// de evidência (RN-002).
func (s *Service) notAssessed(ctx context.Context, actor lessonplan.Actor, d *diagLoad, q DiagnosisQuery) ([]WorkedSkill, error) {
	out := []WorkedSkill{}
	if s.worked == nil || q.ClassID == "" || q.SkillCode != "" {
		return out, nil
	}
	from, to := time.Date(d.sc.year, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(d.sc.year+1, 1, 1, 0, 0, 0, 0, time.UTC)
	if !d.sc.whole {
		// Do começo do período ao começo do seguinte, como nas avaliações.
		for i, p := range d.sc.tm.Periods {
			if p.ID != d.sc.selected.ID {
				continue
			}
			if start, err := time.Parse("2006-01-02", p.Start); err == nil && i > 0 {
				from = start
			}
			if i+1 < len(d.sc.tm.Periods) {
				if next, err := time.Parse("2006-01-02", d.sc.tm.Periods[i+1].Start); err == nil {
					to = next
				}
			}
		}
	}
	list, err := s.worked(ctx, actor, q.ClassID, q.Subject, from, to)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, f := range d.facts {
		seen[f.SkillCode] = true
	}
	for _, by := range d.findings {
		for code := range by {
			seen[code] = true
		}
	}
	for _, w := range list {
		if seen[w.Code] {
			continue
		}
		seen[w.Code] = true
		if w.Description == "" {
			w.Description = s.skillText(w.Code)
		}
		out = append(out, w)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out, nil
}

// InvestigateStudent é um aluno com sinal, mas sem conclusão.
type InvestigateStudent struct {
	StudentID   string `json:"student_id"`
	StudentName string `json:"student_name"`
	ClassID     string `json:"class_id"`
	ClassName   string `json:"class_name"`
	Subject     string `json:"subject"`
	// Conflicting: foi bem numa avaliação e mal em outra.
	Conflicting bool             `json:"conflicting"`
	Status      diagnosis.Status `json:"status"`
	Percent     float64          `json:"percent"`
	Questions   int              `json:"questions"`
}

// InvestigateGroup são os alunos a investigar numa habilidade.
type InvestigateGroup struct {
	SkillCode   string               `json:"skill_code"`
	Description string               `json:"description,omitempty"`
	Students    []InvestigateStudent `json:"students"`
}

// causes são os pré-requisitos aprovados de uma habilidade em que o mesmo
// aluno também está em dificuldade ou hipótese.
func (s *Service) causes(g *skilllink.Graph, code string, results []diagnosis.Result) []PrerequisiteCheck {
	var out []PrerequisiteCheck
	for _, l := range g.Requires(code) {
		for _, r := range results {
			if r.SkillCode == l.Requires && (r.Status == diagnosis.StatusDifficulty || r.Status == diagnosis.StatusHypothesis) {
				out = append(out, PrerequisiteCheck{SkillCode: l.Requires, Description: s.skillText(l.Requires), Justification: l.Justification,
					Status: r.Status, Percent: r.Percent, Questions: r.Questions, PossibleCause: true, LinkVersion: l.Version})
			}
		}
	}
	return out
}
