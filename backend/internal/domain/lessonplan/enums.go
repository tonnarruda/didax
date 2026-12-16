package lessonplan

// Status é o estado do plano — ver spec.md §2.
type Status string

const (
	StatusDraft     Status = "draft"
	StatusPublished Status = "published"
	StatusArchived  Status = "archived"
	StatusTrashed   Status = "trashed"
)

func (s Status) Valid() bool {
	switch s {
	case StatusDraft, StatusPublished, StatusArchived, StatusTrashed:
		return true
	}
	return false
}

// Origin registra como o plano nasceu.
type Origin string

const (
	OriginManual    Origin = "manual"
	OriginAI        Origin = "ai"
	OriginDuplicate Origin = "duplicate"
)

func (o Origin) Valid() bool {
	switch o {
	case OriginManual, OriginAI, OriginDuplicate:
		return true
	}
	return false
}

// Role é o papel do ator — ver spec.md §5.
type Role string

const (
	RoleProfessor   Role = "professor"
	RoleCoordinator Role = "coordenador"
	RoleAdmin       Role = "administrador"
	// RoleDirector é a direção da escola (F1-01, PRD §3.2): visão estratégica,
	// só leitura da escola inteira (D3). Quem gerencia é o administrador.
	RoleDirector Role = "diretor"
	RoleStudent  Role = "aluno"
	// RoleGuardian é o responsável pelo aluno (F4-02). Fora da matriz de
	// permissões: só alcança o portal (lista branca no servidor HTTP).
	RoleGuardian Role = "responsavel"
)

func (r Role) Valid() bool {
	switch r {
	case RoleProfessor, RoleCoordinator, RoleAdmin, RoleDirector, RoleStudent, RoleGuardian:
		return true
	}
	return false
}

// ShareTarget é o destinatário de um compartilhamento — FR-27.
type ShareTarget string

const (
	ShareTargetUser   ShareTarget = "user"
	ShareTargetClass  ShareTarget = "class"
	ShareTargetSchool ShareTarget = "school"
)

func (t ShareTarget) Valid() bool {
	switch t {
	case ShareTargetUser, ShareTargetClass, ShareTargetSchool:
		return true
	}
	return false
}

// ShareAccess é o nível de acesso concedido — FR-29.
type ShareAccess string

const (
	ShareAccessView ShareAccess = "view"
	ShareAccessEdit ShareAccess = "edit"
)

func (a ShareAccess) Valid() bool {
	return a == ShareAccessView || a == ShareAccessEdit
}

// Methodology são as metodologias da etapa 6 do wizard — PRD §7.
type Methodology string

const (
	MethodologyLecture         Methodology = "aula_expositiva"
	MethodologyFlippedClass    Methodology = "sala_invertida"
	MethodologyProjectBased    Methodology = "abp"
	MethodologyGamification    Methodology = "gamificacao"
	MethodologyBlendedLearning Methodology = "ensino_hibrido"
	// MethodologyProblemBased é a aprendizagem baseada em problemas. "abp"
	// continua sendo a de projetos: planos antigos já gravaram esse valor.
	MethodologyProblemBased Methodology = "aprendizagem_problemas"
	MethodologyHandsOn      Methodology = "mao_na_massa"
	// P2.6
	MethodologyFiveE     Methodology = "modelo_5e"
	MethodologyInquiry   Methodology = "investigacao"
	MethodologyCaseStudy Methodology = "estudo_caso"
)

func (m Methodology) Valid() bool {
	switch m {
	case "", MethodologyLecture, MethodologyFlippedClass, MethodologyProjectBased,
		MethodologyGamification, MethodologyBlendedLearning,
		MethodologyProblemBased, MethodologyHandsOn,
		MethodologyFiveE, MethodologyInquiry, MethodologyCaseStudy:
		return true
	}
	return false
}

