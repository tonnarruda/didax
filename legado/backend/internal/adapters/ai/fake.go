// Package ai implementa a porta ports.PlanAI.
//
// Fake é determinístico e sem rede; Claude fala com a API da Anthropic. O fake é
// o padrão em teste e em AI_PROVIDER=fake — ver plan.md D5.
package ai

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Fake é um gerador determinístico, usado em teste e em desenvolvimento local.
//
// É o ponto de injeção de falha dos casos negativos: Err simula
// indisponibilidade (TC-N01), Delay + contexto com prazo simulam timeout
// (TC-N02) e OmitBNCC simula resposta sem BNCC (TC-N03).
type Fake struct {
	// Literacy configura as respostas do Letramento (SPEC-023).
	Literacy FakeLiteracy

	// Err, se definido, é devolvido por qualquer chamada.
	Err error

	// OmitBNCC gera um plano sem competências nem habilidades, que deve ser
	// rejeitado por BR-03.
	OmitBNCC bool
	// OmitBNCCFirst faz só as primeiras N gerações virem sem BNCC, para testar
	// a nova tentativa da geração (QA IA-PROFESSOR A-01).
	OmitBNCCFirst int

	// AnnualSkillCodes troca as habilidades das unidades do plano anual por
	// estes códigos (um por unidade, em ciclo), para testar a cobertura.
	AnnualSkillCodes []string

	// Delay espera antes de responder, respeitando o cancelamento do contexto.
	Delay time.Duration

	// Contadores de chamada, para asserções em teste.
	GenerateCalls  int
	TransformCalls int
	SequenceCalls  int
	// LastGenerate é o último pedido de geração, para asserções em teste.
	LastGenerate lessonplan.WizardInput
	ClarifyCalls int

	// NoQuestions faz Clarify devolver lista vazia (briefing completo).
	NoQuestions bool

	// ShortSequence devolve uma aula a menos que o pedido, para testar a
	// validação da sequência.
	ShortSequence bool

	// Origins guarda "escola|funcionalidade" marcados no contexto pela rota
	// HTTP, para testar que cada rota de IA diz de onde vem (BO-15).
	Origins []string
}

func (f *Fake) seen(ctx context.Context) {
	if o, ok := usage.OriginFrom(ctx); ok {
		f.Origins = append(f.Origins, o.TenantID+"|"+string(o.Feature))
	}
}

// ErrUnavailable é a falha genérica que o fake usa para simular a IA fora do ar.
var ErrUnavailable = errors.New("ai: provedor indisponível")

