// Package school descreve a escola (tenant) cadastrada pelo operador Didax (SPEC-015 §4.1).
package school

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Status é o estado da escola.
type Status string

const (
	// StatusActive permite login dos usuários da escola.
	StatusActive Status = "active"
	// StatusSuspended bloqueia login e refresh (SC-03).
	StatusSuspended Status = "suspended"
)

// Valid indica se o status é conhecido.
func (s Status) Valid() bool {
	return s == StatusActive || s == StatusSuspended
}

// CreditsMode diz se a cota de créditos de IA bloqueia (SPEC-018 CR-03).
type CreditsMode string

const (
	// CreditsShadow debita e registra, mas nunca bloqueia a IA.
	CreditsShadow CreditsMode = "sombra"
	// CreditsActive bloqueia a IA quando o saldo acaba.
	CreditsActive CreditsMode = "ativo"
)

// Valid indica se o modo é conhecido.
func (m CreditsMode) Valid() bool {
	return m == CreditsShadow || m == CreditsActive
}

// MaxCreditsMonthly é o teto da franquia mensal que o backoffice pode liberar.
// Escola nova nasce com franquia zero: nada aparece sem o backoffice informar.
const MaxCreditsMonthly = 1_000_000

const maxNameLen = 120

var idPattern = regexp.MustCompile(`^sch_[a-z0-9_-]{1,44}$`)