// Label devolve o rótulo em português, usado no prompt da IA e na exportação.
func (m Methodology) Label() string {
	switch m {
	case "":
		return "a critério do planejador"
	case MethodologyLecture:
		return "aula expositiva"
	case MethodologyFlippedClass:
		return "sala invertida"
	case MethodologyProjectBased:
		return "aprendizagem baseada em projetos"
	case MethodologyGamification:
		return "gamificação"
	case MethodologyBlendedLearning:
		return "ensino híbrido"
	case MethodologyProblemBased:
		return "aprendizagem baseada em problemas"
	case MethodologyHandsOn:
		return "atividade prática (mão na massa)"
	case MethodologyFiveE:
		return "modelo 5E"
	case MethodologyInquiry:
		return "aprendizagem por investigação"
	case MethodologyCaseStudy:
		return "estudo de caso"
	}
	return string(m)
}

// Guidance diz à IA como a metodologia molda as etapas da aula. Vazio quando
// o nome já basta.
func (m Methodology) Guidance() string {
	switch m {
	case MethodologyLecture:
		return "exposição curta intercalada com perguntas à turma; o professor conduz, os alunos respondem e registram"
	case MethodologyFlippedClass:
		return "o contato inicial com o conteúdo é antes da aula (tarefa prévia); a aula é para resolver dúvidas e aplicar"
	case MethodologyProjectBased:
		return "um produto final concreto guia a aula; as etapas avançam o projeto e terminam com algo entregue ou apresentado"
	case MethodologyProblemBased:
		return "a aula começa por um problema real e aberto; os alunos investigam e propõem soluções antes da sistematização"
	case MethodologyHandsOn:
		return "a maior parte do tempo é manipulação de material concreto ou experimento; o conceito sai da prática"
	case MethodologyGamification:
		return "regras, desafios e pontuação organizam a participação; o jogo serve ao objetivo de aprendizagem"
	case MethodologyBlendedLearning:
		return "alterna momentos com tecnologia e momentos presenciais, como estações por rotação"
	case MethodologyFiveE:
		return "use exatamente cinco etapas, nesta ordem e com estes nomes: Engajar, Explorar, Explicar, Elaborar, Avaliar"
	case MethodologyInquiry:
		return "parte de uma pergunta investigável; os alunos levantam hipóteses, coletam evidências e concluem"
	case MethodologyCaseStudy:
		return "a turma analisa um caso real ou verossímil, discute perspectivas e aplica os conceitos para decidir"
	}
	return ""
}

// Language é o idioma do material gerado no wizard.
type Language string

const (
	LanguagePTBR Language = "pt-BR"
	LanguageEN   Language = "en"
	LanguageES   Language = "es"
)

func (l Language) Valid() bool {
	switch l {
	case LanguagePTBR, LanguageEN, LanguageES:
		return true
	}
	return false
}

func (l Language) Label() string {
	switch l {
	case LanguagePTBR:
		return "Português do Brasil"
	case LanguageEN:
		return "English"
	case LanguageES:
		return "Español"
	}
	return string(l)
}

// ClassLevel é legado — mantido só para compatibilidade de serialização antiga.
// O wizard atual não coleta mais este campo (FR-04).
type ClassLevel string

const (
	ClassLevelWellBelow ClassLevel = "muito_abaixo"
	ClassLevelBelow     ClassLevel = "abaixo"
	ClassLevelAdequate  ClassLevel = "adequado"
	ClassLevelAbove     ClassLevel = "acima"
)

func (l ClassLevel) Valid() bool {
	switch l {
	case ClassLevelWellBelow, ClassLevelBelow, ClassLevelAdequate, ClassLevelAbove:
		return true
	}
	return false
}

func (l ClassLevel) Label() string {
	switch l {
	case ClassLevelWellBelow:
		return "muito abaixo do esperado"
	case ClassLevelBelow:
		return "abaixo do esperado"
	case ClassLevelAdequate:
		return "adequado ao esperado"
	case ClassLevelAbove:
		return "acima do esperado"
	}
	return string(l)
}

// ClassResource é legado — o wizard atual não coleta mais recursos por checkbox.
type ClassResource string

const (
	ResourceProjector ClassResource = "projetor"
	ResourceComputer  ClassResource = "computador"
	ResourceTablets   ClassResource = "tablets"
	ResourceInternet  ClassResource = "internet"
	ResourceLab       ClassResource = "laboratorio"
	ResourcePrinted   ClassResource = "material_impresso"
)

