package ai

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func TestFakeGenerate(t *testing.T) {
	t.Parallel()

	f := &Fake{}
	in := lessonplan.WizardInput{
		Subject:         "Matemática",
		Grade:           "5º ano",
		Theme:           "Frações",
		DurationMinutes: 50,
		Methodology:     lessonplan.MethodologyLecture,
		Language:        lessonplan.LanguagePTBR,
	}
	got, err := f.Generate(context.Background(), in)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if f.GenerateCalls != 1 {
		t.Fatalf("GenerateCalls = %d, want 1", f.GenerateCalls)
	}
	if got.Title != "Frações" {
		t.Fatalf("title = %q, want Frações", got.Title)
	}
	if len(got.Content.Competencies) == 0 || len(got.Content.Skills) == 0 {
		t.Fatal("esperava BNCC padrão")
	}
	if len(got.Content.Stages) != 3 {
		t.Fatalf("stages = %d, want 3", len(got.Content.Stages))
	}
}

func TestFakeGenerateWithSkills(t *testing.T) {
	t.Parallel()

	f := &Fake{}
	skill := lessonplan.BNCCRef{Code: "EF05MA03", Description: "Comparar frações"}
	in := lessonplan.WizardInput{
		Subject: "Matemática", Grade: "5º ano", Theme: "Frações",
		DurationMinutes: 50, Language: lessonplan.LanguagePTBR,
		Skills: []lessonplan.BNCCRef{skill},
	}
	got, err := f.Generate(context.Background(), in)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if len(got.Content.Skills) != 1 || got.Content.Skills[0].Code != "EF05MA03" {
		t.Fatalf("skills = %+v", got.Content.Skills)
	}
	if len(got.Content.Competencies) != 1 {
		t.Fatalf("competencies = %+v", got.Content.Competencies)
	}
}

func TestFakeGenerateOmitBNCC(t *testing.T) {
	t.Parallel()

	f := &Fake{OmitBNCC: true}
	in := lessonplan.WizardInput{
		Subject: "História", Grade: "8º ano", Theme: "Império",
		DurationMinutes: 50, Language: lessonplan.LanguagePTBR,
	}
	got, err := f.Generate(context.Background(), in)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if len(got.Content.Competencies) != 0 || len(got.Content.Skills) != 0 {
		t.Fatalf("esperava sem BNCC, got competencies=%d skills=%d",
			len(got.Content.Competencies), len(got.Content.Skills))
	}
}

func TestFakeGenerateLearningObjectivesAndKnowledgeObjects(t *testing.T) {
	t.Parallel()

	f := &Fake{}
	in := lessonplan.WizardInput{
		Subject: "Ciências", Grade: "6º ano", Theme: "Ecossistemas",
		DurationMinutes: 50, Language: lessonplan.LanguagePTBR,
		LearningObjectives: "Identificar cadeias alimentares.",
		KnowledgeObjects:   "Produtores, consumidores e decompositores.",
	}
	got, err := f.Generate(context.Background(), in)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if len(got.Content.Objectives) != 1 || got.Content.Objectives[0] != in.LearningObjectives {
		t.Fatalf("objectives = %+v", got.Content.Objectives)
	}
	if got.Content.Syllabus != in.KnowledgeObjects {
		t.Fatalf("syllabus = %q, want %q", got.Content.Syllabus, in.KnowledgeObjects)
	}
}

func TestFakeGenerateWithAttachments(t *testing.T) {
	t.Parallel()

	f := &Fake{}
	in := lessonplan.WizardInput{
		Subject: "Geografia", Grade: "7º ano", Theme: "Clima",
		DurationMinutes: 50, Language: lessonplan.LanguagePTBR,
		Attachments: []lessonplan.Attachment{{Name: "mapa.pdf"}},
	}
	got, err := f.Generate(context.Background(), in)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	resources := got.Content.Resources
	if len(resources) != 2 || resources[1] != "mapa.pdf" {
		t.Fatalf("resources = %+v", resources)
	}
}

func TestFakeGenerateErr(t *testing.T) {
	t.Parallel()

	want := errors.New("indisponível")
	f := &Fake{Err: want}
	_, err := f.Generate(context.Background(), lessonplan.WizardInput{
		Subject: "x", Grade: "y", Theme: "z", DurationMinutes: 50, Language: lessonplan.LanguagePTBR,
	})
	if !errors.Is(err, want) {
		t.Fatalf("err = %v, want %v", err, want)
	}
}

