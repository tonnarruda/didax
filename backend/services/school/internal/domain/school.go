// Package domain contém as regras do school-service (SPEC-003 §6): escola, ano
// letivo, turma, disciplinas da turma, visibilidade e permissões. Não conhece
// banco, HTTP nem os outros serviços.
package domain

import (
	"strings"
	"time"
	"unicode/utf8"

	billingapi "github.com/tonnarruda/didax/backend/services/billing/api"
	"github.com/tonnarruda/didax/backend/shared/errs"
)

// Limites da FR-35.
const (
	MinSchoolNameLength = 2
	MaxSchoolNameLength = 160
	MinYear             = 2000
	MaxYear             = 2100
	MaxPlanCodeLength   = 40
)

// SchoolStatus é o status da escola. Espelha a assinatura (FR-56, D-21).
type SchoolStatus string

// Status da escola. Sem TRIAL (D-18).
const (
	SchoolActive    SchoolStatus = "ACTIVE"
	SchoolSuspended SchoolStatus = "SUSPENDED"
)

// School é uma escola de sch_schools. O outbox fica no store: é detalhe de
// entrega, não regra da escola.
type School struct {
	ID        string
	Name      string
	Document  string // CNPJ só com dígitos; vazio quando não informado
	Status    SchoolStatus
	CreatedBy string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NormalizeSchoolName valida o nome (FR-35): sem espaços nas pontas, espaços
// internos reduzidos, de 2 a 160 caracteres.
func NormalizeSchoolName(raw string) (string, error) {
	var f errs.Fields
	n := checkSchoolName(&f, raw)
	return n, f.Err()
}

func checkSchoolName(f *errs.Fields, raw string) string {
	n := collapseSpaces(raw)
	switch count := utf8.RuneCountInString(n); {
	case count == 0:
		f.Add("name", errs.ReasonRequired)
	case count < MinSchoolNameLength:
		f.Add("name", "too_short")
	case count > MaxSchoolNameLength:
		f.Add("name", errs.ReasonTooLong)
	}
	return n
}

// NormalizeDocument valida o CNPJ (FR-35, regra da main): aceita com ou sem
// pontuação e guarda só os dígitos. Vazio é permitido (CNPJ opcional).
func NormalizeDocument(raw string) (string, error) {
	var f errs.Fields
	d := checkDocument(&f, raw)
	return d, f.Err()
}

func checkDocument(f *errs.Fields, raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	d := digitsOnly(raw)
	f.Check(ValidCNPJ(raw) && onlyCNPJChars(raw), "document", errs.ReasonInvalid)
	return d
}

// onlyCNPJChars recusa letras e outros símbolos: "11a222333000181" não vira um
// CNPJ válido só porque os dígitos batem.
func onlyCNPJChars(s string) bool {
	for _, r := range strings.TrimSpace(s) {
		if !(r >= '0' && r <= '9') && r != '.' && r != '/' && r != '-' && r != ' ' {
			return false
		}
	}
	return true
}

// CNPJCheckDigits calcula os dois dígitos verificadores de uma base de 12 dígitos.
func CNPJCheckDigits(base12 string) string {
	dv := func(digits string, weights []int) byte {
		sum := 0
		for i, w := range weights {
			sum += int(digits[i]-'0') * w
		}
		r := sum % 11
		if r < 2 {
			return '0'
		}
		return byte('0' + 11 - r)
	}
	d1 := dv(base12, []int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2})
	d2 := dv(base12+string(d1), []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2})
	return string([]byte{d1, d2})
}

// ValidCNPJ confere 14 dígitos, sem todos iguais, e os dígitos verificadores.
func ValidCNPJ(s string) bool {
	d := digitsOnly(s)
	if len(d) != 14 || strings.Count(d, d[:1]) == 14 {
		return false
	}
	return CNPJCheckDigits(d[:12]) == d[12:]
}

func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func collapseSpaces(s string) string { return strings.Join(strings.Fields(s), " ") }

