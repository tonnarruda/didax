// Package access é a matriz única de permissões (F0-05): papel × recurso ×
// ação → alcance. Antes, cada serviço combinava CanCreate, CanViewTenant e
// ReadOwnerFilter do seu jeito e as regras divergiam (o banco de questões
// ficava fora do alcance da coordenação, por exemplo). Um papel novo, como o
// diretor (F1-01), é uma coluna a mais aqui.
//
// O aluno não está na matriz: o que ele vê (conteúdo publicado nas turmas em
// que está matriculado, as próprias entregas) depende de turma e de status, e
// cada serviço trata isso no seu caminho de aluno.
package access

import "github.com/tonnarruda/didax/backend/internal/domain/lessonplan"

// Resource é um tipo de recurso sujeito a permissão.
type Resource string

const (
	Assessment Resource = "assessment"
	Material   Resource = "material"
	Question   Resource = "question"
	Correction Resource = "correction"
	// Literacy é o conteúdo do módulo Letramento (SPEC-023 LF-03): propostas,
	// rubricas e atividades de produção textual. Mesma regra dos conteúdos.
	Literacy Resource = "literacy"
	// ReadingSample é a conferência por amostragem das leituras aprovadas
	// (PRD FL-001 §6.1): a coordenação sorteia e confere o que o professor
	// aprovou, sem mudar a medida. Direção e administração acompanham.
	ReadingSample Resource = "reading_sample"
	// Quiz é o quiz ao vivo (SPEC-020): conteúdo do professor como os outros.
	Quiz Resource = "quiz"
	// Plan é o plano de aula. Aqui fica quem cria; o que cada um faz com um
	// plano específico (compartilhamento, aprovação da coordenação) continua
	// em lessonplan.Plan.Can, que depende do próprio plano.
	Plan Resource = "plan"
	// Class é a turma, que é da escola (SPEC-025). Own aqui é "dá aula na
	// turma": o professor opera a turma (chamada, aulas, quiz), mas não a
	// monta. Montar (Organize), matricular (Enroll) e arquivar (Archive) são
	// da gestão.
	Class Resource = "class"
	// Student é o cadastro único do aluno na escola (SPEC-025 AL): administração,
	// direção e coordenação cadastram e alteram; a coordenação só altera aluno
	// do recorte dela ou sem turma (o serviço confere).
	Student Resource = "student"
	// Calendar é a agenda pessoal: cada um vê e mexe só nos próprios eventos.
	Calendar Resource = "calendar"
	// Gradebook é o boletim da turma; o dono é o professor da turma.
	Gradebook Resource = "gradebook"
	// Term é o ano letivo da escola (períodos, média e frequência mínimas).
	Term Resource = "term"
	// SchoolOverview é a visão consolidada da escola (home da coordenação).
	SchoolOverview Resource = "school_overview"
	// LiteracyPacks é o saldo do pacote de correções do Letramento: a gestão
	// vê; o professor nunca (DIDAX-COM-002).
	LiteracyPacks Resource = "literacy_packs"
	// AIBudget é a franquia mensal de IA da escola (DIDAX-COM-003 §6): a gestão
	// vê o percentual usado; o professor só sabe quando acaba.
	AIBudget Resource = "ai_budget"
	// SchoolBilling é a situação das mensalidades da escola com o Didax: só
	// direção e administração veem o aviso de atraso (SPEC-026 AV-02).
	SchoolBilling Resource = "school_billing"
	// AIGeneration é gerar conteúdo com IA.
	AIGeneration Resource = "ai_generation"
	// SchoolHistory é o histórico de alterações da escola (F0-06).
	SchoolHistory Resource = "school_history"
	// Analytics são os indicadores de dashboards e relatórios (F1-08): o
	// professor vê as turmas e disciplinas dele; os outros, a escola (com o
	// recorte da coordenação).
	Analytics Resource = "analytics"
	// Privacy são os direitos do titular sobre os dados de um aluno (F4-03):
	// exportar, anonimizar e excluir. Só a administração da escola, que
	// responde pela escola como controladora.
	Privacy Resource = "privacy"
	// Observation é a observação pedagógica sobre um aluno (F2-05): só os
	// professores da turma (Own: o serviço confere o vínculo) e a coordenação
	// (com o recorte das turmas atribuídas). Direção e administração, não.
	Observation Resource = "observation"
	// Intervention é a intervenção pedagógica (F2-08): o professor registra
	// nas turmas dele (Own: o serviço confere o vínculo) e conduz as que são
	// dele; a coordenação acompanha e conduz no recorte; a direção acompanha.
	Intervention Resource = "intervention"
	// Management é a inteligência de gestão (F4-05): tendências, habilidades
	// críticas, alertas de risco e relatório executivo. É da gestão:
	// coordenação (no recorte), direção e administração. O professor tem os
	// indicadores das turmas dele, não a visão da escola.
	Management Resource = "management"
	// Guardians são os vínculos do portal dos responsáveis (F4-02): liberar
	// pai, mãe ou responsável para um aluno, revogar e reenviar o convite.
	// Administração e direção, na escola; coordenação, só nas turmas
	// atribuídas a ela (o serviço confere o recorte em cada vínculo).
	Guardians Resource = "guardians"
)

