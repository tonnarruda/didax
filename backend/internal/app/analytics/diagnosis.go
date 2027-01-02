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
	"github.com/tonnarruda/didax/backend/internal/domain/skilllink"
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
	// Current: sem Period, vale o período de hoje, e não o ano todo.
	Current bool
}

// SkillDiagnosis é o diagnóstico de uma habilidade, com a descrição oficial.
type SkillDiagnosis struct {
	diagnosis.Result
	Description string `json:"description,omitempty"`
	// Priority e os motivos dela (RF-012); vazia fora de dificuldade e
	// hipótese. Dependents é quantas habilidades dependem desta.
	Priority        diagnosis.Priority `json:"priority,omitempty"`
	PriorityReasons []string           `json:"priority_reasons,omitempty"`
	Dependents      int                `json:"dependents,omitempty"`
	// Prerequisites são os pré-requisitos aprovados e a situação deles.
	Prerequisites []PrerequisiteCheck `json:"prerequisites,omitempty"`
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
	// SmallSample é o corte de amostra pequena (F04-5), para a tela marcar.
	SmallSample int `json:"small_sample"`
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
	// NotAssessed são as habilidades trabalhadas em aula sem nenhuma questão
	// corrigida; só com turma pedida.
	NotAssessed []WorkedSkill `json:"not_assessed"`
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
	d, err := s.loadDiagnosis(ctx, actor, &q)
	if err != nil {
		return nil, err
	}
	res := s.diagnoseFrom(d, q)
	if res.NotAssessed, err = s.notAssessed(ctx, actor, d, q); err != nil {
		return nil, err
	}
	return res, nil
}