// Generate produz um plano determinístico a partir do wizard — FR-02.
func (f *Fake) Generate(ctx context.Context, in lessonplan.WizardInput) (lessonplan.Generated, error) {
	f.GenerateCalls++
	f.LastGenerate = in
	f.seen(ctx)
	if err := f.wait(ctx); err != nil {
		return lessonplan.Generated{}, err
	}
	// Mesma ordem de seções que o modelo real emite (P2.4).
	for _, section := range []string{"title", "objectives", "skills", "stages", "assessment", "notes"} {
		lessonplan.ReportProgress(ctx, section)
	}

	content := lessonplan.Content{
		Objectives: []string{
			fmt.Sprintf("Compreender os conceitos centrais de %s.", in.Theme),
			fmt.Sprintf("Aplicar %s em situações-problema.", in.Theme),
		},
		Syllabus: fmt.Sprintf(
			"Estudo de %s em %s para o %s (idioma: %s).",
			in.Theme, in.Subject, in.Grade, in.Language.Label()),
		Methodology: fmt.Sprintf(
			"Metodologia de %s.",
			in.Methodology.Label()),
		Stages: []lessonplan.Stage{
			{
				Name:            "Introdução",
				DurationMinutes: pct(in.DurationMinutes, 20),
				Description:     fmt.Sprintf("Levantamento do que a turma já sabe sobre %s.", in.Theme),
				TeacherScript:   fmt.Sprintf("Pergunte: \"O que vocês já sabem sobre %s?\"", in.Theme),
				StudentAction:   "Respondem oralmente e registram uma ideia no caderno.",
			},
			{
				Name:            "Desenvolvimento",
				DurationMinutes: pct(in.DurationMinutes, 50),
				Description:     fmt.Sprintf("Exposição dialogada de %s com exemplos.", in.Theme),
				TeacherScript:   fmt.Sprintf("Explique %s com dois exemplos e pergunte: \"Onde vocês veem isso no dia a dia?\"", in.Theme),
				StudentAction:   "Resolvem os exemplos em duplas e comparam as respostas.",
			},
			{
				Name:            "Encerramento",
				DurationMinutes: in.DurationMinutes - pct(in.DurationMinutes, 20) - pct(in.DurationMinutes, 50),
				Description:     "Sistematização coletiva e verificação de aprendizagem.",
				TeacherScript:   "Pergunte: \"O que aprendemos hoje?\" e registre as respostas no quadro.",
				StudentAction:   "Respondem a uma pergunta de saída no caderno.",
			},
		},
		Resources:  resourceList(in),
		Assessment: []string{"Participação nas atividades", "Registro no caderno"},
		Activities: []lessonplan.Activity{{
			Title:           fmt.Sprintf("Exercícios de %s", in.Theme),
			Description:     "Lista em ordem crescente de dificuldade.",
			DurationMinutes: pct(in.DurationMinutes, 20),
		}},
		Homework: fmt.Sprintf("Revisar %s e resolver os exercícios pendentes.", in.Theme),
		Notes:    "Retome os pré-requisitos com quem tiver dificuldade.",
	}

	// BR-03 — a IA sempre considera a BNCC. OmitBNCC quebra isso de propósito,
	// para o caso negativo TC-N03.
	if !f.OmitBNCC && f.GenerateCalls > f.OmitBNCCFirst {
		if len(in.Skills) > 0 {
			content.Skills = append([]lessonplan.BNCCRef(nil), in.Skills...)
			content.Competencies = []lessonplan.BNCCRef{{
				Code:        "EF00XX01",
				Description: fmt.Sprintf("Competência geral relacionada a %s.", in.Subject),
			}}
		} else {
			content.Competencies = []lessonplan.BNCCRef{{
				Code:        "EF00XX01",
				Description: fmt.Sprintf("Competência geral relacionada a %s.", in.Subject),
			}}
			content.Skills = []lessonplan.BNCCRef{{
				Code:        "EF00XX02",
				Description: fmt.Sprintf("Habilidade específica de %s aplicada a %s.", in.Subject, in.Theme),
			}}
		}
	}

	// Cada etapa trabalha as habilidades do plano (a IA não devolve campo vazio).
	for i := range content.Stages {
		for _, sk := range content.Skills {
			content.Stages[i].Skills = append(content.Stages[i].Skills, sk.Code)
		}
	}

	if in.LearningObjectives != "" {
		content.Objectives = []string{in.LearningObjectives}
	}
	if in.KnowledgeObjects != "" {
		content.Syllabus = in.KnowledgeObjects
	}

	if in.FromBook() && in.BookTitle != "" {
		content.Resources = append(content.Resources, "Livro: "+in.BookTitle)
	}
	if in.IsAnnual() {
		gen := fakeAnnual(in, content)
		if len(f.AnnualSkillCodes) > 0 {
			n := 0
			for i := range gen.Content.Annual.Periods {
				for j := range gen.Content.Annual.Periods[i].Units {
					code := f.AnnualSkillCodes[n%len(f.AnnualSkillCodes)]
					gen.Content.Annual.Periods[i].Units[j].Skills = []lessonplan.BNCCRef{{Code: code, Description: "Habilidade"}}
					n++
				}
			}
		}
		return gen, nil
	}
	title := in.Theme
	if title == "" {
		title = in.SuggestedTitle()
	}
	return lessonplan.Generated{Title: title, Content: content}, nil
}

