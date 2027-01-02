// Package analytics é o serviço único dos indicadores (F1-08). Dashboards,
// relatórios e PDF leem daqui; as definições são as do catálogo
// (specs/019-evolucao-prd/indicadores.md). Mudar uma conta é mudar o
// catálogo e este pacote, juntos.
package analytics

import (
	"context"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/gradebook"
	"github.com/tonnarruda/didax/backend/internal/app/terms"
	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
	"github.com/tonnarruda/didax/backend/internal/ports"

	"golang.org/x/sync/errgroup"
)

// Terms é o que o serviço usa do ano letivo.
type Terms interface {
	Today() time.Time
	ForTenant(ctx context.Context, tenantID string, year int) (*term.Term, error)
}

// Service calcula os indicadores.
type Service struct {
	classes     ports.ClassRepository
	assessments ports.AssessmentRepository
	scores      ports.ScoreReader
	terms       Terms
	now         func() time.Time
	// names dá o nome dos professores das turmas (recorte por professor).
	names func(ctx context.Context, classes ...*classroom.Class) map[string]string
	// facts e catalog servem o diagnóstico por habilidade (F2-02).
	facts   ports.SkillFactReader
	catalog ports.SkillCatalog
	// Radar: conclusões das investigações, pré-requisitos aprovados e o que foi
	// trabalhado em aula.
	investigations ports.InvestigationRepository
	links          ports.SkillLinkRepository
	worked         WorkedSkills
	// audit registra o relatório executivo (F4-05).
	audit ports.AuditRecorder
}

// WithTeacherNames liga os nomes dos professores (classes.Service.TeacherNames).
func (s *Service) WithTeacherNames(fn func(ctx context.Context, classes ...*classroom.Class) map[string]string) *Service {
	s.names = fn
	return s
}

// New monta o serviço.
func New(classes ports.ClassRepository, assessments ports.AssessmentRepository, scores ports.ScoreReader, t Terms) *Service {
	return &Service{classes: classes, assessments: assessments, scores: scores, terms: t, now: time.Now}
}

// WithClock fixa o momento gravado em updated_at.
func (s *Service) WithClock(now func() time.Time) *Service {
	s.now = now
	return s
}

// MinDifficultSample é o mínimo de notas para uma avaliação entrar em
// conteúdos difíceis (I-09).
const MinDifficultSample = 5

// yearOnly é o valor de Query.Period para o ano todo: o ano com 4 dígitos.
var yearOnly = regexp.MustCompile(`^\d{4}$`)

// Query é o recorte pedido. Period vazio é o período atual; "2026-2" é um
// período; "2026" é o ano todo. Os outros campos filtram (vazio não filtra).
type Query struct {
	Period string
	// WholeYear com Period vazio é o ano todo do ano atual.
	WholeYear    bool
	ClassID      string
	Subject      string
	Grade        string
	TeacherID    string
	StudentID    string
	AssessmentID string
	// Compare é o segundo período do comparativo (F4-04): outro período ou
	// outro ano ("2026-1", "2025"). Só o relatório comparativo usa.
	Compare string
}

// PeriodRef identifica um período ou o ano todo.
type PeriodRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Stats é o que todo grupo traz (I-02, I-04, I-07).
type Stats struct {
	// Average é a média do grupo (I-02); nula sem nota válida.
	Average *float64 `json:"average"`
	// Students são os alunos com nota válida no grupo.
	Students int `json:"students"`
	// Attention são os alunos em atenção (I-04).
	Attention int `json:"attention"`
	// Assessments são as avaliações válidas do grupo (I-06).
	Assessments int `json:"assessments"`
	// Graded e Pending são os envios corrigidos e pendentes (I-07).
	Graded  int `json:"graded"`
	Pending int `json:"pending"`
}

// Group é uma linha de recorte (turma, disciplina, série, professor).
type Group struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Stats
}

