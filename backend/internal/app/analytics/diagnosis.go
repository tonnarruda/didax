package analytics

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// WithSkillFacts liga a leitura do desempenho por habilidade (F2-01), usada
// pelo diagnóstico (F2-02).
func (s *Service) WithSkillFacts(r ports.SkillFactReader) *Service {
	s.facts = r
	return s
}

// WithCatalog liga a descrição oficial das habilidades no diagnóstico.
func (s *Service) WithCatalog(c ports.SkillCatalog) *Service {
	s.catalog = c
	return s
}

// DiagnosisQuery é o recorte do diagnóstico. Period vazio é o ano letivo
// atual inteiro (um bimestre sozinho raramente junta avaliações bastantes
// para a evidência mínima); "2026-2" é um período; "2026", um ano.
type DiagnosisQuery struct {
	Period    string
	ClassID   string
	Subject   string
	StudentID string
	SkillCode string
}

// SkillDiagnosis é o diagnóstico de uma habilidade, com a descrição oficial.
type SkillDiagnosis struct {
	diagnosis.Result
	Description string `json:"description,omitempty"`
}

// ClassDiagnosis é o diagnóstico das habilidades de uma turma.
type ClassDiagnosis struct {
	ClassID   string           `json:"class_id"`
	ClassName string           `json:"class_name"`
	Skills    []SkillDiagnosis `json:"skills"`
}

// StudentDiagnosis é o diagnóstico das habilidades de um aluno numa turma.
type StudentDiagnosis struct {
	StudentID   string           `json:"student_id"`
	StudentName string           `json:"student_name"`
	ClassID     string           `json:"class_id"`
	ClassName   string           `json:"class_name"`
	Skills      []SkillDiagnosis `json:"skills"`
	// History é o mesmo diagnóstico período a período, só com o aluno pedido
	// (student_id): o histórico de cada habilidade (F2-03). Cobre os períodos
	// do recorte; com o ano todo, todos.
	History []PeriodDiagnosis `json:"history,omitempty"`
}

// PeriodDiagnosis é o diagnóstico de um período.
type PeriodDiagnosis struct {
	Period PeriodRef        `json:"period"`
	Skills []SkillDiagnosis `json:"skills"`
}

// EvidenceAssessment identifica as avaliações citadas nas evidências.
type EvidenceAssessment struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Kind     string `json:"kind"`
	Subject  string `json:"subject"`
	PeriodID string `json:"period_id"`
}

// DiagnosisResult é o diagnóstico do recorte (F2-02, PRD §7.1).
type DiagnosisResult struct {
	UpdatedAt time.Time          `json:"updated_at"`
	Year      int                `json:"year"`
	Period    PeriodRef          `json:"period"`
	Periods   []PeriodRef        `json:"periods"`
	Criteria  diagnosis.Criteria `json:"criteria"`
	// Skills junta o recorte inteiro: a evidência conta questões e
	// avaliações distintas do recorte, não respostas.
	Skills []SkillDiagnosis `json:"skills"`
	// Classes é o diagnóstico de cada turma do recorte.
	Classes []ClassDiagnosis `json:"classes"`
	// Students vem só com turma ou aluno pedidos; na escola inteira seria
	// um aluno × habilidade por linha, grande demais para uma resposta.
	Students        []StudentDiagnosis `json:"students"`
	StudentsOmitted bool               `json:"students_omitted"`
	// EvidenceOmitted é verdadeiro quando as evidências não vêm: elas só vêm
	// com uma habilidade pedida (skill). Com todas as habilidades, a escola
	// de 1.000 alunos passava de 5 MB por resposta.
	EvidenceOmitted bool                 `json:"evidence_omitted"`
	Assessments     []EvidenceAssessment `json:"assessments"`
	// Options são as turmas e disciplinas que o ator vê, para os filtros.
	Options          Options `json:"options"`
	FactsConsidered  int     `json:"facts_considered"`
	SkillsConsidered int     `json:"skills_considered"`
}