func (r ClassResource) Valid() bool {
	switch r {
	case ResourceProjector, ResourceComputer, ResourceTablets,
		ResourceInternet, ResourceLab, ResourcePrinted:
		return true
	}
	return false
}

func (r ClassResource) Label() string {
	switch r {
	case ResourceProjector:
		return "projetor"
	case ResourceComputer:
		return "computador"
	case ResourceTablets:
		return "tablets"
	case ResourceInternet:
		return "internet"
	case ResourceLab:
		return "laboratório"
	case ResourcePrinted:
		return "material impresso"
	}
	return string(r)
}

// ExportFormat são os formatos de exportação suportados — FR-30.
//
// O PDF é gerado no servidor (pacote pdfdoc), para o professor baixar o
// arquivo direto. Word e Google Docs seguem fora de escopo (spec.md §9).
type ExportFormat string

const (
	ExportJSON     ExportFormat = "json"
	ExportMarkdown ExportFormat = "markdown"
	ExportHTML     ExportFormat = "html"
	ExportPDF      ExportFormat = "pdf"
)

func (f ExportFormat) Valid() bool {
	switch f {
	case ExportJSON, ExportMarkdown, ExportHTML, ExportPDF:
		return true
	}
	return false
}

// Section identifica a parte do plano sobre a qual uma ação de IA incide.
type Section string

const (
	SectionAll         Section = "all"
	SectionObjectives  Section = "objectives"
	SectionSyllabus    Section = "syllabus"
	SectionMethodology Section = "methodology"
	SectionStages      Section = "stages"
	SectionResources   Section = "resources"
	SectionAssessment  Section = "assessment"
	SectionActivities  Section = "activities"
	SectionHomework    Section = "homework"
	SectionNotes       Section = "notes"
)

func (s Section) Valid() bool {
	switch s {
	case SectionAll, SectionObjectives, SectionSyllabus, SectionMethodology,
		SectionStages, SectionResources, SectionAssessment, SectionActivities,
		SectionHomework, SectionNotes:
		return true
	}
	return false
}

func (s Section) Label() string {
	switch s {
	case SectionAll:
		return "o plano inteiro"
	case SectionObjectives:
		return "os objetivos de aprendizagem"
	case SectionSyllabus:
		return "o conteúdo programático"
	case SectionMethodology:
		return "a metodologia"
	case SectionStages:
		return "as etapas do desenvolvimento da aula"
	case SectionResources:
		return "a lista de recursos"
	case SectionAssessment:
		return "os critérios de avaliação"
	case SectionActivities:
		return "as atividades"
	case SectionHomework:
		return "a tarefa de casa"
	case SectionNotes:
		return "as observações"
	}
	return string(s)
}

// AIAction é uma das ações de IA do PRD §10.
type AIAction string

const (
	// Reescrevem conteúdo existente — FR-31.
	ActionRewrite          AIAction = "rewrite"
	ActionSimplify         AIAction = "simplify"
	ActionHarden           AIAction = "harden"
	ActionAdaptADHD        AIAction = "adapt_adhd"
	ActionAdaptASD         AIAction = "adapt_asd"
	ActionAdaptLowLiteracy AIAction = "adapt_low_literacy"
	ActionShorten          AIAction = "shorten"
	ActionLengthen         AIAction = "lengthen"

	// Inserem conteúdo novo — FR-32.
	ActionInsertDynamic           AIAction = "insert_dynamic"
	ActionInsertPracticalActivity AIAction = "insert_practical_activity"
	ActionInsertGroupActivity     AIAction = "insert_group_activity"
	ActionGenerateExercises       AIAction = "generate_exercises"
	ActionGenerateRubric          AIAction = "generate_rubric"
	ActionGenerateMaterialsList   AIAction = "generate_materials_list"
	ActionGenerateHomework        AIAction = "generate_homework"

	// Delegadas a outros módulos — FR-33.
	ActionGenerateSlides     AIAction = "generate_slides"
	ActionGenerateAssessment AIAction = "generate_assessment"
)