// Overview é o resumo do recorte inteiro.
type Overview struct {
	Stats
	// Exams são provas e simulados; Activities, trabalhos e atividades (I-06).
	Exams      int `json:"exams"`
	Activities int `json:"activities"`
	// CorrectionRate é corrigidos ÷ envios, de 0 a 100 (I-07); nula sem envio.
	CorrectionRate *float64 `json:"correction_rate"`
	// Classes, Enrolled e Teachers são as contagens da I-10.
	Classes  int `json:"classes"`
	Enrolled int `json:"enrolled"`
	Teachers int `json:"teachers"`
	// InactiveClasses são as turmas encerradas ou arquivadas que o ator vê.
	InactiveClasses int `json:"inactive_classes"`
	// WithoutGrade são os alunos matriculados no recorte sem nenhuma nota
	// válida (I-11): ficam fora das médias e da atenção, e é aí que se perdem.
	WithoutGrade int `json:"without_grade"`
}

// Band é uma faixa da distribuição (I-05).
type Band struct {
	Label string  `json:"label"`
	Min   float64 `json:"min"`
	Max   float64 `json:"max"`
	Count int     `json:"count"`
}

// AssessmentRow é uma avaliação do recorte (relatório por avaliação, I-09).
type AssessmentRow struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Kind     string   `json:"kind"`
	Subject  string   `json:"subject"`
	PeriodID string   `json:"period_id"`
	Counts   bool     `json:"counts"`
	Classes  []string `json:"classes"`
	// CreatedAt ordena as avaliações no tempo (série do painel da turma).
	CreatedAt time.Time `json:"created_at"`
	// Average é a média simples das notas (simulado incluso).
	Average  *float64 `json:"average"`
	Students int      `json:"students"`
	Graded   int      `json:"graded"`
	Pending  int      `json:"pending"`
}

// StudentRow é um aluno com nota no recorte (I-01, I-03).
type StudentRow struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	ClassID   string  `json:"class_id"`
	ClassName string  `json:"class_name"`
	Average   float64 `json:"average"`
	Graded    int     `json:"graded"`
	Attention bool    `json:"attention"`
}

// EvolutionPoint é a média do grupo num período do ano (I-08).
type EvolutionPoint struct {
	PeriodID  string   `json:"period_id"`
	Name      string   `json:"name"`
	Average   *float64 `json:"average"`
	Students  int      `json:"students"`
	Attention int      `json:"attention"`
}

// Filters ecoa o recorte aplicado.
type Filters struct {
	ClassID      string `json:"class_id,omitempty"`
	Subject      string `json:"subject,omitempty"`
	Grade        string `json:"grade,omitempty"`
	TeacherID    string `json:"teacher_id,omitempty"`
	StudentID    string `json:"student_id,omitempty"`
	AssessmentID string `json:"assessment_id,omitempty"`
}

// Option é um valor possível de filtro.
type Option struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// Options são os valores dos seletores de filtro, dentro do que o ator vê.
type Options struct {
	Classes  []Option `json:"classes"`
	Subjects []string `json:"subjects"`
	Grades   []string `json:"grades"`
	Teachers []Option `json:"teachers"`
}

// Result é a resposta do serviço.
type Result struct {
	UpdatedAt time.Time   `json:"updated_at"`
	Year      int         `json:"year"`
	Period    PeriodRef   `json:"period"`
	Periods   []PeriodRef `json:"periods"`
	MinGrade  float64     `json:"min_grade"`
	// SmallSample é o corte de amostra pequena (F04-5), para a tela marcar.
	SmallSample int     `json:"small_sample"`
	Filters     Filters `json:"filters"`
	Options     Options `json:"options"`
	// Empty é verdadeiro quando nenhum aluno tem nota válida no recorte.
	Empty        bool             `json:"empty"`
	Overview     Overview         `json:"overview"`
	Distribution []Band           `json:"distribution"`
	ByClass      []Group          `json:"by_class"`
	BySubject    []Group          `json:"by_subject"`
	ByGrade      []Group          `json:"by_grade"`
	ByTeacher    []Group          `json:"by_teacher"`
	ByAssessment []AssessmentRow  `json:"by_assessment"`
	Students     []StudentRow     `json:"students"`
	Attention    []StudentRow     `json:"attention"`
	Difficult    []AssessmentRow  `json:"difficult"`
	Evolution    []EvolutionPoint `json:"evolution"`
}