// fakeAnnual devolve um plano anual determinístico: um período por período
// pedido (do calendário, se veio), duas unidades cada.
func fakeAnnual(in lessonplan.WizardInput, base lessonplan.Content) lessonplan.Generated {
	periods := in.TermPeriods
	if len(periods) == 0 && in.IsSinglePeriod() {
		periods = []lessonplan.AnnualPeriod{{Name: in.PeriodName()}}
	}
	if len(periods) == 0 {
		for i := 1; i <= in.PeriodKind.Count(); i++ {
			periods = append(periods, lessonplan.AnnualPeriod{Name: lessonplan.DefaultPeriodName(in.PeriodKind, i)})
		}
	}
	a := &lessonplan.Annual{PeriodKind: in.PeriodKind, PeriodNumber: in.PeriodNumber, LessonsPerWeek: in.LessonsPerWeek}
	for i, p := range periods {
		ap := lessonplan.AnnualPeriod{Name: p.Name, Assessment: []string{"Avaliação escrita do período"}}
		for j := 1; j <= 2; j++ {
			ap.Units = append(ap.Units, lessonplan.AnnualUnit{
				Title:       fmt.Sprintf("Unidade %d.%d de %s", i+1, j, in.Subject),
				Contents:    []string{fmt.Sprintf("Conteúdo %d.%d", i+1, j)},
				Skills:      []lessonplan.BNCCRef{{Code: fmt.Sprintf("EF00XX%02d", i*2+j), Description: "Habilidade do período"}},
				Lessons:     max(in.LessonsPerWeek, 1) * 4,
				Methodology: "Aulas dialogadas com exercícios em duplas.",
			})
		}
		a.Periods = append(a.Periods, ap)
	}
	c := lessonplan.Content{
		Objectives:   base.Objectives,
		Competencies: base.Competencies,
		Resources:    base.Resources,
		Notes:        "Ajuste o ritmo das unidades ao calendário da turma.",
		Annual:       a,
	}
	return lessonplan.Generated{Title: in.SuggestedTitle(), Content: c}
}

