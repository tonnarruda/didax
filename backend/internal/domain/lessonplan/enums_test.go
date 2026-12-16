package lessonplan

import "testing"

func TestStatusValid(t *testing.T) {
	t.Parallel()
	assertValid(t, "Status", []validCase[Status]{
		{StatusDraft, true}, {StatusPublished, true}, {StatusArchived, true}, {StatusTrashed, true},
		{"unknown", false},
	})
}

func TestOriginValid(t *testing.T) {
	t.Parallel()
	assertValid(t, "Origin", []validCase[Origin]{
		{OriginManual, true}, {OriginAI, true}, {OriginDuplicate, true},
		{"imported", false},
	})
}

func TestRoleValid(t *testing.T) {
	t.Parallel()
	assertValid(t, "Role", []validCase[Role]{
		{RoleProfessor, true}, {RoleCoordinator, true}, {RoleAdmin, true}, {RoleStudent, true},
		{"guest", false},
	})
}

func TestShareTargetValid(t *testing.T) {
	t.Parallel()
	assertValid(t, "ShareTarget", []validCase[ShareTarget]{
		{ShareTargetUser, true}, {ShareTargetClass, true}, {ShareTargetSchool, true},
		{"team", false},
	})
}

func TestShareAccessValid(t *testing.T) {
	t.Parallel()
	assertValid(t, "ShareAccess", []validCase[ShareAccess]{
		{ShareAccessView, true}, {ShareAccessEdit, true},
		{"admin", false},
	})
}

func TestMethodologyValidAndLabel(t *testing.T) {
	t.Parallel()
	assertValid(t, "Methodology", []validCase[Methodology]{
		{"", true}, {MethodologyLecture, true}, {MethodologyFlippedClass, true},
		{MethodologyProjectBased, true}, {MethodologyGamification, true}, {MethodologyBlendedLearning, true},
		{MethodologyProblemBased, true}, {MethodologyHandsOn, true},
		{MethodologyFiveE, true}, {MethodologyInquiry, true}, {MethodologyCaseStudy, true},
		{"desconhecida", false},
	})
	assertLabels(t, "Methodology", []labelCase[Methodology]{
		{"", "a critério do planejador"},
		{MethodologyLecture, "aula expositiva"},
		{MethodologyFlippedClass, "sala invertida"},
		{MethodologyProjectBased, "aprendizagem baseada em projetos"},
		{MethodologyGamification, "gamificação"},
		{MethodologyBlendedLearning, "ensino híbrido"},
		{MethodologyProblemBased, "aprendizagem baseada em problemas"},
		{MethodologyHandsOn, "atividade prática (mão na massa)"},
		{"custom", "custom"},
	})
}

func TestLanguageValidAndLabel(t *testing.T) {
	t.Parallel()
	assertValid(t, "Language", []validCase[Language]{
		{LanguagePTBR, true}, {LanguageEN, true}, {LanguageES, true},
		{"fr", false},
	})
	assertLabels(t, "Language", []labelCase[Language]{
		{LanguagePTBR, "Português do Brasil"},
		{LanguageEN, "English"},
		{LanguageES, "Español"},
		{"xx", "xx"},
	})
}

func TestClassLevelValidAndLabel(t *testing.T) {
	t.Parallel()
	assertValid(t, "ClassLevel", []validCase[ClassLevel]{
		{ClassLevelWellBelow, true}, {ClassLevelBelow, true},
		{ClassLevelAdequate, true}, {ClassLevelAbove, true},
		{"invalid", false},
	})
	assertLabels(t, "ClassLevel", []labelCase[ClassLevel]{
		{ClassLevelWellBelow, "muito abaixo do esperado"},
		{ClassLevelBelow, "abaixo do esperado"},
		{ClassLevelAdequate, "adequado ao esperado"},
		{ClassLevelAbove, "acima do esperado"},
		{"x", "x"},
	})
}