// unit é uma avaliação numa turma: é nesse nível que se sabe a disciplina
// (F1-02) e o professor dela.
type unit struct {
	a       *assessment.Assessment
	c       *classroom.Class
	subject string
	teacher string
	period  string
	counts  bool
	weight  float64
}

// fact é uma nota válida.
type fact struct {
	u       *unit
	student string
	name    string
	score   float64
}

// Compute devolve os indicadores do recorte pedido.
func (s *Service) Compute(ctx context.Context, actor lessonplan.Actor, q Query) (*Result, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	q = q.trim()
	sc, err := s.resolve(ctx, actor, q)
	if err != nil {
		return nil, err
	}
	scope, year, tm, selected, whole := sc.scope, sc.year, sc.tm, sc.selected, sc.whole
	visible, classes, units := sc.visible, sc.classes, sc.units

	// Os nomes dos professores só dependem das turmas: buscam junto com as
	// notas, em vez de depois delas.
	var names map[string]string
	namesDone := make(chan struct{})
	go func() {
		defer close(namesDone)
		if s.names != nil {
			names = s.names(ctx, visible...)
			if names == nil {
				names = map[string]string{}
			}
		}
	}()
	facts, graded, pending, rows, err := s.collect(ctx, actor.TenantID, sc, q.StudentID)
	<-namesDone
	if err != nil {
		return nil, err
	}
	if q.StudentID != "" {
		// Relatório do aluno: só as avaliações que ele recebeu.
		mine := map[*unit]bool{}
		for _, r := range rows {
			if r.StudentID == q.StudentID {
				mine[units[r.AssessmentID+"|"+r.ClassID]] = true
			}
		}
		for k, u := range units {
			if !mine[u] {
				delete(units, k)
			}
		}
	}
	sort.SliceStable(facts, func(i, j int) bool {
		if facts[i].u.c.Name != facts[j].u.c.Name {
			return facts[i].u.c.Name < facts[j].u.c.Name
		}
		return facts[i].student < facts[j].student
	})

	inPeriod := func(u *unit) bool { return whole || u.period == selected.ID }
	res := &Result{
		UpdatedAt: s.now().UTC(), Year: year, Period: selected, MinGrade: tm.MinGrade, SmallSample: SmallSample,
		Filters: Filters{ClassID: q.ClassID, Subject: q.Subject, Grade: q.Grade, TeacherID: q.TeacherID, StudentID: q.StudentID, AssessmentID: q.AssessmentID},
		Options: options(visible, classes, scope, actor.UserID),
	}
	for _, p := range tm.Periods {
		res.Periods = append(res.Periods, PeriodRef{ID: p.ID, Name: p.Name})
	}
	res.Periods = append(res.Periods, PeriodRef{ID: strconv.Itoa(year), Name: "Ano todo"})

	var cut []fact
	for _, f := range facts {
		if inPeriod(f.u) {
			cut = append(cut, f)
		}
	}
	cutUnits := map[*unit]bool{}
	for _, u := range units {
		if inPeriod(u) {
			cutUnits[u] = true
		}
	}
	min := tm.MinGrade

	// Visão geral.
	res.Overview.Stats = stats(cut, cutUnits, graded, pending, min, func(*unit) bool { return true })
	seenA := map[string]bool{}
	for u := range cutUnits {
		if seenA[u.a.ID] {
			continue
		}
		seenA[u.a.ID] = true
		switch u.a.Kind.Effective() {
		case assessment.KindExam, assessment.KindMock:
			res.Overview.Exams++
		default:
			res.Overview.Activities++
		}
	}
	if total := res.Overview.Graded + res.Overview.Pending; total > 0 {
		rate := round1(float64(res.Overview.Graded) * 100 / float64(total))
		res.Overview.CorrectionRate = &rate
	}
	cutClasses, enrolledIDs, teachers := counts(classes, q, scope, actor.UserID)
	res.Overview.Classes, res.Overview.Teachers = len(cutClasses), teachers
	res.Overview.Enrolled = len(enrolledIDs)
	graded1, _ := perStudent(cut)
	for id := range enrolledIDs {
		if graded1[id] == nil {
			res.Overview.WithoutGrade++
		}
	}
	for _, c := range visible {
		if !c.IsActive() {
			res.Overview.InactiveClasses++
		}
	}
	res.Empty = res.Overview.Students == 0

	// Alunos, atenção e distribuição.
	res.Students = students(cut, min)
	res.Attention = []StudentRow{}
	res.Distribution = bands()
	for _, st := range res.Students {
		if st.Attention {
			res.Attention = append(res.Attention, st)
		}
		for i := range res.Distribution {
			if st.Average >= res.Distribution[i].Min && (st.Average <= res.Distribution[i].Max || i == len(res.Distribution)-1) {
				res.Distribution[i].Count++
				break
			}
		}
	}
	sort.SliceStable(res.Attention, func(i, j int) bool { return res.Attention[i].Average < res.Attention[j].Average })

	// Recortes.
	res.ByClass = groups(cut, cutUnits, graded, pending, min, func(u *unit) (string, string) { return u.c.ID, u.c.Name })
	// Turma do recorte sem avaliação nenhuma também aparece, com "—": é a
	// que mais precisa de atenção da coordenação.
	listed := map[string]bool{}
	for _, g := range res.ByClass {
		listed[g.Key] = true
	}
	for _, c := range cutClasses {
		if !listed[c.ID] {
			res.ByClass = append(res.ByClass, Group{Key: c.ID, Label: c.Name})
		}
	}
	sort.SliceStable(res.ByClass, func(i, j int) bool { return res.ByClass[i].Label < res.ByClass[j].Label })
	res.BySubject = groups(cut, cutUnits, graded, pending, min, func(u *unit) (string, string) { return u.subject, u.subject })
	res.ByGrade = groups(cut, cutUnits, graded, pending, min, func(u *unit) (string, string) { return u.c.Grade, u.c.Grade })
	res.ByTeacher = groups(cut, cutUnits, graded, pending, min, func(u *unit) (string, string) { return u.teacher, u.teacher })
	res.ByAssessment = assessmentRows(cut, cutUnits, graded, pending)
	res.Difficult = []AssessmentRow{}
	for _, a := range res.ByAssessment {
		// Amostra mínima: uma nota baixa sozinha não faz um conteúdo difícil.
		if a.Average != nil && *a.Average < min && a.Students >= MinDifficultSample {
			res.Difficult = append(res.Difficult, a)
		}
	}
	sort.SliceStable(res.Difficult, func(i, j int) bool { return *res.Difficult[i].Average < *res.Difficult[j].Average })

	// Evolução: o ano inteiro, com os mesmos filtros.
	res.Evolution = []EvolutionPoint{}
	for _, p := range tm.Periods {
		pt := EvolutionPoint{PeriodID: p.ID, Name: p.Name}
		var pf []fact
		for _, f := range facts {
			if f.u.period == p.ID {
				pf = append(pf, f)
			}
		}
		st := stats(pf, nil, nil, nil, min, func(*unit) bool { return true })
		pt.Average, pt.Students, pt.Attention = st.Average, st.Students, st.Attention
		res.Evolution = append(res.Evolution, pt)
	}
	nameTeachers(res, names)
	return res, nil
}