// Transform aplica uma ação de IA de forma determinística — FR-31, FR-32.
func (f *Fake) Transform(ctx context.Context, in lessonplan.TransformInput) (lessonplan.Transformed, error) {
	f.TransformCalls++
	f.seen(ctx)
	if err := f.wait(ctx); err != nil {
		return lessonplan.Transformed{}, err
	}

	out := in.Content.Clone()
	marker := "[" + string(in.Action) + "] "
	if out.Annual != nil {
		// Plano anual: marca o título de cada unidade com a ação (FR-47).
		for i := range out.Annual.Periods {
			for j := range out.Annual.Periods[i].Units {
				out.Annual.Periods[i].Units[j].Title = marker + out.Annual.Periods[i].Units[j].Title
			}
		}
		return lessonplan.Transformed{Content: out, Summary: "Plano anual: " + string(in.Action)}, nil
	}

	switch in.Action {
	case lessonplan.ActionGenerateRubric:
		out.Assessment = []string{
			"Domínio do conceito — insuficiente / em desenvolvimento / adequado / avançado",
			"Participação — insuficiente / em desenvolvimento / adequado / avançado",
		}
	case lessonplan.ActionGenerateMaterialsList:
		out.Resources = []string{"Quadro branco", "Marcadores", "Folhas de atividade", "Projetor"}
	case lessonplan.ActionGenerateHomework:
		out.Homework = "Resolver a lista de exercícios e registrar as dúvidas no caderno."
	case lessonplan.ActionGenerateExercises:
		out.Activities = append(out.Activities, lessonplan.Activity{
			Title:           "Exercícios gerados",
			Description:     "Cinco questões em ordem crescente de dificuldade.",
			DurationMinutes: 15,
		})
	case lessonplan.ActionInsertDynamic:
		out.Stages = append(out.Stages, lessonplan.Stage{
			Name:            "Dinâmica em grupo",
			DurationMinutes: 10,
			Description:     "Dinâmica curta para consolidar o conceito em duplas.",
		})
	case lessonplan.ActionInsertPracticalActivity:
		out.Activities = append(out.Activities, lessonplan.Activity{
			Title:           "Atividade prática",
			Description:     "Aplicação do conceito em um caso concreto.",
			DurationMinutes: 20,
		})
	case lessonplan.ActionInsertGroupActivity:
		out.Activities = append(out.Activities, lessonplan.Activity{
			Title:           "Atividade em grupo",
			Description:     "Trabalho colaborativo com papéis definidos.",
			DurationMinutes: 25,
		})
	case lessonplan.ActionShorten, lessonplan.ActionLengthen:
		// Como o modelo real: muda a carga horária pelas etapas (30% a menos
		// ou 50% a mais) e marca a seção alvo.
		for i := range out.Stages {
			d := out.Stages[i].DurationMinutes
			if in.Action == lessonplan.ActionShorten {
				out.Stages[i].DurationMinutes = max(d*7/10, 1)
			} else {
				out.Stages[i].DurationMinutes = d + max(d/2, 1)
			}
		}
		applyMarker(&out, in.Section, marker)
	default:
		// Ações de reescrita: marcam a seção alvo para que o teste veja a mudança.
		applyMarker(&out, in.Section, marker)
	}

	return lessonplan.Transformed{
		Content: out,
		Summary: fmt.Sprintf("Ação %q aplicada a %s.", in.Action, in.Section.Label()),
	}, nil
}

// GenerateQuestions produz questões determinísticas a partir do briefing.
func (f *Fake) GenerateQuestions(ctx context.Context, in ports.QuestionGeneration) ([]question.Input, error) {
	if err := f.wait(ctx); err != nil {
		return nil, err
	}
	diffs := in.ResolvedDifficulties()
	plan := make([]question.Type, 0, in.Count)
	if len(in.Types) == 0 {
		for i := 0; i < in.Count; i++ {
			plan = append(plan, question.TypeOpen)
		}
	} else {
		for _, item := range in.Types {
			for i := 0; i < item.Count; i++ {
				plan = append(plan, item.Type)
			}
		}
	}
	out := make([]question.Input, 0, len(plan))
	lessonplan.ReportItems(ctx, 0)
	for i, kind := range plan {
		item := question.Input{
			Prompt: fmt.Sprintf("Questão %d sobre %s.", i+1, in.Theme),
			Type:   kind, Difficulty: diffs[i%len(diffs)],
			Subject: in.Subject, Grade: in.Grade,
			SkillCodes: append([]string(nil), in.SkillCodes...), Tags: []string{in.Theme},
		}
		// Como o modelo real: sem código pedido, escolhe da lista oficial.
		if len(item.SkillCodes) == 0 && len(in.AllowedSkills) > 0 {
			item.SkillCodes = []string{in.AllowedSkills[i%len(in.AllowedSkills)].Code}
		}
		switch kind {
		case question.TypeMCQ:
			item.Choices = []string{"A", "B", "C", "D"}
			item.Answer = "A"
			item.Prompt = fmt.Sprintf("Marque a alternativa correta sobre %s (%d).", in.Theme, i+1)
		case question.TypeTrueFalse:
			item.Answer = "true"
			item.Prompt = fmt.Sprintf("Verdadeiro ou falso sobre %s (%d).", in.Theme, i+1)
		default:
			item.Answer = "Resposta modelo"
		}
		out = append(out, item)
		// Mesmo aviso por item que o modelo real emite no stream.
		lessonplan.ReportItems(ctx, len(out))
	}
	return out, nil
}

