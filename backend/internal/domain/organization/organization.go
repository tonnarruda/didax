// Package organization descreve o cliente institucional do Didax
// (DIDAX-BACKOFFICE2.0 RF-002). Vive só no backoffice: agrupa escolas para
// gestão comercial; o app da escola não a conhece (DIDAX-BACKOFFICE-003 T-2).
package organization

import (
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// Status do relacionamento com a organização (RF-002).
type Status string

const (
	StatusProspect   Status = "prospect"
	StatusOnboarding Status = "onboarding"
	StatusActive     Status = "active"
	StatusSuspended  Status = "suspended"
	StatusCanceled   Status = "canceled"
)

// Statuses lista os status na ordem de exibição.
var Statuses = []Status{StatusProspect, StatusOnboarding, StatusActive, StatusSuspended, StatusCanceled}

// Valid indica se o status existe.
func (s Status) Valid() bool {
	for _, x := range Statuses {
		if x == s {
			return true
		}
	}
	return false
}

// transitions: de → para permitidos. Cancelada só volta para implantação
// (nova venda); nada volta para prospect depois de implantar.
var transitions = map[Status][]Status{
	StatusProspect:   {StatusOnboarding, StatusActive, StatusCanceled},
	StatusOnboarding: {StatusActive, StatusSuspended, StatusCanceled},
	StatusActive:     {StatusSuspended, StatusCanceled},
	StatusSuspended:  {StatusActive, StatusCanceled},
	StatusCanceled:   {StatusOnboarding},
}

// CanMove indica se a troca de status é permitida.
func CanMove(from, to Status) bool {
	for _, s := range transitions[from] {
		if s == to {
			return true
		}
	}
	return false
}

// Limites dos campos.
const (
	MaxName  = 160
	MaxNotes = 4_000
)

// Contact é um responsável (comercial ou administrativo).
type Contact struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

// Profile são os dados cadastrais editáveis.
type Profile struct {
	Name              string         `json:"name"`
	LegalName         string         `json:"legal_name"`
	CNPJ              string         `json:"cnpj"`
	Email             string         `json:"email"`
	Phone             string         `json:"phone"`
	Address           school.Address `json:"address"`
	CommercialContact Contact        `json:"commercial_contact"`
	AdminContact      Contact        `json:"admin_contact"`
	Notes             string         `json:"notes"`
}

// Organization é o cliente institucional.
type Organization struct {
	ID string `json:"id"`
	Profile
	Status    Status    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	// SuspendedSchools são as escolas que a suspensão da organização
	// suspendeu; só elas voltam na reativação (D-09).
	SuspendedSchools []string `json:"suspended_schools,omitempty"`
	// Backfilled marca a organização criada na subida para uma escola que não
	// tinha organização (D-07).
	Backfilled bool `json:"backfilled,omitempty"`
}

// Normalize limpa espaços e formatos.
func (p Profile) Normalize() Profile {
	p.Name = strings.TrimSpace(p.Name)
	p.LegalName = strings.TrimSpace(p.LegalName)
	p.CNPJ = school.NormalizeCNPJ(p.CNPJ)
	p.Email = strings.ToLower(strings.TrimSpace(p.Email))
	p.Phone = digits(p.Phone)
	p.Address.CEP = school.NormalizeCEP(p.Address.CEP)
	p.Address.UF = strings.ToUpper(strings.TrimSpace(p.Address.UF))
	for _, c := range []*Contact{&p.CommercialContact, &p.AdminContact} {
		c.Name = strings.TrimSpace(c.Name)
		c.Email = strings.ToLower(strings.TrimSpace(c.Email))
		c.Phone = digits(c.Phone)
	}
	p.Notes = strings.TrimSpace(p.Notes)
	return p
}

func digits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func validEmail(e string) bool {
	if e == "" {
		return true
	}
	a, err := mail.ParseAddress(e)
	return err == nil && a.Address == e
}

// Validate confere o cadastro. Só o nome é obrigatório: prospect nasce com
// pouco dado; CNPJ, quando aplicável, precisa ser válido.
func (p Profile) Validate() error {
	var fe []lessonplan.FieldError
	add := func(f, r string) { fe = append(fe, lessonplan.FieldError{Field: f, Reason: r}) }
	if p.Name == "" {
		add("name", "required")
	} else if utf8.RuneCountInString(p.Name) > MaxName {
		add("name", "too_long")
	}
	if utf8.RuneCountInString(p.LegalName) > MaxName {
		add("legal_name", "too_long")
	}
	if p.CNPJ != "" && !school.ValidCNPJ(p.CNPJ) {
		add("cnpj", "invalid")
	}
	if !validEmail(p.Email) {
		add("email", "invalid")
	}
	if !validEmail(p.CommercialContact.Email) {
		add("commercial_contact.email", "invalid")
	}
	if !validEmail(p.AdminContact.Email) {
		add("admin_contact.email", "invalid")
	}
	if p.Address.UF != "" && !school.ValidUF(p.Address.UF) {
		add("address.uf", "invalid")
	}
	if p.Address.CEP != "" && len(p.Address.CEP) != 8 {
		add("address.cep", "invalid")
	}
	if utf8.RuneCountInString(p.Notes) > MaxNotes {
		add("notes", "too_long")
	}
	if len(fe) > 0 {
		return lessonplan.Invalid("confira os campos da organização", fe...)
	}
	return nil
}

// Diff descreve o que mudou, campo a campo, com antes → depois (RF-011).
// Observações internas e contatos aparecem só pelo nome do campo.
func Diff(a, b Profile) string {
	var out []string
	add := func(label, x, y string) {
		if x != y {
			out = append(out, fmt.Sprintf("%s: %q → %q", label, x, y))
		}
	}
	add("nome", a.Name, b.Name)
	add("razão social", a.LegalName, b.LegalName)
	add("CNPJ", a.CNPJ, b.CNPJ)
	add("e-mail", a.Email, b.Email)
	add("telefone", a.Phone, b.Phone)
	if a.Address != b.Address {
		out = append(out, "endereço")
	}
	if a.CommercialContact != b.CommercialContact {
		out = append(out, "responsável comercial")
	}
	if a.AdminContact != b.AdminContact {
		out = append(out, "responsável administrativo")
	}
	if a.Notes != b.Notes {
		out = append(out, "observações internas")
	}
	if len(out) == 0 {
		return "sem alterações"
	}
	return strings.Join(out, "; ")
}

// Link é o vínculo de uma escola com uma organização. Só um vigente por
// escola (EndedAt nil); transferir encerra o vigente e abre outro (D-08).
type Link struct {
	ID             string     `json:"id"`
	SchoolID       string     `json:"school_id"`
	OrganizationID string     `json:"organization_id"`
	StartedAt      time.Time  `json:"started_at"`
	EndedAt        *time.Time `json:"ended_at,omitempty"`
	By             string     `json:"by"`
	Reason         string     `json:"reason,omitempty"`
}

// Current indica se o vínculo está vigente.
func (l Link) Current() bool { return l.EndedAt == nil }