// collect lê as notas do recorte: as válidas viram fatos; as não
// corrigidas contam como pendentes. studentID filtra um aluno ("" todos).
func (s *Service) collect(ctx context.Context, tenantID string, sc *scoped, studentID string) ([]fact, map[*unit]int, map[*unit]int, []ports.ScoreRow, error) {
	rows, err := s.scores.ListScores(ctx, tenantID, sc.ids)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	var facts []fact
	pending := map[*unit]int{}
	graded := map[*unit]int{}
	for _, r := range rows {
		u := sc.units[r.AssessmentID+"|"+r.ClassID]
		if u == nil || (studentID != "" && r.StudentID != studentID) {
			continue
		}
		if r.Status != correction.StatusGraded || r.Score == nil {
			pending[u]++
			continue
		}
		graded[u]++
		facts = append(facts, fact{u: u, student: r.StudentID, name: r.StudentName, score: *r.Score})
	}
	return facts, graded, pending, rows, nil
}

// scoped é o recorte visível ao ator: o ano e o período pedidos, as turmas e
// os pares avaliação × turma válidos. Indicadores (Compute) e diagnóstico por
// habilidade (Diagnose) partem dele, para as regras de acesso serem as mesmas.
type scoped struct {
	scope    access.Scope
	year     int
	tm       *term.Term
	selected PeriodRef
	whole    bool
	visible  []*classroom.Class
	classes  map[string]*classroom.Class
	// units são os pares avaliação × turma do ano inteiro (o período é
	// filtrado depois), pela chave assessmentID|classID.
	units map[string]*unit
	ids   []string
}