// Action é o que se faz com o recurso. Manage cobre criar, editar, apagar,
// publicar, gerar com IA e, na correção, corrigir.
type Action string

const (
	View   Action = "view"
	Manage Action = "manage"
	// Enroll é matricular alunos na turma (a coordenação matricula, mas não
	// edita a turma).
	Enroll Action = "enroll"
	// Close e Reopen são fechar e reabrir um período do boletim.
	Close  Action = "close"
	Reopen Action = "reopen"
	// Organize é montar a turma (SPEC-025 TU): criar, renomear, horário,
	// disciplinas e professores, encerrar e reabrir. É da gestão; o
	// professor opera a turma (Manage), não a monta.
	Organize Action = "organize"
	// Archive é arquivar, desarquivar e excluir a turma: só a administração.
	Archive Action = "archive"
)

// Scope é até onde a permissão alcança dentro da escola. A escola em si
// (tenant) é sempre filtrada antes, no repositório.
type Scope int

const (
	// None: o papel não faz a ação.
	None Scope = iota
	// Own: só nos recursos de que o ator é dono.
	Own
	// Tenant: em qualquer recurso da escola.
	Tenant
)

// contentRules é a regra comum dos conteúdos do professor.
var contentRules = map[lessonplan.Role]map[Action]Scope{
	lessonplan.RoleProfessor:   {View: Own, Manage: Own},
	lessonplan.RoleCoordinator: {View: Tenant, Manage: None},
	lessonplan.RoleAdmin:       {View: Tenant, Manage: Tenant},
	// Direção (F1-01): lê a escola inteira (D3), não escreve nada.
	lessonplan.RoleDirector: {View: Tenant, Manage: None},
}

// matrix é a fonte única das regras. Questão segue a mesma regra dos outros
// conteúdos desde F0-05 (antes, nem coordenação nem administração viam o
// banco de questões dos professores).
var matrix = map[Resource]map[lessonplan.Role]map[Action]Scope{
	Assessment: contentRules,
	Material:   contentRules,
	Question:   contentRules,
	Correction: contentRules,
	Literacy:   contentRules,
	Quiz:       contentRules,
	Plan:       contentRules,
	// Turma da escola (SPEC-025): a gestão monta e matricula; o professor
	// opera as turmas em que dá aula (chamada, aulas, quiz). Coordenação
	// monta e matricula no recorte dela (D3, conferido por Actor.SeesClass);
	// direção matricula mas não monta; só a administração arquiva e exclui.
	Class: {
		lessonplan.RoleProfessor:   {View: Own, Manage: Own},
		lessonplan.RoleCoordinator: {View: Tenant, Manage: None, Enroll: Tenant, Organize: Tenant},
		lessonplan.RoleAdmin:       {View: Tenant, Manage: Tenant, Enroll: Tenant, Organize: Tenant, Archive: Tenant},
		lessonplan.RoleDirector:    {View: Tenant, Manage: None, Enroll: Tenant},
	},
	Student: {
		lessonplan.RoleCoordinator: {View: Tenant, Manage: Tenant},
		lessonplan.RoleAdmin:       {View: Tenant, Manage: Tenant},
		lessonplan.RoleDirector:    {View: Tenant, Manage: Tenant},
	},
	Calendar: {
		lessonplan.RoleProfessor:   {View: Own, Manage: Own},
		lessonplan.RoleCoordinator: {View: Own, Manage: None},
		lessonplan.RoleAdmin:       {View: Own, Manage: Own},
		lessonplan.RoleDirector:    {View: Own, Manage: Own},
	},
	// Boletim: o professor da turma fecha o período; só coordenação e
	// administração reabrem. Administração também fecha qualquer turma.
	Gradebook: {
		lessonplan.RoleProfessor:   {Close: Own},
		lessonplan.RoleCoordinator: {Reopen: Tenant},
		lessonplan.RoleAdmin:       {Close: Tenant, Reopen: Tenant},
	},
	Term: {
		lessonplan.RoleCoordinator: {Manage: Tenant},
		lessonplan.RoleAdmin:       {Manage: Tenant},
	},
	SchoolOverview: {
		lessonplan.RoleCoordinator: {View: Tenant},
		lessonplan.RoleAdmin:       {View: Tenant},
		lessonplan.RoleDirector:    {View: Tenant},
	},
	ReadingSample: {
		lessonplan.RoleCoordinator: {View: Tenant, Manage: Tenant},
		lessonplan.RoleAdmin:       {View: Tenant},
		lessonplan.RoleDirector:    {View: Tenant},
	},
	AIBudget: {
		lessonplan.RoleCoordinator: {View: Tenant},
		lessonplan.RoleAdmin:       {View: Tenant},
		lessonplan.RoleDirector:    {View: Tenant},
	},
	LiteracyPacks: {
		lessonplan.RoleCoordinator: {View: Tenant},
		lessonplan.RoleAdmin:       {View: Tenant},
		lessonplan.RoleDirector:    {View: Tenant},
	},
	SchoolBilling: {
		lessonplan.RoleAdmin:    {View: Tenant},
		lessonplan.RoleDirector: {View: Tenant},
	},
	// Histórico de alterações (F0-06): direção vê a escola; coordenação, as
	// suas turmas (D3). Own aqui é "turmas sob responsabilidade", não dono.
	SchoolHistory: {
		lessonplan.RoleCoordinator: {View: Own},
		lessonplan.RoleAdmin:       {View: Tenant},
		lessonplan.RoleDirector:    {View: Tenant},
	},
	Analytics: {
		lessonplan.RoleProfessor:   {View: Own},
		lessonplan.RoleCoordinator: {View: Tenant},
		lessonplan.RoleAdmin:       {View: Tenant},
		lessonplan.RoleDirector:    {View: Tenant},
	},
	Privacy: {
		lessonplan.RoleAdmin: {Manage: Tenant},
	},
	Observation: {
		lessonplan.RoleProfessor:   {View: Own, Manage: Own},
		lessonplan.RoleCoordinator: {View: Tenant, Manage: Tenant},
	},
	Intervention: {
		lessonplan.RoleProfessor:   {View: Own, Manage: Own},
		lessonplan.RoleCoordinator: {View: Tenant, Manage: Tenant},
		lessonplan.RoleDirector:    {View: Tenant},
	},
	Guardians: {
		lessonplan.RoleAdmin:       {Manage: Tenant},
		lessonplan.RoleDirector:    {Manage: Tenant},
		lessonplan.RoleCoordinator: {Manage: Tenant},
	},
	Management: {
		lessonplan.RoleCoordinator: {View: Tenant},
		lessonplan.RoleAdmin:       {View: Tenant},
		lessonplan.RoleDirector:    {View: Tenant},
	},
	// Gerar com IA é de quem cria conteúdo: a tentativa negada não pode
	// consumir a cota da escola (A5).
	AIGeneration: {
		lessonplan.RoleProfessor: {Manage: Own},
		lessonplan.RoleAdmin:     {Manage: Tenant},
	},
}

