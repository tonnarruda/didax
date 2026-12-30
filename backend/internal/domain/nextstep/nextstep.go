// Package nextstep escolhe o próximo passo de uma turma e disciplina no ciclo
// avaliação → diagnóstico → intervenção (F-03 do PRD de acessos). A escolha
// segue a ordem da tabela do PRD, sem IA: vale a primeira situação verdadeira.
package nextstep

import (
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Kind é a situação da turma, que decide a ação recomendada.
type Kind string

const (
	// Correct: há entregas sem correção.
	Correct Kind = "correct"
	// Intervene: há alunos com dificuldade sem intervenção (F-02).
	Intervene Kind = "intervene"
	// CheckResult: há intervenção em andamento com atividade já corrigida.
	CheckResult Kind = "check_result"
	// CreateActivity: há intervenção em andamento que nenhum aluno recebeu.
	CreateActivity Kind = "create_activity"
	// Assess: nenhuma avaliação corrigida no período.
	Assess Kind = "assess"
	// Clear: nada pendente.
	Clear Kind = "clear"
	// Snoozed: o que há de pendente foi adiado pelo professor. Não é "em dia".
	Snoozed Kind = "snoozed"
)

// table é a ordem da tabela do PRD.
var table = []Kind{Correct, Intervene, CheckResult, CreateActivity, Assess}

// Rank é a posição na lista de turmas (F03-3): pendências pela ordem da
// tabela, depois as adiadas e, no fim, as turmas em dia.
func (k Kind) Rank() int {
	for i, x := range table {
		if x == k {
			return i
		}
	}
	if k == Snoozed {
		return len(table)
	}
	return len(table) + 1
}

// Situation são os números de uma turma e disciplina.
type Situation struct {
	// Students são os alunos matriculados hoje.
	Students int
	// Ungraded são as entregas sem correção; UngradedInPeriod, as do período atual.
	Ungraded         int
	UngradedInPeriod int
	// GradedInPeriod são as avaliações do período com alguma correção.
	GradedInPeriod int
	// WithoutIntervention são os alunos com dificuldade e sem intervenção.
	WithoutIntervention int
	// ResultsReady e WithoutActivity são intervenções em andamento.
	ResultsReady    int
	WithoutActivity int
}

// Resources são os recursos contratados que alguma situação usa.
type Resources struct {
	Assessments   bool
	Correction    bool
	Interventions bool
}

// applies diz se a situação é verdadeira. A de recurso não contratado é
// ignorada (F03-4).
func (s Situation) applies(k Kind, r Resources) bool {
	switch k {
	case Correct:
		return r.Correction && s.Ungraded > 0
	case Intervene:
		return r.Interventions && s.WithoutIntervention > 0
	case CheckResult:
		return r.Interventions && s.ResultsReady > 0
	case CreateActivity:
		return r.Interventions && s.WithoutActivity > 0
	case Assess:
		// Sem correção contratada, a situação nunca se resolveria. Com entrega
		// do período à espera, o que falta é corrigir, e não criar outra. Turma
		// sem aluno não tem quem avaliar.
		return r.Assessments && r.Correction && s.Students > 0 && s.GradedInPeriod == 0 && s.UngradedInPeriod == 0
	}
	return false
}

// Choice é o passo da turma e o que mais há de pendente.
type Choice struct {
	Step Kind
	// Others são as demais situações verdadeiras, na ordem da tabela.
	Others []Kind
	// Snoozed são as situações verdadeiras que o professor adiou.
	Snoozed []Snooze
}

// Choose escolhe o passo (F03-1, F03-2). snoozes são os adiamentos do
// professor nesta turma e disciplina; os vencidos não valem, e correção
// pendente nunca fica adiada (F03-5).
func Choose(s Situation, r Resources, snoozes []Snooze, now time.Time) Choice {
	until := map[Kind]Snooze{}
	for _, z := range snoozes {
		if z.Active(now) && z.Kind != Correct {
			until[z.Kind] = z
		}
	}
	c := Choice{}
	for _, k := range table {
		if !s.applies(k, r) {
			continue
		}
		if z, ok := until[k]; ok {
			c.Snoozed = append(c.Snoozed, z)
			continue
		}
		if c.Step == "" {
			c.Step = k
		} else {
			c.Others = append(c.Others, k)
		}
	}
	switch {
	case c.Step != "":
	case len(c.Snoozed) > 0:
		c.Step = Snoozed
	default:
		c.Step = Clear
	}
	return c
}

// SnoozeFor é por quanto tempo um passo fica adiado (F03-5).
const SnoozeFor = 7 * 24 * time.Hour

// Snooze é um passo adiado por um professor, numa turma e disciplina.
type Snooze struct {
	TenantID  string
	UserID    string
	ClassID   string
	Subject   string
	Kind      Kind
	Until     time.Time
	CreatedAt time.Time
}

// NewSnooze adia o passo por sete dias a partir de agora.
func NewSnooze(tenantID, userID, classID, subject string, k Kind, now time.Time) (Snooze, error) {
	switch k {
	case Correct:
		return Snooze{}, lessonplan.Invalid("correção pendente não pode ser adiada: há alunos esperando a nota",
			lessonplan.FieldError{Field: "step", Reason: "not_snoozable"})
	case Intervene, CheckResult, CreateActivity, Assess:
	default:
		return Snooze{}, lessonplan.Invalid("passo inválido", lessonplan.FieldError{Field: "step", Reason: "enum"})
	}
	return Snooze{TenantID: tenantID, UserID: userID, ClassID: classID, Subject: subject, Kind: k,
		Until: now.Add(SnoozeFor), CreatedAt: now}, nil
}

// Active diz se o adiamento ainda vale.
func (z Snooze) Active(now time.Time) bool { return z.Until.After(now) }