// resolve monta o recorte. q já vem aparado (trim).
func (s *Service) resolve(ctx context.Context, actor lessonplan.Actor, q Query) (*scoped, error) {
	scope := access.ScopeFor(actor, access.Analytics, access.View)
	if scope == access.None {
		return nil, lessonplan.Forbidden("indicadores não estão disponíveis para este perfil")
	}

	// Ano e período pedidos.
	today := s.terms.Today()
	year := today.Year()
	switch {
	case q.Period == "":
	case yearOnly.MatchString(q.Period):
		year, _ = strconv.Atoi(q.Period)
	default:
		y, ok := term.YearOfPeriod(q.Period)
		if !ok {
			return nil, lessonplan.Invalid("período inválido")
		}
		year = y
	}
	// Ano letivo, turmas e avaliações não dependem um do outro: saem juntos.
	// Com o banco longe da API (~180 ms por ida), em sequência eram 3 esperas.
	owner := ""
	if scope == access.Own {
		owner = actor.UserID
	}
	var (
		tm   *term.Term
		all  []*classroom.Class
		asms []*assessment.Assessment
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() (err error) {
		tm, err = s.terms.ForTenant(gctx, actor.TenantID, year)
		return err
	})
	g.Go(func() (err error) {
		all, err = s.classes.ListClasses(gctx, actor.TenantID, owner)
		return err
	})
	g.Go(func() (err error) {
		asms, err = s.assessments.ListAssessments(gctx, actor.TenantID, "", ports.AssessmentFilter{ForAnalytics: true})
		return err
	})
	if err := g.Wait(); err != nil {
		return nil, err
	}
	var selected PeriodRef
	whole := false
	switch {
	case q.Period == "" && q.WholeYear:
		whole = true
		selected = PeriodRef{ID: strconv.Itoa(year), Name: "Ano todo"}
	case q.Period == "":
		p := tm.PeriodAt(today)
		selected = PeriodRef{ID: p.ID, Name: p.Name}
	case yearOnly.MatchString(q.Period):
		whole = true
		selected = PeriodRef{ID: q.Period, Name: "Ano todo"}
	default:
		p, ok := tm.Period(q.Period)
		if !ok {
			return nil, lessonplan.Invalid("período não existe no ano letivo")
		}
		selected = PeriodRef{ID: p.ID, Name: p.Name}
	}

	// Turmas visíveis: professor, as dele; coordenação, as atribuídas.
	classes := map[string]*classroom.Class{}
	var visible []*classroom.Class
	for _, c := range all {
		if scope == access.Own && len(c.SubjectsTaughtBy(actor)) == 0 {
			continue
		}
		if !actor.SeesClass(c.ID) {
			continue
		}
		// Só as turmas do ano pedido (F1-18): a turma de 2026 não entra nos
		// indicadores de 2027, nem nos filtros da tela.
		if c.Year() != year {
			continue
		}
		visible = append(visible, c)
		// Encerrada ou arquivada fica fora, a não ser pedida pelo nome (F1-03).
		// De ano que já passou, a encerrada conta: depois da virada todas
		// estão encerradas, e o ano tem que continuar consultável.
		pastEnded := year < today.Year() && c.Status.Effective() == classroom.StatusEnded
		if !c.IsActive() && !pastEnded && q.ClassID != c.ID {
			continue
		}
		classes[c.ID] = c
	}
	if q.ClassID != "" && classes[q.ClassID] == nil {
		return nil, lessonplan.NotFound("turma não encontrada")
	}

	// Avaliações válidas do ano, em pares avaliação × turma.
	periodOf := s.periodResolver(ctx, actor.TenantID, tm)
	units := map[string]*unit{} // assessmentID|classID
	ids := []string{}
	for _, a := range asms {
		// Arquivar não apaga notas: o boletim também conta (gradebook.compute).
		if a.Status != assessment.StatusPublished && a.Status != assessment.StatusArchived {
			continue
		}
		pid, err := periodOf(a)
		if err != nil {
			return nil, err
		}
		if y, ok := term.YearOfPeriod(pid); !ok || y != year {
			continue
		}
		if _, ok := tm.Period(pid); !ok {
			continue
		}
		used := false
		for _, cid := range a.ClassIDs {
			c := classes[cid]
			if c == nil {
				continue
			}
			subject, ok := gradebook.SubjectOf(c, a)
			if !ok {
				subject = ""
			}
			// O professor vê só as disciplinas dele na turma (F1-02).
			if scope == access.Own && (subject == "" || !c.SubjectTaughtBy(actor, subject)) {
				continue
			}
			u := &unit{a: a, c: c, subject: subject, period: pid, counts: a.CountsTowardGrade(), weight: gradebook.Weight(a)}
			if subject != "" {
				u.teacher = teacherOf(c, subject)
			}
			if !q.match(u) {
				continue
			}
			units[a.ID+"|"+cid] = u
			used = true
		}
		if used {
			ids = append(ids, a.ID)
		}
	}

	return &scoped{scope: scope, year: year, tm: tm, selected: selected, whole: whole,
		visible: visible, classes: classes, units: units, ids: ids}, nil
}