func TestFakeDelayCompletes(t *testing.T) {
	t.Parallel()

	f := &Fake{Delay: 5 * time.Millisecond}
	got, err := f.SuggestFeedback(context.Background(), ports.FeedbackInput{StudentName: "Maria"})
	if err != nil {
		t.Fatalf("SuggestFeedback: %v", err)
	}
	if !strings.Contains(got, "Maria") {
		t.Fatalf("feedback = %q", got)
	}
}

func TestFakeDelayCanceledContext(t *testing.T) {
	t.Parallel()

	f := &Fake{Delay: time.Second}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	cases := []struct {
		name string
		run  func(context.Context) error
	}{
		{
			name: "Generate",
			run: func(ctx context.Context) error {
				_, err := f.Generate(ctx, lessonplan.WizardInput{
					Subject: "x", Grade: "y", Theme: "z", DurationMinutes: 50, Language: lessonplan.LanguagePTBR,
				})
				return err
			},
		},
		{
			name: "Transform",
			run: func(ctx context.Context) error {
				_, err := f.Transform(ctx, transformFixture(lessonplan.ActionRewrite, lessonplan.SectionAll))
				return err
			},
		},
		{
			name: "GenerateQuestions",
			run: func(ctx context.Context) error {
				_, err := f.GenerateQuestions(ctx, ports.QuestionGeneration{Theme: "t", Count: 1})
				return err
			},
		},
		{
			name: "GenerateMaterials",
			run: func(ctx context.Context) error {
				_, err := f.GenerateMaterials(ctx, ports.MaterialGeneration{Title: "Slides"})
				return err
			},
		},
		{
			name: "SuggestFeedback",
			run: func(ctx context.Context) error {
				_, err := f.SuggestFeedback(ctx, ports.FeedbackInput{StudentName: "Ana"})
				return err
			},
		},
		{
			name: "Chat",
			run: func(ctx context.Context) error {
				_, err := f.Chat(ctx, ports.ChatInput{Messages: []ports.ChatTurn{{Role: "user", Content: "oi"}}})
				return err
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if err := tc.run(ctx); !errors.Is(err, context.Canceled) {
				t.Fatalf("err = %v, want context.Canceled", err)
			}
		})
	}
}

func TestFakeChat(t *testing.T) {
	t.Parallel()

	cases := []struct {
		input  string
		needle string
	}{
		{"Quais são minhas turmas?", "turmas"},
		{"Tem algum evento?", "calendário"},
		{"Quero um plano", "plano"},
		{"Explique a habilidade BNCC", "BNCC"},
		{"Montar uma prova", "prova"},
		{"Olá", "Tuco"},
	}
	f := &Fake{}
	for _, tc := range cases {
		got, err := f.Chat(context.Background(), ports.ChatInput{Messages: []ports.ChatTurn{{Role: "user", Content: tc.input}}})
		if err != nil || !strings.Contains(got, tc.needle) {
			t.Fatalf("Chat(%q) = %q, %v", tc.input, got, err)
		}
	}
}