func TestClassResourceValidAndLabel(t *testing.T) {
	t.Parallel()
	assertValid(t, "ClassResource", []validCase[ClassResource]{
		{ResourceProjector, true}, {ResourceComputer, true}, {ResourceTablets, true},
		{ResourceInternet, true}, {ResourceLab, true}, {ResourcePrinted, true},
		{"quadro", false},
	})
	assertLabels(t, "ClassResource", []labelCase[ClassResource]{
		{ResourceProjector, "projetor"},
		{ResourceComputer, "computador"},
		{ResourceTablets, "tablets"},
		{ResourceInternet, "internet"},
		{ResourceLab, "laboratório"},
		{ResourcePrinted, "material impresso"},
		{"x", "x"},
	})
}

func TestExportFormatValid(t *testing.T) {
	t.Parallel()
	assertValid(t, "ExportFormat", []validCase[ExportFormat]{
		{ExportJSON, true}, {ExportMarkdown, true}, {ExportHTML, true},
		{ExportPDF, true}, {"docx", false},
	})
}

func TestSectionValidAndLabel(t *testing.T) {
	t.Parallel()
	assertValid(t, "Section", []validCase[Section]{
		{SectionAll, true}, {SectionObjectives, true}, {SectionSyllabus, true},
		{SectionMethodology, true}, {SectionStages, true}, {SectionResources, true},
		{SectionAssessment, true}, {SectionActivities, true}, {SectionHomework, true},
		{SectionNotes, true},
		{"footer", false},
	})
	assertLabels(t, "Section", []labelCase[Section]{
		{SectionAll, "o plano inteiro"},
		{SectionObjectives, "os objetivos de aprendizagem"},
		{SectionSyllabus, "o conteúdo programático"},
		{SectionMethodology, "a metodologia"},
		{SectionStages, "as etapas do desenvolvimento da aula"},
		{SectionResources, "a lista de recursos"},
		{SectionAssessment, "os critérios de avaliação"},
		{SectionActivities, "as atividades"},
		{SectionHomework, "a tarefa de casa"},
		{SectionNotes, "as observações"},
		{"other", "other"},
	})
}