// nameTeachers troca o ID pelo nome do professor nos rótulos. names nil
// (serviço sem diretório de nomes) deixa os rótulos como estão.
func nameTeachers(res *Result, names map[string]string) {
	if names == nil {
		return
	}
	label := func(id string) string {
		if n := names[id]; n != "" {
			return n
		}
		return id
	}
	for i := range res.ByTeacher {
		res.ByTeacher[i].Label = label(res.ByTeacher[i].Key)
	}
	sort.SliceStable(res.ByTeacher, func(i, j int) bool { return res.ByTeacher[i].Label < res.ByTeacher[j].Label })
	for i := range res.Options.Teachers {
		res.Options.Teachers[i].Label = label(res.Options.Teachers[i].ID)
	}
	sort.SliceStable(res.Options.Teachers, func(i, j int) bool { return res.Options.Teachers[i].Label < res.Options.Teachers[j].Label })
}

func (q Query) trim() Query {
	q.Period = strings.TrimSpace(q.Period)
	q.ClassID = strings.TrimSpace(q.ClassID)
	q.Subject = strings.TrimSpace(q.Subject)
	q.Grade = strings.TrimSpace(q.Grade)
	q.TeacherID = strings.TrimSpace(q.TeacherID)
	q.StudentID = strings.TrimSpace(q.StudentID)
	q.AssessmentID = strings.TrimSpace(q.AssessmentID)
	q.Compare = strings.TrimSpace(q.Compare)
	return q
}

// match aplica os filtros, menos período e aluno.
func (q Query) match(u *unit) bool {
	return (q.ClassID == "" || u.c.ID == q.ClassID) &&
		(q.Subject == "" || strings.EqualFold(u.subject, q.Subject)) &&
		(q.Grade == "" || u.c.Grade == q.Grade) &&
		(q.TeacherID == "" || u.teacher == q.TeacherID) &&
		(q.AssessmentID == "" || u.a.ID == q.AssessmentID)
}

// periodResolver devolve o período da avaliação: o gravado ou, nas antigas,
// o da data de criação (o mesmo do boletim). Guarda os anos já lidos.
func (s *Service) periodResolver(ctx context.Context, tenantID string, current *term.Term) func(*assessment.Assessment) (string, error) {
	cache := map[int]*term.Term{current.Year: current}
	return func(a *assessment.Assessment) (string, error) {
		if a.PeriodID != "" {
			return a.PeriodID, nil
		}
		at := a.CreatedAt.In(terms.Location)
		t := cache[at.Year()]
		if t == nil {
			var err error
			if t, err = s.terms.ForTenant(ctx, tenantID, at.Year()); err != nil {
				return "", err
			}
			cache[at.Year()] = t
		}
		return t.PeriodAt(at).ID, nil
	}
}