func TestFakeTransformInsertActions(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		action lessonplan.AIAction
		check  func(t *testing.T, c lessonplan.Content)
	}{
		{
			name:   "generate_rubric",
			action: lessonplan.ActionGenerateRubric,
			check: func(t *testing.T, c lessonplan.Content) {
				if len(c.Assessment) != 2 {
					t.Fatalf("assessment = %+v", c.Assessment)
				}
			},
		},
		{
			name:   "generate_materials_list",
			action: lessonplan.ActionGenerateMaterialsList,
			check: func(t *testing.T, c lessonplan.Content) {
				if len(c.Resources) != 4 {
					t.Fatalf("resources = %+v", c.Resources)
				}
			},
		},
		{
			name:   "generate_homework",
			action: lessonplan.ActionGenerateHomework,
			check: func(t *testing.T, c lessonplan.Content) {
				if c.Homework == "" {
					t.Fatal("homework vazio")
				}
			},
		},
		{
			name:   "generate_exercises",
			action: lessonplan.ActionGenerateExercises,
			check: func(t *testing.T, c lessonplan.Content) {
				if len(c.Activities) != 2 {
					t.Fatalf("activities = %d, want 2", len(c.Activities))
				}
			},
		},
		{
			name:   "insert_dynamic",
			action: lessonplan.ActionInsertDynamic,
			check: func(t *testing.T, c lessonplan.Content) {
				if len(c.Stages) != 2 {
					t.Fatalf("stages = %d, want 2", len(c.Stages))
				}
			},
		},
		{
			name:   "insert_practical_activity",
			action: lessonplan.ActionInsertPracticalActivity,
			check: func(t *testing.T, c lessonplan.Content) {
				if len(c.Activities) != 2 {
					t.Fatalf("activities = %d, want 2", len(c.Activities))
				}
			},
		},
		{
			name:   "insert_group_activity",
			action: lessonplan.ActionInsertGroupActivity,
			check: func(t *testing.T, c lessonplan.Content) {
				if len(c.Activities) != 2 {
					t.Fatalf("activities = %d, want 2", len(c.Activities))
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := &Fake{} // um por subteste: o Fake conta chamadas sem lock
			got, err := f.Transform(context.Background(), transformFixture(tc.action, lessonplan.SectionAll))
			if err != nil {
				t.Fatalf("Transform: %v", err)
			}
			tc.check(t, got.Content)
		})
	}
}

func TestFakeTransformRewriteActionsBySection(t *testing.T) {
	t.Parallel()

	rewriteActions := []lessonplan.AIAction{
		lessonplan.ActionRewrite,
		lessonplan.ActionSimplify,
		lessonplan.ActionHarden,
		lessonplan.ActionAdaptADHD,
		lessonplan.ActionAdaptASD,
		lessonplan.ActionAdaptLowLiteracy,
		lessonplan.ActionShorten,
		lessonplan.ActionLengthen,
	}
	sections := []lessonplan.Section{
		lessonplan.SectionObjectives,
		lessonplan.SectionSyllabus,
		lessonplan.SectionMethodology,
		lessonplan.SectionStages,
		lessonplan.SectionResources,
		lessonplan.SectionAssessment,
		lessonplan.SectionActivities,
		lessonplan.SectionHomework,
		lessonplan.SectionNotes,
		lessonplan.SectionAll,
	}

	for _, action := range rewriteActions {
		for _, section := range sections {
			t.Run(string(action)+"/"+string(section), func(t *testing.T) {
				t.Parallel()
				f := &Fake{} // um por subteste: o Fake conta chamadas sem lock
				got, err := f.Transform(context.Background(), transformFixture(action, section))
				if err != nil {
					t.Fatalf("Transform: %v", err)
				}
				marker := "[" + string(action) + "] "
				if !contentHasMarker(got.Content, section, marker) {
					t.Fatalf("seção %s sem marcador %q em %+v", section, marker, got.Content)
				}
			})
		}
	}
}