// Diagnose classifica o desempenho por habilidade no recorte visível ao ator,
// com as mesmas regras de acesso dos indicadores: professor, as disciplinas
// dele nas turmas dele; coordenação, as turmas atribuídas; direção, a escola.
// Avaliações de qualquer tipo entram, simulados e as que não contam para a
// nota inclusos: medem aprendizagem.
func (s *Service) Diagnose(ctx context.Context, actor lessonplan.Actor, q DiagnosisQuery) (*DiagnosisResult, error) {
	if s.facts == nil {
		return nil, lessonplan.Internal("diagnóstico indisponível", nil)
	}
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	q.Period, q.ClassID, q.Subject = strings.TrimSpace(q.Period), strings.TrimSpace(q.ClassID), strings.TrimSpace(q.Subject)
	q.StudentID, q.SkillCode = strings.TrimSpace(q.StudentID), strings.TrimSpace(q.SkillCode)
	sc, err := s.resolve(ctx, actor, Query{Period: q.Period, WholeYear: q.Period == "", ClassID: q.ClassID, Subject: q.Subject}.trim())
	if err != nil {
		return nil, err
	}
	criteria := sc.tm.Diagnosis.OrDefault()
	res := &DiagnosisResult{UpdatedAt: s.now().UTC(), Year: sc.year, Period: sc.selected, Criteria: criteria,
		Skills: []SkillDiagnosis{}, Classes: []ClassDiagnosis{}, Students: []StudentDiagnosis{}, Assessments: []EvidenceAssessment{},
		Options: options(sc.visible, sc.classes, sc.scope, actor.UserID)}
	for _, p := range sc.tm.Periods {
		res.Periods = append(res.Periods, PeriodRef{ID: p.ID, Name: p.Name})
	}
	res.Periods = append(res.Periods, PeriodRef{ID: strconv.Itoa(sc.year), Name: "Ano todo"})

	inPeriod := func(u *unit) bool { return sc.whole || u.period == sc.selected.ID }
	var ids []string
	seen := map[string]bool{}
	for _, u := range sc.units {
		if inPeriod(u) && !seen[u.a.ID] {
			seen[u.a.ID] = true
			ids = append(ids, u.a.ID)
		}
	}
	if len(ids) == 0 {
		return res, nil
	}
	filter := ports.SkillFactFilter{AssessmentIDs: ids}
	if q.ClassID != "" {
		filter.ClassIDs = []string{q.ClassID}
	}
	if q.StudentID != "" {
		filter.StudentIDs = []string{q.StudentID}
	}
	if q.SkillCode != "" {
		filter.SkillCodes = []string{q.SkillCode}
	}
	all, err := s.facts.ListSkillFacts(ctx, actor.TenantID, filter)
	if err != nil {
		return nil, err
	}
	// Só o fato de um par avaliação × turma visível: o professor não vê a
	// outra disciplina da mesma avaliação de turma compartilhada.
	var facts []correction.SkillFact
	periodOf := map[string]string{} // assessmentID|classID → período
	used := map[*unit]bool{}
	for _, f := range all {
		u := sc.units[f.AssessmentID+"|"+f.ClassID]
		if u == nil || !inPeriod(u) {
			continue
		}
		facts = append(facts, f)
		periodOf[f.AssessmentID+"|"+f.ClassID] = u.period
		used[u] = true
	}
	res.FactsConsidered = len(facts)

	res.EvidenceOmitted = q.SkillCode == ""
	summarize := func(fs []correction.SkillFact) []SkillDiagnosis {
		out := s.describe(diagnosis.Summarize(fs, criteria))
		if res.EvidenceOmitted {
			for i := range out {
				out[i].Evidence = nil
			}
		}
		return out
	}
	res.Skills = summarize(facts)
	res.SkillsConsidered = len(res.Skills)

	byClass := map[string][]correction.SkillFact{}
	for _, f := range facts {
		byClass[f.ClassID] = append(byClass[f.ClassID], f)
	}
	for cid, fs := range byClass {
		res.Classes = append(res.Classes, ClassDiagnosis{ClassID: cid, ClassName: sc.classes[cid].Name,
			Skills: summarize(fs)})
	}
	sort.Slice(res.Classes, func(i, j int) bool { return res.Classes[i].ClassName < res.Classes[j].ClassName })

	if q.ClassID == "" && q.StudentID == "" {
		res.StudentsOmitted = true
	} else {
		type key struct{ student, class string }
		byStudent := map[key][]correction.SkillFact{}
		for _, f := range facts {
			k := key{f.StudentID, f.ClassID}
			byStudent[k] = append(byStudent[k], f)
		}
		for k, fs := range byStudent {
			c := sc.classes[k.class]
			st := StudentDiagnosis{StudentID: k.student, StudentName: studentName(c, k.student), ClassID: k.class,
				ClassName: c.Name, Skills: summarize(fs)}
			if q.StudentID != "" {
				byPeriod := map[string][]correction.SkillFact{}
				for _, f := range fs {
					pid := periodOf[f.AssessmentID+"|"+f.ClassID]
					byPeriod[pid] = append(byPeriod[pid], f)
				}
				for _, p := range sc.tm.Periods {
					if pf := byPeriod[p.ID]; len(pf) > 0 {
						st.History = append(st.History, PeriodDiagnosis{Period: PeriodRef{ID: p.ID, Name: p.Name}, Skills: summarize(pf)})
					}
				}
			}
			res.Students = append(res.Students, st)
		}
		sort.Slice(res.Students, func(i, j int) bool {
			if res.Students[i].ClassName != res.Students[j].ClassName {
				return res.Students[i].ClassName < res.Students[j].ClassName
			}
			return res.Students[i].StudentID < res.Students[j].StudentID
		})
	}

	cited := map[string]bool{}
	for u := range used {
		if cited[u.a.ID] {
			continue
		}
		cited[u.a.ID] = true
		res.Assessments = append(res.Assessments, EvidenceAssessment{ID: u.a.ID, Title: u.a.Title,
			Kind: string(u.a.Kind.Effective()), Subject: u.subject, PeriodID: u.period})
	}
	sort.Slice(res.Assessments, func(i, j int) bool { return res.Assessments[i].ID < res.Assessments[j].ID })
	return res, nil
}

// describe acrescenta a descrição oficial (e a grafia oficial do código).
func (s *Service) describe(rs []diagnosis.Result) []SkillDiagnosis {
	out := make([]SkillDiagnosis, 0, len(rs))
	for _, r := range rs {
		d := SkillDiagnosis{Result: r}
		if s.catalog != nil {
			if _, desc, ok := s.catalog.SkillDescription(r.SkillCode); ok {
				d.Description = desc
			}
		}
		out = append(out, d)
	}
	return out
}

// studentName é o nome do aluno na lista da turma (vazio se saiu da turma).
func studentName(c *classroom.Class, id string) string {
	for _, st := range c.Students {
		if st.ID == id {
			return st.Name
		}
	}
	return ""
}
