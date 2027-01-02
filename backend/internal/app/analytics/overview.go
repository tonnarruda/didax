package analytics

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Visão geral e Evolução histórica do Radar: o que se tira do mesmo recorte
// do diagnóstico, sem outra conta.

// newWindow é a janela de "nesta semana".
const newWindow = 7 * 24 * time.Hour

// GapKind diz por que uma turma e disciplina não têm diagnóstico no período.
type GapKind string

const (
	// GapNoAssessment: nenhuma avaliação publicada no período.
	GapNoAssessment GapKind = "no_assessment"
	// GapNoSkillData: há avaliação, e nenhuma questão corrigida com
	// habilidade BNCC.
	GapNoSkillData GapKind = "no_skill_data"
	// GapInsufficient: há correção, e nenhum aluno com evidência suficiente.
	GapInsufficient GapKind = "insufficient"
)

// Gap é uma turma e disciplina sem diagnóstico no período.
type Gap struct {
	ClassID   string  `json:"class_id"`
	ClassName string  `json:"class_name"`
	Subject   string  `json:"subject"`
	Kind      GapKind `json:"kind"`
}

type classSubject struct{ class, subject string }

// statusAt é a situação mais grave que o aluno já tinha em alguma habilidade na
// data (dificuldade, hipótese ou vazia), só com o que estava corrigido ou investigado até ela. Correção
// regravada depois vale pela data da regravação.
func (d *diagLoad) statusAt(k studentClass, facts []correction.SkillFact, until time.Time) diagnosis.Status {
	old := []correction.SkillFact{}
	for _, f := range facts {
		if !f.GradedAt.After(until) {
			old = append(old, f)
		}
	}
	found := map[string]*diagnosis.Finding{}
	for code, f := range d.findings[k] {
		if !f.At.After(until) {
			found[code] = f
		}
	}
	var worst diagnosis.Status
	for _, r := range withFindings(diagnosis.Summarize(old, d.criteria), old, found) {
		switch r.Status {
		case diagnosis.StatusDifficulty:
			return r.Status
		case diagnosis.StatusHypothesis:
			worst = r.Status
		}
	}
	return worst
}

// Level é o nível de apoio de um aluno: a situação mais grave dele.
type Level string

const (
	LevelCritical     Level = "critical"
	LevelHypothesis   Level = "hypothesis"
	LevelAdequate     Level = "adequate"
	LevelInsufficient Level = "insufficient"
)

// rosterSkills é quantas habilidades vão por aluno: a escola inteira cabe
// numa resposta, e o resto está no diagnóstico do aluno.
const rosterSkills = 3

// RosterSkill é a situação do aluno numa habilidade.
type RosterSkill struct {
	SkillCode string           `json:"skill_code"`
	Status    diagnosis.Status `json:"status"`
}

// RosterStudent é um aluno avaliado, com ou sem dificuldade.
type RosterStudent struct {
	StudentID    string `json:"student_id"`
	StudentName  string `json:"student_name"`
	ClassID      string `json:"class_id"`
	ClassName    string `json:"class_name"`
	Level        Level  `json:"level"`
	Difficulties int    `json:"difficulties"`
	Hypotheses   int    `json:"hypotheses"`
	Adequate     int    `json:"adequate"`
	// Skills são as mais graves, no máximo três.
	Skills []RosterSkill `json:"skills"`
}

func rosterOf(sum AttentionSummary, results []diagnosis.Result) RosterStudent {
	out := RosterStudent{StudentID: sum.StudentID, StudentName: sum.StudentName, ClassID: sum.ClassID, ClassName: sum.ClassName,
		Difficulties: sum.Difficulties, Hypotheses: sum.Hypotheses, Level: LevelInsufficient, Skills: []RosterSkill{}}
	for _, want := range []diagnosis.Status{diagnosis.StatusDifficulty, diagnosis.StatusHypothesis, diagnosis.StatusAdequate} {
		for _, r := range results {
			if r.Status != want {
				continue
			}
			if want == diagnosis.StatusAdequate {
				out.Adequate++
			}
			if len(out.Skills) < rosterSkills {
				out.Skills = append(out.Skills, RosterSkill{r.SkillCode, r.Status})
			}
		}
	}
	switch {
	case out.Difficulties > 0:
		out.Level = LevelCritical
	case out.Hypotheses > 0:
		out.Level = LevelHypothesis
	case out.Adequate > 0:
		out.Level = LevelAdequate
	}
	return out
}

// sortRoster põe o mais urgente primeiro; no empate, o nome.
func sortRoster(list []RosterStudent) {
	rank := map[Level]int{LevelCritical: 0, LevelHypothesis: 1, LevelAdequate: 2, LevelInsufficient: 3}
	sort.Slice(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if rank[a.Level] != rank[b.Level] {
			return rank[a.Level] < rank[b.Level]
		}
		if a.Difficulties != b.Difficulties {
			return a.Difficulties > b.Difficulties
		}
		if a.Hypotheses != b.Hypotheses {
			return a.Hypotheses > b.Hypotheses
		}
		if a.StudentName != b.StudentName {
			return a.StudentName < b.StudentName
		}
		return a.StudentID+a.ClassID < b.StudentID+b.ClassID
	})
}