func TestFakeGenerateQuestions(t *testing.T) {
	t.Parallel()

	t.Run("empty types defaults to open", func(t *testing.T) {
		t.Parallel()
		f := &Fake{} // um por subteste: o Fake conta chamadas sem lock
		got, err := f.GenerateQuestions(context.Background(), ports.QuestionGeneration{
			Theme: "Frações", Subject: "Matemática", Grade: "5º ano", Count: 2,
		})
		if err != nil {
			t.Fatalf("GenerateQuestions: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("len = %d, want 2", len(got))
		}
		for _, q := range got {
			if q.Type != question.TypeOpen {
				t.Fatalf("type = %q, want open", q.Type)
			}
			if q.Difficulty != question.DifficultyMedium {
				t.Fatalf("difficulty = %q, want medium", q.Difficulty)
			}
			if q.Answer != "Resposta modelo" {
				t.Fatalf("answer = %q", q.Answer)
			}
		}
	})

	t.Run("typed plan mcq tf open", func(t *testing.T) {
		t.Parallel()
		f := &Fake{} // um por subteste: o Fake conta chamadas sem lock
		got, err := f.GenerateQuestions(context.Background(), ports.QuestionGeneration{
			Theme: "Clima", Subject: "Ciências", Grade: "6º ano",
			Count: 3, Difficulty: question.DifficultyHard,
			SkillCodes: []string{"EF06CI01"},
			Types: []ports.QuestionTypeCount{
				{Type: question.TypeMCQ, Count: 1},
				{Type: question.TypeTrueFalse, Count: 1},
				{Type: question.TypeOpen, Count: 1},
			},
		})
		if err != nil {
			t.Fatalf("GenerateQuestions: %v", err)
		}
		if len(got) != 3 {
			t.Fatalf("len = %d, want 3", len(got))
		}
		if got[0].Type != question.TypeMCQ || len(got[0].Choices) != 4 || got[0].Answer != "A" {
			t.Fatalf("mcq = %+v", got[0])
		}
		if got[1].Type != question.TypeTrueFalse || got[1].Answer != "true" {
			t.Fatalf("tf = %+v", got[1])
		}
		if got[2].Type != question.TypeOpen {
			t.Fatalf("open = %+v", got[2])
		}
		if got[0].Difficulty != question.DifficultyHard {
			t.Fatalf("difficulty = %q, want hard", got[0].Difficulty)
		}
	})

	t.Run("cycles multiple difficulties", func(t *testing.T) {
		t.Parallel()
		f := &Fake{} // um por subteste: o Fake conta chamadas sem lock
		got, err := f.GenerateQuestions(context.Background(), ports.QuestionGeneration{
			Theme: "Frações", Subject: "Matemática", Grade: "5º ano", Count: 3,
			Difficulties: []question.Difficulty{
				question.DifficultyEasy, question.DifficultyMedium, question.DifficultyHard,
			},
		})
		if err != nil {
			t.Fatalf("GenerateQuestions: %v", err)
		}
		want := []question.Difficulty{
			question.DifficultyEasy, question.DifficultyMedium, question.DifficultyHard,
		}
		for i, q := range got {
			if q.Difficulty != want[i] {
				t.Fatalf("item %d difficulty = %q, want %q", i, q.Difficulty, want[i])
			}
		}
	})
}

func TestFakeGenerateMaterials(t *testing.T) {
	t.Parallel()

	t.Run("default type other", func(t *testing.T) {
		t.Parallel()
		f := &Fake{} // um por subteste: o Fake conta chamadas sem lock
		got, err := f.GenerateMaterials(context.Background(), ports.MaterialGeneration{
			Title: "Apostila", Subject: "História", Grade: "8º ano", Outline: []string{"Intro"},
		})
		if err != nil {
			t.Fatalf("GenerateMaterials: %v", err)
		}
		if got.Type != material.TypeOther {
			t.Fatalf("type = %q, want other", got.Type)
		}
		if got.Body == "" {
			t.Fatal("body vazio")
		}
	})

	t.Run("explicit type", func(t *testing.T) {
		t.Parallel()
		f := &Fake{} // um por subteste: o Fake conta chamadas sem lock
		got, err := f.GenerateMaterials(context.Background(), ports.MaterialGeneration{
			Title: "Slides", Type: string(material.TypeSlides), Subject: "Matemática", Grade: "9º ano",
		})
		if err != nil {
			t.Fatalf("GenerateMaterials: %v", err)
		}
		if got.Type != material.TypeSlides {
			t.Fatalf("type = %q, want slides", got.Type)
		}
	})
}

func TestFakeSuggestFeedback(t *testing.T) {
	t.Parallel()

	f := &Fake{}
	got, err := f.SuggestFeedback(context.Background(), ports.FeedbackInput{StudentName: "João"})
	if err != nil {
		t.Fatalf("SuggestFeedback: %v", err)
	}
	if got == "" || !strings.Contains(got, "João") {
		t.Fatalf("feedback = %q", got)
	}
}

func TestFakeGradeFromScan(t *testing.T) {
	t.Parallel()
	f := &Fake{}
	got, err := f.GradeFromScan(context.Background(), ports.ScanGradeInput{
		StudentName: "Maria", Filename: "prova.jpg", ContentType: "image/jpeg",
		Data: []byte("fake"),
		Items: []ports.ScanGradeItem{
			{Prompt: "Q1", Type: "mcq", Answer: "4", Points: 5},
			{Prompt: "Q2", Type: "open", Answer: "texto", Points: 5},
		},
	})
	if err != nil {
		t.Fatalf("GradeFromScan: %v", err)
	}
	if len(got.Answers) != 2 || len(got.OpenPoints) != 1 || got.OpenPoints[1] != 5 {
		t.Fatalf("result = %+v (quer pontos só da aberta)", got)
	}
	if got.Answers[0].Text != "4" || got.Answers[1].ItemIndex != 1 {
		t.Fatalf("answers = %+v", got.Answers)
	}
	if !strings.Contains(got.Feedback, "Maria") {
		t.Fatalf("feedback = %q", got.Feedback)
	}
}

func TestNewClaudeDefaults(t *testing.T) {
	t.Parallel()

	c := NewClaude(ClaudeOptions{APIKey: "test-key"})
	if c == nil {
		t.Fatal("NewClaude retornou nil")
	}
	if c.model != "claude-sonnet-5" {
		t.Fatalf("model = %q, want claude-sonnet-5", c.model)
	}
	if c.timeout != 120*time.Second {
		t.Fatalf("timeout = %v, want 120s", c.timeout)
	}
	if c.maxTokens != 8192 {
		t.Fatalf("maxTokens = %d, want 8192", c.maxTokens)
	}
}

func TestPct(t *testing.T) {
	t.Parallel()

	if pct(0, 50) != 0 {
		t.Fatalf("pct(0,50) = %d, want 0", pct(0, 50))
	}
	if pct(50, 20) != 10 {
		t.Fatalf("pct(50,20) = %d, want 10", pct(50, 20))
	}
	if pct(1, 1) != 1 {
		t.Fatalf("pct(1,1) = %d, want 1", pct(1, 1))
	}
}

func transformFixture(action lessonplan.AIAction, section lessonplan.Section) lessonplan.TransformInput {
	return lessonplan.TransformInput{
		Action:  action,
		Section: section,
		Info: lessonplan.Info{
			Title: "Plano", Subject: "Matemática", Grade: "5º ano", DurationMinutes: 50,
		},
		Content: sampleContent(),
	}
}

func sampleContent() lessonplan.Content {
	return lessonplan.Content{
		Objectives:   []string{"Objetivo 1"},
		Competencies: []lessonplan.BNCCRef{{Code: "EF05MA01", Description: "Comp"}},
		Skills:       []lessonplan.BNCCRef{{Code: "EF05MA02", Description: "Skill"}},
		Syllabus:     "Conteúdo",
		Methodology:  "Expositiva",
		Stages:       []lessonplan.Stage{{Name: "Intro", DurationMinutes: 10, Description: "Abertura"}},
		Resources:    []string{"Quadro"},
		Assessment:   []string{"Participação"},
		Activities:   []lessonplan.Activity{{Title: "Lista", Description: "Exercícios", DurationMinutes: 15}},
		Homework:     "Revisar",
		Notes:        "Observação",
	}
}

func contentHasMarker(c lessonplan.Content, section lessonplan.Section, marker string) bool {
	hasPrefix := func(s string) bool {
		return s == "" || len(s) >= len(marker) && s[:len(marker)] == marker
	}
	switch section {
	case lessonplan.SectionObjectives:
		return len(c.Objectives) > 0 && hasPrefix(c.Objectives[0])
	case lessonplan.SectionSyllabus:
		return hasPrefix(c.Syllabus)
	case lessonplan.SectionMethodology:
		return hasPrefix(c.Methodology)
	case lessonplan.SectionStages:
		return len(c.Stages) > 0 && hasPrefix(c.Stages[0].Description)
	case lessonplan.SectionResources:
		return len(c.Resources) > 0 && hasPrefix(c.Resources[0])
	case lessonplan.SectionAssessment:
		return len(c.Assessment) > 0 && hasPrefix(c.Assessment[0])
	case lessonplan.SectionActivities:
		return len(c.Activities) > 0 && hasPrefix(c.Activities[0].Description)
	case lessonplan.SectionHomework:
		return hasPrefix(c.Homework)
	case lessonplan.SectionNotes:
		return hasPrefix(c.Notes)
	default:
		return hasPrefix(c.Syllabus) && hasPrefix(c.Homework) &&
			len(c.Objectives) > 0 && hasPrefix(c.Objectives[0])
	}
}

// Compila só se o Claude e o Fake implementam a porta da IA do quiz.
var (
	_ ports.QuizAI = (*Claude)(nil)
	_ ports.QuizAI = (*Fake)(nil)
)