// GenerateMaterials produz um material determinístico a partir do briefing.
func (f *Fake) GenerateMaterials(ctx context.Context, in ports.MaterialGeneration) (material.Input, error) {
	if err := f.wait(ctx); err != nil {
		return material.Input{}, err
	}
	kind := material.Type(in.Type)
	if kind == "" {
		kind = material.TypeOther
	}
	out := material.Input{
		Title: in.Title, Type: kind, Subject: in.Subject, Grade: in.Grade,
		Outline: append([]string(nil), in.Outline...),
		Body:    fmt.Sprintf("Material gerado sobre %s.", in.Title),
	}
	if kind == material.TypeSlides {
		out.Slides = []material.Slide{{Layout: material.LayoutCover, Kicker: in.Subject, Title: in.Title, Bullets: []string{"O que vamos aprender hoje"}, Notes: "Apresente o tema."}}
		for _, topic := range in.Outline {
			out.Slides = append(out.Slides, material.Slide{Layout: material.LayoutBullets, Title: topic, Bullets: []string{"Ideia principal de " + topic, "Exemplo do dia a dia"}, Notes: "Pergunte à turma o que já sabe sobre " + topic + "."})
		}
	}
	return out, nil
}

// SuggestFeedback produz uma sugestão determinística de feedback.
func (f *Fake) SuggestFeedback(ctx context.Context, in ports.FeedbackInput) (string, error) {
	if err := f.wait(ctx); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s, você demonstrou compreensão. Revise as respostas e detalhe seu raciocínio.", in.StudentName), nil
}

// GradeFromScan simula extração perfeita alinhada ao gabarito.
func (f *Fake) GradeFromScan(ctx context.Context, in ports.ScanGradeInput) (ports.ScanGradeResult, error) {
	if err := f.wait(ctx); err != nil {
		return ports.ScanGradeResult{}, err
	}
	answers := make([]correction.Answer, 0, len(in.Items))
	open := map[int]float64{}
	for i, item := range in.Items {
		answers = append(answers, correction.Answer{ItemIndex: i, Text: item.Answer})
		if item.Type == "open" {
			open[i] = item.Points
		}
	}
	return ports.ScanGradeResult{
		Answers:    answers,
		OpenPoints: open,
		Feedback:   fmt.Sprintf("Leitura simulada do scan de %s (%s).", in.StudentName, in.Filename),
	}, nil
}

// GradeOpenAnswers simula a correção das discursivas: resposta igual ao
// gabarito (sem diferença de maiúsculas) vale o máximo, outra resposta vale
// metade.
func (f *Fake) GradeOpenAnswers(ctx context.Context, in ports.OpenGradeInput) (ports.OpenGradeResult, error) {
	if err := f.wait(ctx); err != nil {
		return ports.OpenGradeResult{}, err
	}
	open := make(map[int]float64, len(in.Items))
	comments := map[int]string{}
	for _, item := range in.Items {
		if strings.EqualFold(strings.TrimSpace(item.StudentAnswer), strings.TrimSpace(item.Answer)) {
			open[item.ItemIndex] = item.Points
		} else {
			open[item.ItemIndex] = item.Points / 2
			comments[item.ItemIndex] = "Resposta incompleta (correção simulada)."
		}
	}
	return ports.OpenGradeResult{OpenPoints: open, Comments: comments}, nil
}