// CreateSchoolInput é o cadastro da escola pelo backoffice (FR-34). Os convites
// de admin e coordenador são validados pelo identity.
type CreateSchoolInput struct {
	Name                string
	Document            string
	InitialAcademicYear int // 0 = ano corrente em America/Sao_Paulo
	TeacherSeats        int
	AIMonthlyCredits    int // cota mensal de IA negociada (SPEC-004 FR-62)
	PlanCode            string
}

// NormalizeCreateSchool valida o cadastro (FR-35) e preenche os padrões: ano
// corrente em America/Sao_Paulo e plano PADRAO. Devolve todos os erros juntos.
func NormalizeCreateSchool(in CreateSchoolInput, now time.Time) (CreateSchoolInput, error) {
	var f errs.Fields
	in.Name = checkSchoolName(&f, in.Name)
	in.Document = checkDocument(&f, in.Document)
	if in.InitialAcademicYear == 0 {
		in.InitialAcademicYear = CurrentYear(now)
	}
	f.Check(ValidYear(in.InitialAcademicYear), "initialAcademicYear", errs.ReasonOutOfRange)
	f.Check(in.TeacherSeats >= 0 && in.TeacherSeats <= billingapi.MaxTeacherSeats, "teacherSeats", errs.ReasonOutOfRange)
	f.Check(in.AIMonthlyCredits >= 0 && in.AIMonthlyCredits <= billingapi.MaxAIMonthlyCredits, "aiMonthlyCredits", errs.ReasonOutOfRange)
	in.PlanCode = strings.TrimSpace(in.PlanCode)
	if in.PlanCode == "" {
		in.PlanCode = billingapi.DefaultPlanCode
	}
	f.Check(len(in.PlanCode) <= MaxPlanCodeLength, "planCode", errs.ReasonTooLong)
	if !f.Empty() {
		return CreateSchoolInput{}, f.Err()
	}
	return in, nil
}

// SchoolChange é o PATCH da escola (FR-37). Campos nil não mudam; Document
// vazio apaga o CNPJ.
type SchoolChange struct {
	Name     *string
	Document *string
}

// Apply valida e aplica a alteração. Sem nenhum campo → Invalid.
func (s *School) Apply(ch SchoolChange, now time.Time) error {
	if ch.Name == nil && ch.Document == nil {
		return errs.NewInvalid("body", errs.ReasonRequired)
	}
	var f errs.Fields
	name, doc := s.Name, s.Document
	if ch.Name != nil {
		name = checkSchoolName(&f, *ch.Name)
	}
	if ch.Document != nil {
		doc = checkDocument(&f, *ch.Document)
	}
	if err := f.Err(); err != nil {
		return err
	}
	s.Name, s.Document, s.UpdatedAt = name, doc, now
	return nil
}

// StatusForSubscription espelha o status da assinatura na escola (FR-56):
// ACTIVE e PAST_DUE → ACTIVE; SUSPENDED e CANCELED → SUSPENDED. ok é false para
// status desconhecido, que não deve mexer na escola.
func StatusForSubscription(subscriptionStatus string) (status SchoolStatus, ok bool) {
	switch subscriptionStatus {
	case billingapi.StatusActive, billingapi.StatusPastDue:
		return SchoolActive, true
	case billingapi.StatusSuspended, billingapi.StatusCanceled:
		return SchoolSuspended, true
	}
	return "", false
}

// saoPaulo cai para UTC-3 fixo quando a base de fusos não está disponível: o
// Brasil não tem horário de verão desde 2019, e aqui só importa o ano.
var saoPaulo = func() *time.Location {
	if loc, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return loc
	}
	return time.FixedZone("-03", -3*60*60)
}()

// CurrentYear é o ano de now em America/Sao_Paulo (FR-35): 31/12 às 22h em
// Brasília ainda é o ano velho, mesmo já sendo 1º/1 em UTC.
func CurrentYear(now time.Time) int { return now.In(saoPaulo).Year() }

// ValidYear diz se o ano está entre 2000 e 2100 (FR-35).
func ValidYear(y int) bool { return y >= MinYear && y <= MaxYear }