// gaps lista as turmas e disciplinas do recorte sem nenhum aluno com
// diagnóstico no período. measured vem de attentionFrom.
func (d *diagLoad) gaps(actor lessonplan.Actor, q DiagnosisQuery, measured map[classSubject]bool) []Gap {
	assessed, withFacts := map[classSubject]bool{}, map[classSubject]bool{}
	for _, u := range d.sc.units {
		if d.sc.whole || u.period == d.sc.selected.ID {
			assessed[classSubject{u.c.ID, classroom.SubjectKey(u.subject)}] = true
		}
	}
	for u := range d.used {
		withFacts[classSubject{u.c.ID, classroom.SubjectKey(u.subject)}] = true
	}
	out := []Gap{}
	for _, c := range d.sc.classes {
		if !c.IsActive() || len(c.Students) == 0 || (q.ClassID != "" && c.ID != q.ClassID) {
			continue
		}
		subjects := c.Subjects()
		if d.sc.scope == access.Own {
			subjects = c.SubjectsTaughtBy(actor)
		}
		seen := map[string]bool{}
		for _, subject := range subjects {
			key := classSubject{c.ID, classroom.SubjectKey(subject)}
			if strings.TrimSpace(subject) == "" || seen[key.subject] || measured[key] || (q.Subject != "" && !classroom.SameSubject(q.Subject, subject)) {
				continue
			}
			seen[key.subject] = true
			g := Gap{ClassID: c.ID, ClassName: c.Name, Subject: subject, Kind: GapNoAssessment}
			switch {
			case withFacts[key]:
				g.Kind = GapInsufficient
			case assessed[key]:
				g.Kind = GapNoSkillData
			}
			out = append(out, g)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.ClassName != b.ClassName {
			return a.ClassName < b.ClassName
		}
		if a.Subject != b.Subject {
			return a.Subject < b.Subject
		}
		return a.ClassID < b.ClassID
	})
	return out
}

// HistoryPoint é uma turma num período. Average nula é período sem nota.
type HistoryPoint struct {
	PeriodID  string   `json:"period_id"`
	Name      string   `json:"name"`
	Average   *float64 `json:"average"`
	Students  int      `json:"students"`
	Attention int      `json:"attention"`
}

// HistoryPeriod é um período do ano; Future ainda não começou.
type HistoryPeriod struct {
	PeriodRef
	Future bool `json:"future"`
}

// HistoryClass é uma turma ao longo do ano.
type HistoryClass struct {
	ClassID   string         `json:"class_id"`
	ClassName string         `json:"class_name"`
	Points    []HistoryPoint `json:"points"`
}

// History é a evolução das turmas, período a período.
type History struct {
	UpdatedAt time.Time       `json:"updated_at"`
	Year      int             `json:"year"`
	Current   PeriodRef       `json:"current"`
	Periods   []HistoryPeriod `json:"periods"`
	// Overall é a média das turmas do recorte juntas, cada aluno uma vez.
	Overall     []HistoryPoint `json:"overall"`
	Options     Options        `json:"options"`
	MinGrade    float64        `json:"min_grade"`
	SmallSample int            `json:"small_sample"`
	Classes     []HistoryClass `json:"classes"`
}

// ClassHistory é a média de cada turma em cada período do ano letivo, pela
// mesma conta dos relatórios. Vem em ordem de nome: não é ranking.
func (s *Service) ClassHistory(ctx context.Context, actor lessonplan.Actor, classID, subject string) (*History, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	q := Query{ClassID: classID, Subject: subject}.trim()
	sc, err := s.resolve(ctx, actor, q)
	if err != nil {
		return nil, err
	}
	facts, _, _, _, err := s.collect(ctx, actor.TenantID, sc, "")
	if err != nil {
		return nil, err
	}
	res := &History{UpdatedAt: s.now().UTC(), Year: sc.year, Current: sc.selected, MinGrade: sc.tm.MinGrade, SmallSample: SmallSample,
		Options: options(sc.visible, sc.classes, sc.scope, actor.UserID), Periods: []HistoryPeriod{}, Overall: []HistoryPoint{}, Classes: []HistoryClass{}}
	today := s.terms.Today().Format("2006-01-02")
	for _, p := range sc.tm.Periods {
		res.Periods = append(res.Periods, HistoryPeriod{PeriodRef{ID: p.ID, Name: p.Name}, p.Start > today})
	}
	point := func(p HistoryPeriod, fs []fact) HistoryPoint {
		st := stats(fs, nil, nil, nil, sc.tm.MinGrade, func(*unit) bool { return true })
		return HistoryPoint{PeriodID: p.ID, Name: p.Name, Average: st.Average, Students: st.Students, Attention: st.Attention}
	}
	by := map[classSubject][]fact{} // turma e período
	all := map[string][]fact{}
	for _, f := range facts {
		k := classSubject{f.u.c.ID, f.u.period}
		by[k] = append(by[k], f)
		all[f.u.period] = append(all[f.u.period], f)
	}
	for _, p := range res.Periods {
		res.Overall = append(res.Overall, point(p, all[p.ID]))
	}
	for _, c := range sc.classes {
		if q.ClassID != "" && c.ID != q.ClassID {
			continue
		}
		row := HistoryClass{ClassID: c.ID, ClassName: c.Name}
		for _, p := range res.Periods {
			row.Points = append(row.Points, point(p, by[classSubject{c.ID, p.ID}]))
		}
		res.Classes = append(res.Classes, row)
	}
	sort.Slice(res.Classes, func(i, j int) bool {
		a, b := res.Classes[i], res.Classes[j]
		if a.ClassName != b.ClassName {
			return a.ClassName < b.ClassName
		}
		return a.ClassID < b.ClassID
	})
	return res, nil
}