// Chat responde como o Tuco, o mesmo assistente dos planos.
func (f *Fake) Chat(ctx context.Context, in ports.ChatInput) (string, error) {
	f.seen(ctx)
	if err := f.wait(ctx); err != nil {
		return "", err
	}
	content := ""
	if n := len(in.Messages); n > 0 {
		content = strings.ToLower(in.Messages[n-1].Content)
	}
	if in.PlanContext != "" {
		// P3.4: prova, em teste, que o plano chegou junto.
		first := strings.SplitN(in.PlanContext, "\n", 2)[0]
		return "Sobre o plano aberto — " + first, nil
	}
	switch {
	case strings.Contains(content, "turma"):
		return "Posso ajudar a acompanhar suas turmas e estudantes.", nil
	case strings.Contains(content, "evento"):
		return "Consulte o calendário para organizar seus próximos eventos.", nil
	case strings.Contains(content, "plano"):
		return "Posso ajudar você a criar um plano de aula. Use Gerar plano para abrir o assistente.", nil
	case strings.Contains(content, "habilidade") || strings.Contains(content, "bncc"):
		return "Posso explicar a habilidade da BNCC e sugerir como trabalhá-la em aula.", nil
	case strings.Contains(content, "prova") || strings.Contains(content, "avalia"):
		return "Posso ajudar a montar uma prova alinhada ao que você já ensinou.", nil
	default:
		return "Sou o Tuco. Posso gerar um plano, explicar uma habilidade da BNCC ou montar uma prova.", nil
	}
}