func TestAIActionValidInstructionHandoff(t *testing.T) {
	t.Parallel()

	assertValid(t, "AIAction", []validCase[AIAction]{
		{ActionRewrite, true}, {ActionSimplify, true}, {ActionHarden, true},
		{ActionAdaptADHD, true}, {ActionAdaptASD, true}, {ActionAdaptLowLiteracy, true},
		{ActionShorten, true}, {ActionLengthen, true},
		{ActionInsertDynamic, true}, {ActionInsertPracticalActivity, true},
		{ActionInsertGroupActivity, true}, {ActionGenerateExercises, true},
		{ActionGenerateRubric, true}, {ActionGenerateMaterialsList, true},
		{ActionGenerateHomework, true}, {ActionGenerateSlides, true},
		{ActionGenerateAssessment, true},
		{"unknown", false},
	})

	instructions := map[AIAction]string{
		ActionRewrite:                 "Reescreva com nova redação todos os textos do plano: objetivos, conteúdo, metodologia, a descrição, a fala do professor e a ação dos alunos de cada etapa, as atividades, a avaliação, a tarefa e as observações. Não copie frases da versão atual. Mantenha o mesmo conteúdo, as mesmas habilidades, o mesmo nível de exigência e a mesma duração total.",
		ActionSimplify:                "Simplifique a linguagem e reduza a carga cognitiva, sem remover conteúdo essencial.",
		ActionHarden:                  "Aumente o nível de exigência: aprofunde conceitos e exija mais autonomia dos alunos.",
		ActionAdaptADHD:               "Adapte para alunos com TDAH: blocos curtos, instruções em passos, pontos de movimentação e checagens frequentes de atenção.",
		ActionAdaptASD:                "Adapte para alunos com TEA: rotina previsível e explicitada, linguagem literal sem metáforas, apoio visual e antecipação de transições.",
		ActionAdaptLowLiteracy:        "Adapte para alunos com baixa alfabetização: frases curtas, vocabulário concreto, apoio em imagens e oralidade, e leitura compartilhada.",
		ActionShorten:                 "Reduza a duração total do plano, preservando os objetivos de aprendizagem e ajustando as durações das etapas.",
		ActionLengthen:                "Amplie a duração total do plano, aprofundando as etapas e ajustando as durações.",
		ActionInsertDynamic:           "Insira uma dinâmica de grupo curta em ponto adequado do desenvolvimento da aula.",
		ActionInsertPracticalActivity: "Insira uma atividade prática de aplicação do conteúdo.",
		ActionInsertGroupActivity:     "Insira uma atividade colaborativa em grupo, com divisão de papéis explícita.",
		ActionGenerateExercises:       "Gere exercícios sobre o conteúdo e acrescente-os às atividades, em ordem crescente de dificuldade.",
		ActionGenerateRubric:          "Gere uma rubrica de avaliação com critérios observáveis e níveis de desempenho, substituindo os critérios atuais. Escreva-a em `assessment`, um item por critério (de 3 a 5 critérios), no formato \"Critério: Insuficiente — …; Básico — …; Adequado — …; Avançado — …\", cada item com no máximo 600 caracteres.",
		ActionGenerateMaterialsList:   "Gere a lista completa de materiais necessários para executar o plano, substituindo a lista de recursos.",
		ActionGenerateHomework:        "Gere uma tarefa de casa coerente com o conteúdo e com a duração adequada à série.",
	}
	for action, want := range instructions {
		if got := action.Instruction(); got != want {
			t.Fatalf("%s Instruction = %q, want %q", action, got, want)
		}
	}
	if got := ActionGenerateSlides.Instruction(); got != "" {
		t.Fatalf("handoff Instruction = %q, want empty", got)
	}
	if !ActionGenerateSlides.IsHandoff() || ActionGenerateSlides.HandoffModule() != "slides" {
		t.Fatalf("slides handoff incorreto")
	}
	if !ActionGenerateAssessment.IsHandoff() || ActionGenerateAssessment.HandoffModule() != "avaliacoes" {
		t.Fatalf("assessment handoff incorreto")
	}
	if ActionRewrite.IsHandoff() || ActionRewrite.HandoffModule() != "" {
		t.Fatalf("rewrite não deveria ser handoff")
	}
	if got := AIAction("x").Instruction(); got != "" {
		t.Fatalf("unknown Instruction = %q, want empty", got)
	}
}

type validCase[T interface {
	~string
	Valid() bool
}] struct {
	value T
	ok    bool
}

type labelCase[T interface {
	~string
	Label() string
}] struct {
	value T
	label string
}

func assertValid[T interface {
	~string
	Valid() bool
}](t *testing.T, name string, cases []validCase[T]) {
	t.Helper()
	for _, c := range cases {
		if got := c.value.Valid(); got != c.ok {
			t.Fatalf("%s(%q).Valid() = %v, want %v", name, c.value, got, c.ok)
		}
	}
}

func assertLabels[T interface {
	~string
	Label() string
}](t *testing.T, name string, cases []labelCase[T]) {
	t.Helper()
	for _, c := range cases {
		if got := c.value.Label(); got != c.label {
			t.Fatalf("%s(%q).Label() = %q, want %q", name, c.value, got, c.label)
		}
	}
}

func TestMethodologyGuidanceCoversAll(t *testing.T) {
	for _, m := range []Methodology{MethodologyLecture, MethodologyFlippedClass, MethodologyProjectBased,
		MethodologyProblemBased, MethodologyHandsOn, MethodologyGamification, MethodologyBlendedLearning,
		MethodologyFiveE, MethodologyInquiry, MethodologyCaseStudy} {
		if m.Guidance() == "" {
			t.Errorf("%s sem orientação para a IA", m)
		}
	}
	if Methodology("").Guidance() != "" {
		t.Error("metodologia vazia não deve orientar a IA")
	}
}