func teacherOf(c *classroom.Class, subject string) string {
	for _, t := range c.Teachers {
		if t.Subject == subject {
			return t.TeacherID
		}
	}
	return ""
}

// wacc acumula a média ponderada de um aluno (I-01).
type wacc struct {
	sum, w float64
	n      int
	name   string
	class  *classroom.Class
}

func (a *wacc) mean() float64 { return round1(a.sum / a.w) }

// perStudent junta as notas que contam para a média, por aluno.
func perStudent(facts []fact) (map[string]*wacc, []string) {
	acc := map[string]*wacc{}
	order := []string{}
	for _, f := range facts {
		if !f.u.counts {
			continue
		}
		a := acc[f.student]
		if a == nil {
			a = &wacc{class: f.u.c}
			acc[f.student] = a
			order = append(order, f.student)
		}
		a.sum += f.score * f.u.weight
		a.w += f.u.weight
		a.n++
		if f.name != "" {
			a.name = f.name
		}
	}
	return acc, order
}

// stats calcula média do grupo (média das médias), atenção e envios.
func stats(facts []fact, units map[*unit]bool, graded, pending map[*unit]int, min float64, in func(*unit) bool) Stats {
	var st Stats
	acc, order := perStudent(facts)
	var sum float64
	for _, id := range order {
		m := acc[id].mean()
		sum += m
		if m < min {
			st.Attention++
		}
	}
	st.Students = len(order)
	if st.Students > 0 {
		avg := round1(sum / float64(st.Students))
		st.Average = &avg
	}
	seen := map[string]bool{}
	for u := range units {
		if !in(u) {
			continue
		}
		if !seen[u.a.ID] {
			seen[u.a.ID] = true
			st.Assessments++
		}
		st.Graded += graded[u]
		st.Pending += pending[u]
	}
	return st
}

// groups monta um recorte; chave vazia (ex.: disciplina não reconhecida)
// fica fora dele.
func groups(facts []fact, units map[*unit]bool, graded, pending map[*unit]int, min float64, key func(*unit) (string, string)) []Group {
	labels := map[string]string{}
	byKey := map[string][]fact{}
	for u := range units {
		if k, l := key(u); k != "" {
			labels[k] = l
		}
	}
	for _, f := range facts {
		if k, _ := key(f.u); k != "" {
			byKey[k] = append(byKey[k], f)
		}
	}
	out := []Group{}
	for k, l := range labels {
		k := k
		st := stats(byKey[k], units, graded, pending, min, func(u *unit) bool { kk, _ := key(u); return kk == k })
		out = append(out, Group{Key: k, Label: l, Stats: st})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Label < out[j].Label })
	return out
}

