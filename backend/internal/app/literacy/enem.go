package literacy

import (
	"context"
	"sort"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Redação ENEM (SPEC-023 Fase 2).

// EnemRubricID é a matriz ENEM DIDAX.
const EnemRubricID = "rub_didax_enem"

func (s *Service) topicsReady() error {
	if s.topics == nil {
		return lessonplan.Internal("banco de temas ENEM indisponível", nil)
	}
	return nil
}

// ListTopics lista o banco de temas (DIDAX e da escola).
func (s *Service) ListTopics(ctx context.Context, actor lessonplan.Actor, f ports.TopicFilter) ([]*lit.Topic, error) {
	if err := s.topicsReady(); err != nil {
		return nil, err
	}
	if err := canView(actor); err != nil {
		return nil, err
	}
	return s.topics.ListTopics(ctx, actor.TenantID, f)
}

// GetTopic devolve um tema.
func (s *Service) GetTopic(ctx context.Context, actor lessonplan.Actor, id string) (*lit.Topic, error) {
	if err := s.topicsReady(); err != nil {
		return nil, err
	}
	if err := canView(actor); err != nil {
		return nil, err
	}
	return s.topics.FindTopic(ctx, actor.TenantID, id)
}

// CreateTopic cria um tema da escola.
func (s *Service) CreateTopic(ctx context.Context, actor lessonplan.Actor, in lit.TopicInput) (*lit.Topic, error) {
	if err := s.topicsReady(); err != nil {
		return nil, err
	}
	if err := canManage(actor); err != nil {
		return nil, err
	}
	t, err := lit.NewTopic(s.ids.NewID("top"), actor.TenantID, actor.UserID, in, s.clock.Now())
	if err != nil {
		return nil, err
	}
	return t, s.topics.InsertTopic(ctx, t)
}

// TopicDraftSource é a fonte dos textos motivadores escritos pela IA: o
// formulário exige fonte quando há texto, e o professor pode trocá-la.
const TopicDraftSource = "Texto escrito com IA no DIDAX"

// GenerateTopicInput é o pedido de tema ENEM gerado por IA.
type GenerateTopicInput struct {
	Grades     []lit.Grade
	Idea       string
	Area       string
	Difficulty string
}

// GenerateTopic gera o rascunho de um tema ENEM para o professor revisar no
// formulário do tema da escola. Não salva: quem salva é CreateTopic, depois da
// revisão. Séries e dificuldade pedidas prevalecem sobre a resposta da IA.
func (s *Service) GenerateTopic(ctx context.Context, actor lessonplan.Actor, in GenerateTopicInput) (lit.TopicInput, error) {
	if err := s.topicsReady(); err != nil {
		return lit.TopicInput{}, err
	}
	if err := canManage(actor); err != nil {
		return lit.TopicInput{}, err
	}
	if s.ai == nil {
		return lit.TopicInput{}, lessonplan.AIUnavailable(nil)
	}
	grades := in.Grades
	if len(grades) == 0 {
		grades = []lit.Grade{"EF9", "EM1", "EM2", "EM3"}
	}
	labels := make([]string, 0, len(grades))
	for _, g := range grades {
		if lit.EnemModeFor(g) == "" {
			return lit.TopicInput{}, lessonplan.Invalid("escolha séries do 9º ano ao 3º ano EM", lessonplan.FieldError{Field: "grades", Reason: "invalid"})
		}
		labels = append(labels, g.Label())
	}
	difficulty := strings.TrimSpace(in.Difficulty)
	if !validDifficulty(difficulty) {
		return lit.TopicInput{}, lessonplan.Invalid("dificuldade inválida", lessonplan.FieldError{Field: "difficulty", Reason: "invalid"})
	}
	g, err := s.ai.GenerateEnemTopic(ctx, ports.TopicGenerationInput{Grades: labels, Idea: strings.TrimSpace(in.Idea),
		Area: strings.TrimSpace(in.Area), Difficulty: difficulty})
	if err != nil {
		return lit.TopicInput{}, lessonplan.PreserveAIError(err)
	}
	theme := strings.TrimRight(strings.TrimSpace(g.Theme), ".")
	if theme == "" {
		return lit.TopicInput{}, lessonplan.AIInvalidOutput("a IA não devolveu o tema", nil)
	}
	out := lit.TopicInput{Theme: theme, Context: strings.TrimSpace(g.Context), Area: strings.TrimSpace(in.Area), Grades: grades, Difficulty: difficulty}
	if out.Area == "" {
		out.Area = strings.TrimSpace(g.Area)
	}
	if out.Difficulty == "" && validDifficulty(g.Difficulty) {
		out.Difficulty = g.Difficulty
	}
	for _, t := range g.MotivatingTexts {
		body := strings.TrimSpace(t.Body)
		if body == "" {
			continue
		}
		out.MotivatingTexts = append(out.MotivatingTexts, lit.MotivatingText{Title: strings.TrimSpace(t.Title), Body: body, Source: TopicDraftSource})
		if len(out.MotivatingTexts) == lit.MaxMotivatingTexts {
			break
		}
	}
	if len(out.MotivatingTexts) > 0 {
		out.Source = TopicDraftSource
	}
	return out, nil
}

func validDifficulty(d string) bool {
	switch d {
	case "", "facil", "media", "dificil":
		return true
	}
	return false
}

// UseTopic cria na biblioteca do professor uma proposta em rascunho a partir
// do tema, com a matriz ENEM (EN-06).
func (s *Service) UseTopic(ctx context.Context, actor lessonplan.Actor, topicID string, grade lit.Grade) (*lit.WritingPrompt, error) {
	if err := s.topicsReady(); err != nil {
		return nil, err
	}
	if err := s.promptsReady(); err != nil {
		return nil, err
	}
	if err := canManage(actor); err != nil {
		return nil, err
	}
	t, err := s.topics.FindTopic(ctx, actor.TenantID, topicID)
	if err != nil {
		return nil, err
	}
	if lit.EnemModeFor(grade) == "" {
		return nil, lessonplan.Invalid("a trilha ENEM vai do 9º ano ao 3º ano do Ensino Médio", lessonplan.FieldError{Field: "grade", Reason: "invalid"})
	}
	p, err := lit.NewPrompt(s.ids.NewID("wpr"), actor.TenantID, actor.UserID, t.ToPrompt(grade, EnemRubricID), lit.OriginManual, s.clock.Now())
	if err != nil {
		return nil, err
	}
	p.CopiedFrom = t.ID
	return p, s.prompts.InsertPrompt(ctx, p)
}

// EnemProgress é a evolução ENEM do aluno, com as recomendações (EN-07, EN-08).
type EnemProgress struct {
	StudentID       string
	Points          []lit.EnemPoint
	Recommendations []lit.Recommendation
	Grade           lit.Grade
}

// canSeeStudent: o próprio aluno; professor de uma turma do aluno; a gestão
// (coordenação: aluno de uma turma do recorte).
func (s *Service) canSeeStudent(ctx context.Context, actor lessonplan.Actor, studentID string) (lit.Grade, error) {
	classes, err := s.classes.ListClasses(ctx, actor.TenantID, "")
	if err != nil {
		return "", err
	}
	var grade lit.Grade
	teaches, sees := false, actor.Scope == nil
	for _, c := range classes {
		if !c.HasStudent(studentID) {
			continue
		}
		if g, ok := lit.ParseGrade(c.Grade); ok && (grade == "" || g.Index() > grade.Index()) {
			grade = g
		}
		if c.TaughtBy(actor) {
			teaches = true
		}
		sees = sees || actor.SeesClass(c.ID)
	}
	switch {
	case actor.Role == lessonplan.RoleStudent && actor.UserID == studentID:
	case actor.Role == lessonplan.RoleStudent:
		return "", lessonplan.NotFound("aluno não encontrado")
	case access.ScopeFor(actor, access.Literacy, access.View) == access.Tenant && sees:
	case teaches:
	default:
		return "", lessonplan.NotFound("aluno não encontrado")
	}
	return grade, nil
}

// StudentEnemProgress monta a evolução com as correções ENEM publicadas.
func (s *Service) StudentEnemProgress(ctx context.Context, actor lessonplan.Actor, studentID string) (*EnemProgress, error) {
	if err := s.submissionsReady(); err != nil {
		return nil, err
	}
	grade, err := s.canSeeStudent(ctx, actor, studentID)
	if err != nil {
		return nil, err
	}
	results, err := s.results.ListLiteracyResults(ctx, actor.TenantID, ports.ResultFilter{StudentID: studentID, Status: lit.ReviewPublished})
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	var points []lit.EnemPoint
	for _, r := range results {
		if r.EnemTotal == nil || r.PublishedAt == nil {
			continue
		}
		p := lit.EnemPoint{ResultID: r.ID, ActivityID: r.ActivityID, Total: *r.EnemTotal, Competency: map[string]int{}, Levels: map[string]string{}, PublishedAt: *r.PublishedAt}
		if a, err := s.activities.FindActivity(ctx, actor.TenantID, r.ActivityID); err == nil {
			p.Title = a.Prompt.Title
		}
		for _, c := range r.Final.Criteria {
			p.Competency[c.Key], p.Levels[c.Key] = c.Points, c.LevelLabel
			names[c.Key] = c.Name
		}
		points = append(points, p)
	}
	sort.Slice(points, func(i, j int) bool { return points[i].PublishedAt.Before(points[j].PublishedAt) })
	return &EnemProgress{StudentID: studentID, Points: points, Recommendations: lit.Recommend(points, names), Grade: grade}, nil
}

// ClassEnemStudent é a linha de um aluno na visão ENEM da turma.
type ClassEnemStudent struct {
	StudentID string
	Name      string
	Essays    int
	Last      *lit.EnemPoint
	Previous  *lit.EnemPoint
	Weakest   []string // competências mais fracas na última redação (vazio sem redação ou com todas iguais)
}

// ClassEnem é a redação ENEM de uma turma (PRD §7.7, §8.4, §12.3 "Indicadores ENEM"):
// médias por competência na última redação de cada aluno e a variação de cada um.
type ClassEnem struct {
	ClassID  string
	Name     string
	Grade    lit.Grade
	Students []ClassEnemStudent
	// Avg tem c1..c5 e total sobre a última redação de quem tem alguma; Essays conta essas.
	Avg    map[string]float64
	Essays int
}

// ClassEnemProgress monta a visão ENEM da turma, com o mesmo acesso dos indicadores da turma.
func (s *Service) ClassEnemProgress(ctx context.Context, actor lessonplan.Actor, classID string) (*ClassEnem, error) {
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
	grade, _ := lit.ParseGrade(c.Grade)
	out := &ClassEnem{ClassID: c.ID, Name: c.Name, Grade: grade, Avg: map[string]float64{}}
	cache, titles := rubricCache{}, map[string]string{}
	sum := map[string]float64{}
	for _, st := range c.Students {
		p, err := s.buildProfile(ctx, actor.TenantID, st.ID, st.Name, grade, cache, titles)
		if err != nil {
			return nil, err
		}
		row := ClassEnemStudent{StudentID: st.ID, Name: st.Name, Essays: len(p.Enem), Weakest: []string{}}
		if n := len(p.Enem); n > 0 {
			last := p.Enem[n-1]
			row.Last = &last
			if n > 1 {
				prev := p.Enem[n-2]
				row.Previous = &prev
			}
			row.Weakest = lit.WeakestCompetencies(last)
			for k, v := range last.Competency {
				sum[k] += float64(v)
			}
			sum["total"] += float64(last.Total)
			out.Essays++
		}
		out.Students = append(out.Students, row)
	}
	if out.Essays > 0 {
		for k, v := range sum {
			out.Avg[k] = round1(v / float64(out.Essays))
		}
	}
	sort.SliceStable(out.Students, func(i, j int) bool { return out.Students[i].Name < out.Students[j].Name })
	return out, nil
}