// ScopeOf devolve o alcance do papel na ação sobre o recurso. Combinação que
// não está na matriz é None (fail-closed).
func ScopeOf(role lessonplan.Role, r Resource, a Action) Scope {
	return matrix[r][role][a]
}

// ScopeFor é ScopeOf para um ator: o papel de professor visto pela equipe Didax
// (Actor.RoleView) alcança na escola o que cada professor alcança no que é
// dele. A agenda continua pessoal.
func ScopeFor(actor lessonplan.Actor, r Resource, a Action) Scope {
	s := ScopeOf(actor.Role, r, a)
	if s == Own && r != Calendar && actor.Role == lessonplan.RoleProfessor && actor.RoleView() {
		return Tenant
	}
	return s
}

// Allows diz se o ator faz a ação em pelo menos algum recurso desse tipo (ex.:
// pode criar avaliações).
func Allows(actor lessonplan.Actor, r Resource, a Action) bool {
	return ScopeOf(actor.Role, r, a) != None
}

// AllowsOn diz se o ator faz a ação sobre um recurso específico, dado o dono.
// Ver com alcance da escola respeita o recorte da coordenação (F1-01b): só o
// conteúdo dos professores das turmas atribuídas a ela.
func AllowsOn(actor lessonplan.Actor, r Resource, a Action, ownerID string) bool {
	if a == View && ScopeFor(actor, r, a) == Tenant && !actor.SeesOwner(ownerID) {
		return false
	}
	return AllowsFor(actor, r, a, ownerID != "" && ownerID == actor.UserID)
}

// AllowsFor é AllowsOn quando "ser dono" não é um campo só: a turma tem
// vários professores (F1-02), e own diz se o ator é um deles.
func AllowsFor(actor lessonplan.Actor, r Resource, a Action, own bool) bool {
	switch ScopeFor(actor, r, a) {
	case Tenant:
		return true
	case Own:
		return own
	}
	return false
}

// ListOwner devolve o filtro de dono para listar o recurso: "" lista a escola
// toda; senão, só os do ator. Sem permissão de ver, filtra pelo próprio ator
// (lista vazia na prática), nunca pela escola toda.
func ListOwner(actor lessonplan.Actor, r Resource) string {
	if ScopeFor(actor, r, View) == Tenant {
		return ""
	}
	return actor.UserID
}

// InScope filtra uma lista pelo recorte da coordenação (F1-01b): fica o que
// key diz que o ator vê (dono, para conteúdo; turma, para correção). Sem
// recorte, a lista volta inteira.
func InScope[T any](actor lessonplan.Actor, items []T, sees func(lessonplan.Actor, T) bool) []T {
	if actor.Scope == nil {
		return items
	}
	out := items[:0:0]
	for _, it := range items {
		if sees(actor, it) {
			out = append(out, it)
		}
	}
	return out
}