// wait respeita Delay e o cancelamento do contexto — assim um contexto com
// prazo curto produz o timeout de TC-N02.
func (f *Fake) wait(ctx context.Context) error {
	if f.Err != nil {
		return f.Err
	}
	if f.Delay <= 0 {
		return ctx.Err()
	}
	select {
	case <-time.After(f.Delay):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func applyMarker(c *lessonplan.Content, section lessonplan.Section, marker string) {
	prefix := func(s string) string {
		if s == "" {
			return s
		}
		return marker + s
	}

	touchStages := func() {
		for i := range c.Stages {
			c.Stages[i].Description = prefix(c.Stages[i].Description)
		}
	}
	touchActivities := func() {
		for i := range c.Activities {
			c.Activities[i].Description = prefix(c.Activities[i].Description)
		}
	}
	touchList := func(in []string) []string {
		for i := range in {
			in[i] = prefix(in[i])
		}
		return in
	}

	switch section {
	case lessonplan.SectionObjectives:
		c.Objectives = touchList(c.Objectives)
	case lessonplan.SectionSyllabus:
		c.Syllabus = prefix(c.Syllabus)
	case lessonplan.SectionMethodology:
		c.Methodology = prefix(c.Methodology)
	case lessonplan.SectionStages:
		touchStages()
	case lessonplan.SectionResources:
		c.Resources = touchList(c.Resources)
	case lessonplan.SectionAssessment:
		c.Assessment = touchList(c.Assessment)
	case lessonplan.SectionActivities:
		touchActivities()
	case lessonplan.SectionHomework:
		c.Homework = prefix(c.Homework)
	case lessonplan.SectionNotes:
		c.Notes = prefix(c.Notes)
	default: // SectionAll
		c.Objectives = touchList(c.Objectives)
		c.Syllabus = prefix(c.Syllabus)
		c.Methodology = prefix(c.Methodology)
		touchStages()
		touchActivities()
		c.Homework = prefix(c.Homework)
	}
}

func resourceList(in lessonplan.WizardInput) []string {
	if names := in.AttachmentNames(); len(names) > 0 {
		out := make([]string, 0, len(names)+1)
		out = append(out, "Quadro branco")
		for _, n := range names {
			out = append(out, n)
		}
		return out
	}
	return []string{"Quadro branco"}
}

// pct devolve a fração percentual de total, com mínimo de 1 minuto quando o
// total é positivo — uma etapa de zero minuto não faz sentido pedagógico.
func pct(total, percent int) int {
	if total <= 0 {
		return 0
	}
	v := total * percent / 100
	if v < 1 {
		return 1
	}
	return v
}

// Sequence devolve uma sequência determinística: uma aula por parte da
// unidade, com as habilidades da unidade distribuídas em rodízio.
func (f *Fake) Sequence(ctx context.Context, in lessonplan.SequenceInput) (lessonplan.SequenceOutline, error) {
	f.SequenceCalls++
	f.seen(ctx)
	if err := f.wait(ctx); err != nil {
		return lessonplan.SequenceOutline{}, err
	}
	n := in.Lessons
	if f.ShortSequence && n > 0 {
		n--
	}
	out := lessonplan.SequenceOutline{Lessons: make([]lessonplan.SequenceLesson, 0, n)}
	for i := 0; i < n; i++ {
		l := lessonplan.SequenceLesson{
			Title:      fmt.Sprintf("%s — parte %d", in.UnitTitle, i+1),
			Objectives: []string{fmt.Sprintf("Avançar em %s (etapa %d de %d).", in.UnitTitle, i+1, in.Lessons)},
			Summary:    fmt.Sprintf("Aula %d da unidade %s.", i+1, in.UnitTitle),
		}
		if len(in.Skills) > 0 {
			l.Skills = []lessonplan.BNCCRef{in.Skills[i%len(in.Skills)]}
		}
		out.Lessons = append(out.Lessons, l)
	}
	return out, nil
}

// Clarify devolve duas perguntas fixas sobre o tema, ou nenhuma.
func (f *Fake) Clarify(ctx context.Context, in lessonplan.WizardInput) (lessonplan.ClarifyOutput, error) {
	f.ClarifyCalls++
	f.seen(ctx)
	if err := f.wait(ctx); err != nil {
		return lessonplan.ClarifyOutput{}, err
	}
	if f.NoQuestions {
		return lessonplan.ClarifyOutput{Questions: []lessonplan.ClarifyQuestion{}}, nil
	}
	return lessonplan.ClarifyOutput{Questions: []lessonplan.ClarifyQuestion{
		{Question: fmt.Sprintf("Qual recorte de %s?", in.Theme), Options: []string{"Introdução ao conceito", "Revisão", "Aprofundamento"}},
		{Question: "A turma já viu o tema?", Options: []string{"Nunca viu", "Já viu, com dificuldade"}},
	}}.Clean(), nil
}

// GenerateQuiz produz um quiz determinístico (SPEC-020 QZ-06): a correta gira
// de posição a cada pergunta, como o prompt pede ao modelo real.
func (f *Fake) GenerateQuiz(ctx context.Context, in ports.QuizGeneration) (ports.QuizDraft, error) {
	if err := f.wait(ctx); err != nil {
		return ports.QuizDraft{}, err
	}
	out := ports.QuizDraft{Title: "Quiz: " + in.Theme, Questions: make([]quiz.Question, 0, in.Count)}
	lessonplan.ReportItems(ctx, 0)
	for i := 0; i < in.Count; i++ {
		out.Questions = append(out.Questions, quiz.Question{
			Type: quiz.TypeQuiz, Prompt: fmt.Sprintf("Pergunta %d sobre %s?", i+1, in.Theme),
			Choices: []string{"Alternativa A", "Alternativa B", "Alternativa C", "Alternativa D"},
			Correct: i % 4, TimeLimit: quiz.DefaultTimeLimit,
		})
		lessonplan.ReportItems(ctx, len(out.Questions))
	}
	return out, nil
}

// EditQuiz devolve o quiz com uma pergunta a mais, que cita o pedido: o
// suficiente para o teste ver que a mudança chegou e o resto voltou igual.
func (f *Fake) EditQuiz(ctx context.Context, in ports.QuizEdit) (ports.QuizDraft, error) {
	if err := f.wait(ctx); err != nil {
		return ports.QuizDraft{}, err
	}
	questions := append([]quiz.Question(nil), in.Questions...)
	questions = append(questions, quiz.Question{
		Type: quiz.TypeTrueFalse, Prompt: "Pedido aplicado: " + in.Instruction,
		Choices: []string{"Verdadeiro", "Falso"}, Correct: 0, TimeLimit: quiz.DefaultTimeLimit,
	})
	return ports.QuizDraft{Title: in.Title, Questions: questions}, nil
}