func students(facts []fact, min float64) []StudentRow {
	acc, order := perStudent(facts)
	out := make([]StudentRow, 0, len(order))
	for _, id := range order {
		a := acc[id]
		m := a.mean()
		out = append(out, StudentRow{ID: id, Name: a.name, ClassID: a.class.ID, ClassName: a.class.Name, Average: m, Graded: a.n, Attention: m < min})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func assessmentRows(facts []fact, units map[*unit]bool, graded, pending map[*unit]int) []AssessmentRow {
	rows := map[string]*AssessmentRow{}
	sums := map[string]float64{}
	for u := range units {
		r := rows[u.a.ID]
		if r == nil {
			r = &AssessmentRow{ID: u.a.ID, Title: u.a.Title, Kind: string(u.a.Kind.Effective()), Subject: u.subject, PeriodID: u.period, Counts: u.counts, Classes: []string{}, CreatedAt: u.a.CreatedAt}
			rows[u.a.ID] = r
		}
		r.Classes = append(r.Classes, u.c.Name)
		r.Graded += graded[u]
		r.Pending += pending[u]
		if r.Subject != u.subject {
			r.Subject = "" // a mesma avaliação em disciplinas diferentes por turma
		}
	}
	for _, f := range facts {
		r := rows[f.u.a.ID]
		r.Students++
		sums[f.u.a.ID] += f.score
	}
	out := make([]AssessmentRow, 0, len(rows))
	for id, r := range rows {
		if r.Students > 0 {
			avg := round1(sums[id] / float64(r.Students))
			r.Average = &avg
		}
		sort.Strings(r.Classes)
		out = append(out, *r)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Title != out[j].Title {
			return out[i].Title < out[j].Title
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// counts são as contagens da I-10 no recorte.
func counts(classes map[string]*classroom.Class, q Query, scope access.Scope, userID string) ([]*classroom.Class, map[string]bool, int) {
	var inCut []*classroom.Class
	students := map[string]bool{}
	teachers := map[string]bool{}
	for _, c := range classes {
		if (q.ClassID != "" && c.ID != q.ClassID) || (q.Grade != "" && c.Grade != q.Grade) {
			continue
		}
		if q.StudentID != "" && !enrolled(c, q.StudentID) {
			continue
		}
		hit := false
		for _, t := range c.Teachers {
			if q.Subject != "" && !strings.EqualFold(t.Subject, q.Subject) {
				continue
			}
			if q.TeacherID != "" && t.TeacherID != q.TeacherID {
				continue
			}
			if scope == access.Own && t.TeacherID != userID {
				continue
			}
			hit = true
			teachers[t.TeacherID] = true
		}
		if !hit && (q.Subject != "" || q.TeacherID != "" || scope == access.Own) {
			continue
		}
		inCut = append(inCut, c)
		for _, st := range c.Students {
			if q.StudentID == "" || st.ID == q.StudentID {
				students[st.ID] = true
			}
		}
	}
	return inCut, students, len(teachers)
}

func enrolled(c *classroom.Class, studentID string) bool {
	for _, st := range c.Students {
		if st.ID == studentID {
			return true
		}
	}
	return false
}

// options são os valores dos filtros. O professor vê só os vínculos dele:
// as outras disciplinas da turma dariam um relatório vazio.
func options(visible []*classroom.Class, active map[string]*classroom.Class, scope access.Scope, userID string) Options {
	o := Options{Classes: []Option{}, Subjects: []string{}, Grades: []string{}, Teachers: []Option{}}
	subj, grades, teachers := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, c := range visible {
		if active[c.ID] == nil && !c.IsActive() {
			continue
		}
		o.Classes = append(o.Classes, Option{ID: c.ID, Label: c.Name})
		if c.Grade != "" && !grades[c.Grade] {
			grades[c.Grade] = true
			o.Grades = append(o.Grades, c.Grade)
		}
		for _, t := range c.Teachers {
			if scope == access.Own && t.TeacherID != userID {
				continue
			}
			if !subj[t.Subject] {
				subj[t.Subject] = true
				o.Subjects = append(o.Subjects, t.Subject)
			}
			if !teachers[t.TeacherID] {
				teachers[t.TeacherID] = true
				o.Teachers = append(o.Teachers, Option{ID: t.TeacherID, Label: t.TeacherID})
			}
		}
	}
	sort.Slice(o.Classes, func(i, j int) bool { return o.Classes[i].Label < o.Classes[j].Label })
	sort.Strings(o.Subjects)
	sort.Strings(o.Grades)
	return o
}

// bands são as faixas da I-05.
func bands() []Band {
	return []Band{
		{Label: "0–2,9", Min: 0, Max: 2.9},
		{Label: "3–4,9", Min: 3, Max: 4.9},
		{Label: "5–5,9", Min: 5, Max: 5.9},
		{Label: "6–7,9", Min: 6, Max: 7.9},
		{Label: "8–10", Min: 8, Max: 10},
	}
}

func round1(v float64) float64 {
	if v < 0 {
		return -round1(-v)
	}
	// A folga absorve o erro do ponto flutuante: 6,45 vira 6,449999… e
	// arredondava para 6,4.
	return float64(int64(v*10+0.5+1e-6)) / 10
}