// diagnoseFrom calcula o diagnóstico de um recorte já lido. Separado da
// carga para a gestão ler uma vez só e calcular diagnóstico e atenção.
// q é a consulta já aparada por loadDiagnosis.
func (s *Service) diagnoseFrom(d *diagLoad, q DiagnosisQuery) *DiagnosisResult {
	sc, criteria, facts, periodOf, used := d.sc, d.criteria, d.facts, d.periodOf, d.used
	res := &DiagnosisResult{UpdatedAt: s.now().UTC(), Year: sc.year, Period: sc.selected, Periods: d.periods, Criteria: criteria, SmallSample: SmallSample,
		Skills: []SkillDiagnosis{}, Classes: []ClassDiagnosis{}, Students: []StudentDiagnosis{}, Assessments: []EvidenceAssessment{}, NotAssessed: []WorkedSkill{},
		Options: d.options, FactsConsidered: len(facts)}
	if len(facts) == 0 && len(d.findings) == 0 {
		res.EvidenceOmitted = q.SkillCode == ""
		res.StudentsOmitted = q.ClassID == "" && q.StudentID == ""
		return res
	}

	res.EvidenceOmitted = q.SkillCode == ""
	present := func(rs []diagnosis.Result) []SkillDiagnosis {
		out := s.explain(d, s.describe(rs), q.SkillCode != "")
		if res.EvidenceOmitted {
			for i := range out {
				out[i].Evidence = nil
			}
		}
		return out
	}
	summarize := func(fs []correction.SkillFact) []SkillDiagnosis { return present(diagnosis.Summarize(fs, criteria)) }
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
		for k, fs := range d.students() {
			c := sc.classes[k.class]
			st := StudentDiagnosis{StudentID: k.student, StudentName: studentName(c, k.student), ClassID: k.class,
				ClassName: c.Name, Skills: present(d.studentResults(k, fs))}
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
	return res
}

// diagLoad é o recorte do diagnóstico já lido: as regras de acesso, os
// critérios do ano letivo e os fatos visíveis ao ator.
type diagLoad struct {
	sc       *scoped
	criteria diagnosis.Criteria
	periods  []PeriodRef
	options  Options
	facts    []correction.SkillFact
	// periodOf dá o período de cada par avaliação|turma dos fatos.
	periodOf map[string]string
	used     map[*unit]bool
	// Radar (radar.go).
	graph          *skilllink.Graph
	findings       map[studentClass]map[string]*diagnosis.Finding
	findingSubject map[string]string
}

// loadDiagnosis resolve o recorte (mesmas regras dos indicadores) e lê os
// fatos dele. Só ficam os fatos de pares avaliação × turma visíveis: o
// professor não vê a outra disciplina da mesma avaliação de turma
// compartilhada. q é aparado no lugar.
func (s *Service) loadDiagnosis(ctx context.Context, actor lessonplan.Actor, q *DiagnosisQuery) (*diagLoad, error) {
	if s.facts == nil {
		return nil, lessonplan.Internal("diagnóstico indisponível", nil)
	}
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	q.Period, q.ClassID, q.Subject = strings.TrimSpace(q.Period), strings.TrimSpace(q.ClassID), strings.TrimSpace(q.Subject)
	q.StudentID, q.SkillCode = strings.TrimSpace(q.StudentID), strings.TrimSpace(q.SkillCode)
	sc, err := s.resolve(ctx, actor, Query{Period: q.Period, WholeYear: q.Period == "" && !q.Current, ClassID: q.ClassID, Subject: q.Subject}.trim())
	if err != nil {
		return nil, err
	}
	return s.loadDiagnosisIn(ctx, actor, sc, *q)
}

// loadDiagnosisIn lê os fatos de um recorte já resolvido. q já vem aparada
// e precisa ser a mesma consulta que gerou sc.
func (s *Service) loadDiagnosisIn(ctx context.Context, actor lessonplan.Actor, sc *scoped, q DiagnosisQuery) (*diagLoad, error) {
	d := &diagLoad{sc: sc, criteria: sc.tm.Diagnosis.OrDefault(), options: options(sc.visible, sc.classes, sc.scope, actor.UserID),
		periodOf: map[string]string{}, used: map[*unit]bool{}, findingSubject: map[string]string{}}
	if err := s.loadRadar(ctx, actor, d, q); err != nil {
		return nil, err
	}
	for _, p := range sc.tm.Periods {
		d.periods = append(d.periods, PeriodRef{ID: p.ID, Name: p.Name})
	}
	d.periods = append(d.periods, PeriodRef{ID: strconv.Itoa(sc.year), Name: "Ano todo"})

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
		return d, nil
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
	for _, f := range all {
		u := sc.units[f.AssessmentID+"|"+f.ClassID]
		if u == nil || !inPeriod(u) {
			continue
		}
		d.facts = append(d.facts, f)
		d.periodOf[f.AssessmentID+"|"+f.ClassID] = u.period
		d.used[u] = true
	}
	return d, nil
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

// AttentionQuery é o recorte da lista de alunos em atenção (F2-04). OnlyDifficulty
// deixa de fora as hipóteses.
type AttentionQuery struct {
	DiagnosisQuery
	OnlyDifficulty bool
	// Roster pede todos os alunos avaliados, e não só os sinalizados.
	Roster bool
}

// AttentionStudent é um aluno sinalizado numa habilidade.
type AttentionStudent struct {
	StudentID   string               `json:"student_id"`
	StudentName string               `json:"student_name"`
	ClassID     string               `json:"class_id"`
	ClassName   string               `json:"class_name"`
	Status      diagnosis.Status     `json:"status"`
	Confidence  diagnosis.Confidence `json:"confidence"`
	Percent     float64              `json:"percent"`
	// Points e Max: os pontos do aluno na habilidade (a foto da F2-09).
	Points      float64 `json:"points"`
	Max         float64 `json:"max"`
	Questions   int     `json:"questions"`
	Assessments int     `json:"assessments"`
	// Difficulties e Hypotheses contam as habilidades do aluno no recorte em
	// cada situação: a recorrência (PRD §7.2, "dificuldades recorrentes").
	Difficulties int `json:"difficulties"`
	Hypotheses   int `json:"hypotheses"`
	// As marcas do Radar, ao lado da situação.
	Conflicting        bool               `json:"conflicting"`
	NeedsInvestigation bool               `json:"needs_investigation"`
	Investigation      *diagnosis.Finding `json:"investigation,omitempty"`
	Priority           diagnosis.Priority `json:"priority,omitempty"`
	PriorityReasons    []string           `json:"priority_reasons,omitempty"`
	// PossibleCauses são os pré-requisitos aprovados em que o mesmo aluno
	// também está em dificuldade ou hipótese (R2). É hipótese.
	PossibleCauses []PrerequisiteCheck `json:"possible_causes,omitempty"`
	// Subject é a disciplina das avaliações que mostram a habilidade, e
	// Current diz se o aluno continua numa turma ativa. São do servidor: o
	// acompanhamento (F-02) usa os dois.
	Subject string `json:"-"`
	Current bool   `json:"-"`
	// LastGraded é a correção mais recente do aluno na habilidade.
	LastGraded time.Time `json:"-"`
}

// AttentionCoverage diz sobre quantos alunos a lista consegue falar. Conta só
// quem continua matriculado em turma ativa, uma vez cada.
type AttentionCoverage struct {
	// Enrolled são os alunos do recorte; Conclusive, os que têm evidência
	// suficiente em alguma habilidade.
	Enrolled   int
	Conclusive int
	// ByClass é Enrolled turma a turma.
	ByClass map[string]int
	// New são os alunos com dificuldade agora que não tinham nenhuma há uma
	// semana, com o que estava corrigido até lá.
	New int
}

// AttentionGroup são os alunos sinalizados numa habilidade.
type AttentionGroup struct {
	SkillCode   string `json:"skill_code"`
	Description string `json:"description,omitempty"`
	Difficulty  int    `json:"difficulty"`
	Hypothesis  int    `json:"hypothesis"`
	// Dependents é quantas habilidades dependem desta (R2).
	Dependents int                `json:"dependents,omitempty"`
	Students   []AttentionStudent `json:"students"`
	// Evaluated são os alunos com evidência suficiente nesta habilidade;
	// Enrolled, os alunos das turmas em que ela foi avaliada.
	Evaluated int `json:"evaluated"`
	Enrolled  int `json:"enrolled"`
}

// AttentionSummary é um aluno com a recorrência dele, para a lista de
// dificuldades recorrentes.
type AttentionSummary struct {
	StudentID    string   `json:"student_id"`
	StudentName  string   `json:"student_name"`
	ClassID      string   `json:"class_id"`
	ClassName    string   `json:"class_name"`
	Difficulties int      `json:"difficulties"`
	Hypotheses   int      `json:"hypotheses"`
	Skills       []string `json:"skills"`
}

// AttentionResult é a lista de alunos em atenção por habilidade (F2-04).
type AttentionResult struct {
	UpdatedAt time.Time          `json:"updated_at"`
	Year      int                `json:"year"`
	Period    PeriodRef          `json:"period"`
	Periods   []PeriodRef        `json:"periods"`
	Criteria  diagnosis.Criteria `json:"criteria"`
	// SmallSample é o corte de amostra pequena (F04-5), para a tela marcar.
	SmallSample int     `json:"small_sample"`
	Options     Options `json:"options"`
	// Groups vem da habilidade com mais alunos em dificuldade para a com menos.
	Groups []AttentionGroup `json:"groups"`
	// Students são os alunos sinalizados, do que tem mais habilidades em
	// dificuldade para o que tem menos.
	Students []AttentionSummary `json:"students"`
	// Investigate são os alunos com sinal e sem conclusão, por habilidade:
	// evidências conflitantes, hipótese ou pouca evidência com acerto baixo.
	Investigate []InvestigateGroup `json:"investigate"`
	// Roster são todos os alunos avaliados das turmas; só vem a pedido.
	Roster []RosterStudent `json:"roster,omitempty"`
	// NewThisWeek são os alunos com dificuldade ou hipótese agora e nenhuma
	// há sete dias.
	NewThisWeek int `json:"new_this_week"`
	// StudentsConsidered são os alunos com alguma correção no recorte.
	StudentsConsidered int `json:"students_considered"`
	// Coverage é do servidor (F-02): separa "sem pendência" de "sem dados".
	Coverage AttentionCoverage `json:"-"`
	// Gaps são as turmas e disciplinas sem diagnóstico no período.
	Gaps []Gap `json:"-"`
	// CurrentPeriod é o período de hoje; vazio num ano que não é o atual.
	CurrentPeriod string `json:"-"`

	measured map[classSubject]bool
}

// Attention lista, por habilidade, os alunos em dificuldade e em hipótese no
// recorte visível ao ator (mesmo acesso do diagnóstico). Cada aluno é
// diagnosticado sozinho, com as regras da F2-02: uma resposta errada isolada
// nunca o sinaliza. As evidências de um aluno vêm de Diagnose com student_id
// e skill.
func (s *Service) Attention(ctx context.Context, actor lessonplan.Actor, q AttentionQuery) (*AttentionResult, error) {
	// A recorrência conta todas as habilidades do aluno: o filtro de
	// habilidade só escolhe o grupo, depois.
	skill := strings.TrimSpace(q.SkillCode)
	q.SkillCode = ""
	d, err := s.loadDiagnosis(ctx, actor, &q.DiagnosisQuery)
	if err != nil {
		return nil, err
	}
	res := s.attentionFrom(d, q, skill)
	res.Gaps = d.gaps(actor, q.DiagnosisQuery, res.measured)
	return res, nil
}

// attentionFrom monta a lista de atenção de um recorte já lido. skill é o
// filtro de habilidade que Attention tira da consulta antes da carga.
func (s *Service) attentionFrom(d *diagLoad, q AttentionQuery, skill string) *AttentionResult {
	res := &AttentionResult{UpdatedAt: s.now().UTC(), Year: d.sc.year, Period: d.sc.selected, Periods: d.periods,
		Criteria: d.criteria, SmallSample: SmallSample, Options: d.options, Groups: []AttentionGroup{}, Students: []AttentionSummary{}, Investigate: []InvestigateGroup{}, measured: map[classSubject]bool{}}
	groups := map[string]*AttentionGroup{}
	enrolled, conclusive := map[string]bool{}, map[string]bool{}
	byClass := map[string]int{}
	inDifficulty, before := map[string]bool{}, map[string]bool{}
	inAlert, alertBefore := map[string]bool{}, map[string]bool{}
	evaluated, skillClasses := map[string]map[string]bool{}, map[string]map[string]bool{}
	mark := func(m map[string]map[string]bool, key, id string) {
		if m[key] == nil {
			m[key] = map[string]bool{}
		}
		m[key][id] = true
	}
	weekAgo := s.now().Add(-newWindow)
	for _, c := range d.sc.classes {
		if q.ClassID != "" && c.ID != q.ClassID {
			continue
		}
		for _, st := range c.Students {
			if c.IsActive() && !st.Anonymized() {
				enrolled[st.ID] = true
				byClass[c.ID]++
			}
		}
	}
	toInvestigate := map[string]*InvestigateGroup{}
	for k, fs := range d.students() {
		c := d.sc.classes[k.class]
		// Anonimizado (F4-03) não é aluno a acompanhar: sai da lista de
		// atenção e, com ela, da recuperação e da intervenção.
		if c != nil && c.IsAnonymized(k.student) {
			continue
		}
		if len(fs) > 0 {
			res.StudentsConsidered++
		}
		results := d.studentResults(k, fs)
		current := c.IsActive() && c.HasStudent(k.student)
		subjects := map[string]string{}
		lastGraded := map[string]time.Time{}
		for _, f := range fs {
			if f.GradedAt.After(lastGraded[f.SkillCode]) {
				lastGraded[f.SkillCode] = f.GradedAt
			}
			u := d.sc.units[f.AssessmentID+"|"+f.ClassID]
			if u == nil || u.subject == "" {
				continue
			}
			// Mais de uma disciplina na mesma habilidade: a primeira em ordem
			// alfabética, para a resposta não mudar de uma leitura para outra.
			if was := subjects[f.SkillCode]; was == "" || u.subject < was {
				subjects[f.SkillCode] = u.subject
			}
		}
		// A investigação encerrada também é evidência com data: depois de uma
		// intervenção, é ela que diz se a dificuldade continua.
		for code, f := range d.findings[k] {
			if f.Conclusive() && f.At.After(lastGraded[code]) {
				lastGraded[code] = f.At
			}
			if subjects[code] == "" {
				subjects[code] = d.findingSubject[k.class+"|"+k.student+"|"+code]
			}
		}
		sum := AttentionSummary{StudentID: k.student, StudentName: studentName(c, k.student), ClassID: k.class, ClassName: c.Name, Skills: []string{}}
		for _, r := range results {
			if current && r.Status != diagnosis.StatusInsufficient {
				conclusive[k.student] = true
				mark(evaluated, r.SkillCode, k.student)
				mark(skillClasses, r.SkillCode, k.class)
				res.measured[classSubject{k.class, classroom.SubjectKey(subjects[r.SkillCode])}] = true
			}
			switch r.Status {
			case diagnosis.StatusDifficulty:
				sum.Difficulties++
			case diagnosis.StatusHypothesis:
				sum.Hypotheses++
			}
			if current && r.NeedsInvestigation && (skill == "" || skill == r.SkillCode) {
				g := toInvestigate[r.SkillCode]
				if g == nil {
					g = &InvestigateGroup{SkillCode: r.SkillCode, Description: s.skillText(r.SkillCode)}
					toInvestigate[r.SkillCode] = g
				}
				g.Students = append(g.Students, InvestigateStudent{StudentID: k.student, StudentName: sum.StudentName, ClassID: k.class, ClassName: c.Name,
					Subject: subjects[r.SkillCode], Conflicting: r.Conflicting, Status: r.Status, Percent: r.Percent, Questions: r.Questions})
			}
		}
		if current && sum.Difficulties+sum.Hypotheses > 0 {
			was := d.statusAt(k, fs, weekAgo)
			inAlert[k.student] = true
			if was != "" {
				alertBefore[k.student] = true
			}
			if sum.Difficulties > 0 {
				inDifficulty[k.student] = true
				if was == diagnosis.StatusDifficulty {
					before[k.student] = true
				}
			}
		}
		if q.Roster && c.HasStudent(k.student) {
			res.Roster = append(res.Roster, rosterOf(sum, results))
		}
		for _, r := range results {
			if r.Status != diagnosis.StatusDifficulty && (r.Status != diagnosis.StatusHypothesis || q.OnlyDifficulty) {
				continue
			}
			if skill != "" && r.SkillCode != skill {
				continue
			}
			sum.Skills = append(sum.Skills, r.SkillCode)
			g := groups[r.SkillCode]
			if g == nil {
				g = &AttentionGroup{SkillCode: r.SkillCode}
				groups[r.SkillCode] = g
			}
			if r.Status == diagnosis.StatusDifficulty {
				g.Difficulty++
			} else {
				g.Hypothesis++
			}
			priority, reasons := diagnosis.Prioritize(r, d.graph.Dependents(r.SkillCode))
			g.Students = append(g.Students, AttentionStudent{
				Conflicting: r.Conflicting, NeedsInvestigation: r.NeedsInvestigation, Investigation: r.Investigation,
				Priority: priority, PriorityReasons: reasons, PossibleCauses: s.causes(d.graph, r.SkillCode, results),
				StudentID: k.student, StudentName: sum.StudentName, ClassID: k.class,
				ClassName: c.Name, Status: r.Status, Confidence: r.Confidence, Percent: r.Percent, Points: r.Points, Max: r.Max, Questions: r.Questions,
				Assessments: r.Assessments, Difficulties: sum.Difficulties, Hypotheses: sum.Hypotheses,
				Subject: subjects[r.SkillCode], Current: current, LastGraded: lastGraded[r.SkillCode]})
		}
		if len(sum.Skills) > 0 {
			res.Students = append(res.Students, sum)
		}
	}
	res.NewThisWeek = len(inAlert) - len(alertBefore)
	sortRoster(res.Roster)
	if today := s.terms.Today(); today.Year() == d.sc.year {
		res.CurrentPeriod = d.sc.tm.PeriodAt(today).ID
	}
	res.Coverage = AttentionCoverage{Enrolled: len(enrolled), Conclusive: len(conclusive), ByClass: byClass, New: len(inDifficulty) - len(before)}
	for _, g := range toInvestigate {
		sort.Slice(g.Students, func(i, j int) bool {
			a, b := g.Students[i], g.Students[j]
			if a.StudentName != b.StudentName {
				return a.StudentName < b.StudentName
			}
			return a.StudentID+a.ClassID < b.StudentID+b.ClassID
		})
		res.Investigate = append(res.Investigate, *g)
	}
	sort.Slice(res.Investigate, func(i, j int) bool {
		a, b := res.Investigate[i], res.Investigate[j]
		if len(a.Students) != len(b.Students) {
			return len(a.Students) > len(b.Students)
		}
		return a.SkillCode < b.SkillCode
	})
	for _, g := range groups {
		g.Dependents = d.graph.Dependents(g.SkillCode)
		g.Evaluated = len(evaluated[g.SkillCode])
		for id := range skillClasses[g.SkillCode] {
			g.Enrolled += byClass[id]
		}
		if s.catalog != nil {
			if _, desc, ok := s.catalog.SkillDescription(g.SkillCode); ok {
				g.Description = desc
			}
		}
		sort.Slice(g.Students, func(i, j int) bool {
			a, b := g.Students[i], g.Students[j]
			if a.Status != b.Status {
				return a.Status == diagnosis.StatusDifficulty
			}
			if a.Percent != b.Percent {
				return a.Percent < b.Percent
			}
			if a.StudentName != b.StudentName {
				return a.StudentName < b.StudentName
			}
			return a.StudentID < b.StudentID
		})
		res.Groups = append(res.Groups, *g)
	}
	sort.Slice(res.Groups, func(i, j int) bool {
		a, b := res.Groups[i], res.Groups[j]
		if a.Difficulty != b.Difficulty {
			return a.Difficulty > b.Difficulty
		}
		if a.Hypothesis != b.Hypothesis {
			return a.Hypothesis > b.Hypothesis
		}
		return a.SkillCode < b.SkillCode
	})
	sort.Slice(res.Students, func(i, j int) bool {
		a, b := res.Students[i], res.Students[j]
		if a.Difficulties != b.Difficulties {
			return a.Difficulties > b.Difficulties
		}
		if a.Hypotheses != b.Hypotheses {
			return a.Hypotheses > b.Hypotheses
		}
		if a.StudentName != b.StudentName {
			return a.StudentName < b.StudentName
		}
		return a.ClassName < b.ClassName
	})
	return res
}