func (a AIAction) Valid() bool {
	switch a {
	case ActionRewrite, ActionSimplify, ActionHarden, ActionAdaptADHD,
		ActionAdaptASD, ActionAdaptLowLiteracy, ActionShorten, ActionLengthen,
		ActionInsertDynamic, ActionInsertPracticalActivity,
		ActionInsertGroupActivity, ActionGenerateExercises,
		ActionGenerateRubric, ActionGenerateMaterialsList,
		ActionGenerateHomework, ActionGenerateSlides, ActionGenerateAssessment:
		return true
	}
	return false
}

// IsHandoff informa se a ação produz artefato de outro módulo em vez de alterar
// o plano — FR-33.
func (a AIAction) IsHandoff() bool {
	return a == ActionGenerateSlides || a == ActionGenerateAssessment
}

// HandoffModule devolve o módulo de destino de uma ação delegada.
func (a AIAction) HandoffModule() string {
	switch a {
	case ActionGenerateSlides:
		return "slides"
	case ActionGenerateAssessment:
		return "avaliacoes"
	}
	return ""
}

// ValidHandoffModule informa se o módulo é um destino de semente persistida.
func ValidHandoffModule(module string) bool {
	return module == "avaliacoes" || module == "slides"
}

// Instruction descreve a ação em português, para o prompt da IA.
func (a AIAction) Instruction() string {
	switch a {
	case ActionRewrite:
		return "Reescreva com nova redação todos os textos do plano: objetivos, conteúdo, metodologia, a descrição, a fala do professor e a ação dos alunos de cada etapa, as atividades, a avaliação, a tarefa e as observações. Não copie frases da versão atual. Mantenha o mesmo conteúdo, as mesmas habilidades, o mesmo nível de exigência e a mesma duração total."
	case ActionSimplify:
		return "Simplifique a linguagem e reduza a carga cognitiva, sem remover conteúdo essencial."
	case ActionHarden:
		return "Aumente o nível de exigência: aprofunde conceitos e exija mais autonomia dos alunos."
	case ActionAdaptADHD:
		return "Adapte para alunos com TDAH: blocos curtos, instruções em passos, pontos de movimentação e checagens frequentes de atenção."
	case ActionAdaptASD:
		return "Adapte para alunos com TEA: rotina previsível e explicitada, linguagem literal sem metáforas, apoio visual e antecipação de transições."
	case ActionAdaptLowLiteracy:
		return "Adapte para alunos com baixa alfabetização: frases curtas, vocabulário concreto, apoio em imagens e oralidade, e leitura compartilhada."
	case ActionShorten:
		return "Reduza a duração total do plano, preservando os objetivos de aprendizagem e ajustando as durações das etapas."
	case ActionLengthen:
		return "Amplie a duração total do plano, aprofundando as etapas e ajustando as durações."
	case ActionInsertDynamic:
		return "Insira uma dinâmica de grupo curta em ponto adequado do desenvolvimento da aula."
	case ActionInsertPracticalActivity:
		return "Insira uma atividade prática de aplicação do conteúdo."
	case ActionInsertGroupActivity:
		return "Insira uma atividade colaborativa em grupo, com divisão de papéis explícita."
	case ActionGenerateExercises:
		return "Gere exercícios sobre o conteúdo e acrescente-os às atividades, em ordem crescente de dificuldade."
	case ActionGenerateRubric:
		return "Gere uma rubrica de avaliação com critérios observáveis e níveis de desempenho, substituindo os critérios atuais. Escreva-a em `assessment`, um item por critério (de 3 a 5 critérios), no formato \"Critério: Insuficiente — …; Básico — …; Adequado — …; Avançado — …\", cada item com no máximo 600 caracteres."
	case ActionGenerateMaterialsList:
		return "Gere a lista completa de materiais necessários para executar o plano, substituindo a lista de recursos."
	case ActionGenerateHomework:
		return "Gere uma tarefa de casa coerente com o conteúdo e com a duração adequada à série."
	}
	return ""
}
