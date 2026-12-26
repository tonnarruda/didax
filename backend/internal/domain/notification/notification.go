// Package notification é a notificação gravada (F4-01): um aviso para uma
// pessoa, com o motivo, a data e o caminho até o que motivou. A chave
// impede repetição: o mesmo aviso para a mesma pessoa é gravado uma vez.
package notification

import (
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// Kind é o tipo do aviso.
type Kind string

const (
	KindEvent              Kind = "event"
	KindPendingCorrections Kind = "pending_corrections"
	KindPlanReturned       Kind = "plan_returned"
	KindLiteracyPack       Kind = "literacy_pack"
	// Alertas novos da F4-01.
	KindClassBelow          Kind = "class_below"
	KindRecurrentDifficulty Kind = "recurrent_difficulty"
	KindInterventionDone    Kind = "intervention_done"
	// KindTeacherLimit: a escola chegou perto do limite de professores do
	// plano (SPEC-022 LP-03). É do núcleo.
	KindTeacherLimit Kind = "teacher_limit"
	// KindBillingOverdue: mensalidade do Didax em atraso há 5 dias ou mais,
	// para direção e administração (SPEC-026 AV). É do núcleo e não é
	// gravado: existe enquanto houver atraso.
	KindBillingOverdue Kind = "billing_overdue"
	// Letramento · Produção Textual (SPEC-023 AT-05, RV-08).
	KindLiteracyActivity Kind = "literacy_activity"
	KindLiteracyFeedback Kind = "literacy_feedback"
	KindLiteracyPending  Kind = "literacy_pending"
	// KindOpenGradeReady: a correção da turma em segundo plano terminou
	// (PRD correcao-discursiva-por-questao, RN-P3-29). É do núcleo.
	KindOpenGradeReady Kind = "open_grade_ready"
	// KindAIBudget: a franquia mensal de IA da escola passou de 80% ou acabou
	// (DIDAX-COM-003 §6), para a gestão. É do núcleo e não é gravado.
	KindAIBudget Kind = "ai_budget"
	// KindFluencyDeadLetter: a análise da Fluência Leitora esgotou as tentativas.
	KindFluencyDeadLetter Kind = "fluency_dead_letter"
)

// kindModules liga o tipo de aviso aos recursos que o produzem (SPEC-022
// MD-25, DIDAX-COM-004): o aviso aparece se a escola tiver qualquer um. Tipo
// fora do mapa é do núcleo; um aviso de recurso some sozinho do sino da
// escola sem o recurso.
var kindModules = map[Kind][]school.Module{
	KindLiteracyPack: {school.ModuleProducaoTextual, school.ModuleRedacaoEnem},
	// Levam ao diagnóstico e às intervenções.
	KindRecurrentDifficulty: {school.ModuleDiagnostico},
	KindInterventionDone:    {school.ModuleIntervencoes},
	// Redação (produção textual ou ENEM) do Letramento.
	KindLiteracyActivity:  {school.ModuleProducaoTextual, school.ModuleRedacaoEnem},
	KindLiteracyFeedback:  {school.ModuleProducaoTextual, school.ModuleRedacaoEnem},
	KindLiteracyPending:   {school.ModuleProducaoTextual, school.ModuleRedacaoEnem},
	KindFluencyDeadLetter: {school.ModuleFluenciaLeitora},
}

// Modules devolve os recursos do tipo de aviso; vazio para o núcleo.
func (k Kind) Modules() []school.Module { return append([]school.Module(nil), kindModules[k]...) }

// Notification é um aviso gravado para uma pessoa.
type Notification struct {
	TenantID string
	UserID   string
	// Key identifica o aviso para a pessoa: o mesmo Key não se repete.
	Key   string
	Kind  Kind
	Title string
	Body  string
	// Reason diz por que a pessoa recebeu o aviso.
	Reason string
	// Link é o caminho da tela, sem o prefixo do papel (a tela aplica).
	Link string
	// Count é o número que pode crescer (alunos com dificuldade
	// recorrente): crescer atualiza o aviso e o devolve como não lido.
	Count     int
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Valid confere o mínimo para gravar.
func (n *Notification) Valid() bool {
	return strings.TrimSpace(n.TenantID) != "" && strings.TrimSpace(n.UserID) != "" &&
		strings.TrimSpace(n.Key) != "" && strings.TrimSpace(n.Title) != ""
}