// School é uma escola do piloto.
type School struct {
	ID        string
	Name      string
	LegalName string
	CNPJ      string // só dígitos
	Address   Address
	Contact   Contact
	Status    Status
	// CreditsMonthly é a franquia mensal contratada pela escola e liberada
	// pelo backoffice; CreditsMode diz se ela bloqueia (SPEC-018 CR-03). A
	// coordenação reparte a franquia entre os professores pelos tetos (CR-18).
	CreditsMonthly int
	CreditsMode    CreditsMode
	// CreditsMonthlyNext e CreditsNextPeriod agendam uma redução da franquia
	// para o mês seguinte (SPEC-024 CP-02): a partir de CreditsNextPeriod
	// (AAAA-MM), vale CreditsMonthlyNext. Vazio = nada agendado. Use CreditsAt.
	CreditsMonthlyNext int
	CreditsNextPeriod  string
	// TeacherCredits é a liberação padrão de cada professor, vinda do
	// contrato (SPEC-024 CP-03): quem a coordenação ainda não liberou recebe
	// este valor. 0 = sem padrão (professor novo aguarda, como na CR-18).
	TeacherCredits int
	// Modules são os módulos pagos ligados (SPEC-022 MD-02). nil = escola
	// gravada antes da SPEC-022 = todos; vazio = só o Essencial. Use HasModule.
	Modules []Module
	// ModulesVersion sobe a cada troca de módulos pelo backoffice: duas abas
	// abertas não se sobrescrevem (MD-40).
	ModulesVersion int
	// TeacherLimit é o máximo de professores do plano; 0 = sem limite
	// (SPEC-022 LP-01).
	TeacherLimit int
	// FluencyLimit é quantos professores têm o Letramento; 0 = todos os
	// professores da escola (como antes do limite existir).
	FluencyLimit int
	// FluencyTeachers são os professores com Letramento, escolhidos pela
	// direção, pela coordenação ou pela equipe Didax. Só vale com limite.
	FluencyTeachers []string
	// LiteracyWriting é a feature flag da Produção Textual do Letramento
	// (SPEC-023 D-07): a equipe Didax liga escola por escola, e só com o
	// módulo contratado. Ver LiteracyWritingOn.
	LiteracyWriting bool
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// ValidID confere o formato do ID da escola (SC-01).
func ValidID(id string) bool {
	return idPattern.MatchString(id)
}

// New cria uma escola ativa (SC-01).
func New(id, name string, now time.Time) (*School, error) {
	s := &School{
		ID:          strings.TrimSpace(id),
		Name:        strings.TrimSpace(name),
		Status:      StatusActive,
		CreditsMode: CreditsShadow,
		Modules:     []Module{}, // MD-05: escola nova nasce no Essencial
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.Validate(); err != nil {
		return nil, err
	}
	return s, nil
}

// Validate verifica o registro.
func (s School) Validate() error {
	if !ValidID(s.ID) {
		return lessonplan.Invalid("ID da escola inválido: use sch_ seguido de letras minúsculas, números, _ ou -",
			lessonplan.FieldError{Field: "id", Reason: "invalid"})
	}
	if s.Name == "" {
		return lessonplan.Invalid("nome da escola é obrigatório",
			lessonplan.FieldError{Field: "name", Reason: "required"})
	}
	if utf8.RuneCountInString(s.Name) > maxNameLen {
		return lessonplan.Invalid("nome da escola muito longo",
			lessonplan.FieldError{Field: "name", Reason: "too_long"})
	}
	if !s.Status.Valid() {
		return lessonplan.Invalid("status da escola inválido",
			lessonplan.FieldError{Field: "status", Reason: "invalid"})
	}
	if s.CreditsMonthly < 0 || s.CreditsMonthly > MaxCreditsMonthly || s.CreditsMonthlyNext < 0 || s.CreditsMonthlyNext > MaxCreditsMonthly {
		return lessonplan.Invalid("a franquia mensal deve ficar entre 0 e 1.000.000 créditos",
			lessonplan.FieldError{Field: "credits_monthly", Reason: "out_of_range"})
	}
	if s.TeacherCredits < 0 || s.TeacherCredits > MaxCreditsMonthly {
		return lessonplan.Invalid("a liberação padrão por professor está fora do limite",
			lessonplan.FieldError{Field: "teacher_credits", Reason: "out_of_range"})
	}
	if !s.CreditsMode.Valid() {
		return lessonplan.Invalid("modo de créditos inválido",
			lessonplan.FieldError{Field: "credits_mode", Reason: "invalid"})
	}
	if s.TeacherLimit < 0 || s.TeacherLimit > MaxTeacherLimit {
		return lessonplan.Invalid("o limite de professores deve ficar entre 0 (sem limite) e 100.000",
			lessonplan.FieldError{Field: "teacher_limit", Reason: "out_of_range"})
	}
	for _, m := range s.Modules {
		if !m.Valid() {
			return lessonplan.Invalid("módulo desconhecido: "+string(m),
				lessonplan.FieldError{Field: "modules", Reason: "invalid"})
		}
	}
	return nil
}

// SetStatus muda o status (SC-02).
func (s *School) SetStatus(status Status, now time.Time) error {
	if !status.Valid() {
		return lessonplan.Invalid("status da escola inválido",
			lessonplan.FieldError{Field: "status", Reason: "invalid"})
	}
	s.Status = status
	s.UpdatedAt = now
	return nil
}

// Credits devolve a configuração de créditos de IA. Escola gravada antes da
// SPEC-018 (modo vazio) recebe os padrões: franquia zero, modo sombra.
func (s School) Credits() (monthly int, mode CreditsMode) {
	if !s.CreditsMode.Valid() {
		return 0, CreditsShadow
	}
	return s.CreditsMonthly, s.CreditsMode
}

// CreditsAt devolve a franquia e o modo que valem no período (AAAA-MM),
// já com a redução agendada (SPEC-024 CP-02).
func (s School) CreditsAt(period string) (monthly int, mode CreditsMode) {
	monthly, mode = s.Credits()
	if s.CreditsNextPeriod != "" && period >= s.CreditsNextPeriod {
		monthly = s.CreditsMonthlyNext
	}
	return monthly, mode
}

// ScheduleCredits muda a franquia pelo contrato (SPEC-024 CP-02): aumento
// (ou igual) vale já, em current; redução só a partir de next. Uma redução
// já agendada e já vencida é efetivada antes.
func (s *School) ScheduleCredits(monthly int, current, next string) {
	now, _ := s.CreditsAt(current)
	if s.CreditsNextPeriod != "" && current >= s.CreditsNextPeriod {
		s.CreditsMonthly = s.CreditsMonthlyNext
	}
	s.CreditsMonthlyNext, s.CreditsNextPeriod = 0, ""
	if monthly >= now {
		s.CreditsMonthly = monthly
		return
	}
	s.CreditsMonthly = now
	s.CreditsMonthlyNext, s.CreditsNextPeriod = monthly, next
}

// Active indica se a escola permite acesso.
func (s School) Active() bool {
	return s.Status == StatusActive
}
