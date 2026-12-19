package school

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Address é o endereço da escola (SPEC-016 BO-11).
type Address struct {
	CEP        string
	Street     string
	Number     string
	Complement string
	District   string
	City       string
	UF         string
}

// Contact é o responsável pela escola no piloto (BO-11).
type Contact struct {
	Name  string
	Email string
	Phone string // só dígitos: DDD + número
}

// Profile são os dados cadastrais editáveis da escola. O ID não muda.
type Profile struct {
	Name      string
	LegalName string
	CNPJ      string
	Address   Address
	Contact   Contact
}

var ufs = map[string]bool{
	"AC": true, "AL": true, "AP": true, "AM": true, "BA": true, "CE": true, "DF": true,
	"ES": true, "GO": true, "MA": true, "MT": true, "MS": true, "MG": true, "PA": true,
	"PB": true, "PR": true, "PE": true, "PI": true, "RJ": true, "RN": true, "RS": true,
	"RO": true, "RR": true, "SC": true, "SP": true, "SE": true, "TO": true,
}

// ValidUF indica se é uma sigla de UF brasileira.
func ValidUF(uf string) bool { return ufs[uf] }

func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// NormalizeCNPJ deixa só os 14 dígitos.
func NormalizeCNPJ(s string) string { return digitsOnly(s) }

// NormalizeCEP deixa só os 8 dígitos.
func NormalizeCEP(s string) string { return digitsOnly(s) }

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
	d := NormalizeCNPJ(s)
	if len(d) != 14 || strings.Count(d, d[:1]) == 14 {
		return false
	}
	return CNPJCheckDigits(d[:12]) == d[12:]
}

// FormatCNPJ devolve 00.000.000/0000-00 (ou o valor como veio, se não tiver 14 dígitos).
func FormatCNPJ(s string) string {
	d := NormalizeCNPJ(s)
	if len(d) != 14 {
		return s
	}
	return d[:2] + "." + d[2:5] + "." + d[5:8] + "/" + d[8:12] + "-" + d[12:]
}

// Normalize limpa espaços e formatação.
func (p Profile) Normalize() Profile {
	t := strings.TrimSpace
	return Profile{
		Name:      t(p.Name),
		LegalName: t(p.LegalName),
		CNPJ:      NormalizeCNPJ(p.CNPJ),
		Address: Address{
			CEP:        NormalizeCEP(p.Address.CEP),
			Street:     t(p.Address.Street),
			Number:     t(p.Address.Number),
			Complement: t(p.Address.Complement),
			District:   t(p.Address.District),
			City:       t(p.Address.City),
			UF:         strings.ToUpper(t(p.Address.UF)),
		},
		Contact: Contact{
			Name:  t(p.Contact.Name),
			Email: strings.ToLower(t(p.Contact.Email)),
			Phone: digitsOnly(p.Contact.Phone),
		},
	}
}

// FormatPhone devolve (00) 00000-0000 ou (00) 0000-0000.
func FormatPhone(s string) string {
	d := digitsOnly(s)
	switch len(d) {
	case 11:
		return "(" + d[:2] + ") " + d[2:7] + "-" + d[7:]
	case 10:
		return "(" + d[:2] + ") " + d[2:6] + "-" + d[6:]
	}
	return s
}

// ValidateComplete exige o cadastro completo (BO-11): nome, razão social, CNPJ
// válido e endereço (complemento é opcional). Espera o perfil normalizado.
func (p Profile) ValidateComplete() error {
	var fields []lessonplan.FieldError
	req := func(field, v string, max int) {
		switch {
		case v == "":
			fields = append(fields, lessonplan.FieldError{Field: field, Reason: "required"})
		case utf8.RuneCountInString(v) > max:
			fields = append(fields, lessonplan.FieldError{Field: field, Reason: "too_long"})
		}
	}
	req("name", p.Name, maxNameLen)
	req("legal_name", p.LegalName, 160)
	req("street", p.Address.Street, 160)
	req("number", p.Address.Number, 20)
	req("district", p.Address.District, 80)
	req("city", p.Address.City, 80)
	if utf8.RuneCountInString(p.Address.Complement) > 80 {
		fields = append(fields, lessonplan.FieldError{Field: "complement", Reason: "too_long"})
	}
	if !ValidCNPJ(p.CNPJ) {
		fields = append(fields, lessonplan.FieldError{Field: "cnpj", Reason: "invalid"})
	}
	if len(p.Address.CEP) != 8 {
		fields = append(fields, lessonplan.FieldError{Field: "cep", Reason: "invalid"})
	}
	if !ValidUF(p.Address.UF) {
		fields = append(fields, lessonplan.FieldError{Field: "uf", Reason: "invalid"})
	}
	req("contact_name", p.Contact.Name, maxNameLen)
	if e := p.Contact.Email; e == "" || !strings.Contains(e, "@") || strings.ContainsAny(e, " ,;") || len(e) > 254 {
		fields = append(fields, lessonplan.FieldError{Field: "contact_email", Reason: "invalid"})
	}
	if n := len(p.Contact.Phone); n != 10 && n != 11 {
		fields = append(fields, lessonplan.FieldError{Field: "contact_phone", Reason: "invalid"})
	}
	if len(fields) > 0 {
		return lessonplan.Invalid(completeMessage(fields), fields...)
	}
	return nil
}

var fieldLabel = map[string]string{
	"name": "nome", "legal_name": "razão social", "cnpj": "CNPJ", "cep": "CEP",
	"street": "logradouro", "number": "número", "complement": "complemento",
	"district": "bairro", "city": "cidade", "uf": "UF",
	"contact_name": "nome do responsável", "contact_email": "e-mail do responsável",
	"contact_phone": "telefone do responsável",
}

func completeMessage(fields []lessonplan.FieldError) string {
	names := make([]string, 0, len(fields))
	for _, f := range fields {
		names = append(names, fieldLabel[f.Field])
	}
	return "cadastro da escola incompleto ou inválido: " + strings.Join(names, ", ")
}

// Profile devolve os dados cadastrais da escola.
func (s School) Profile() Profile {
	return Profile{Name: s.Name, LegalName: s.LegalName, CNPJ: s.CNPJ, Address: s.Address, Contact: s.Contact}
}

// ApplyProfile valida e grava os dados cadastrais completos (BO-11).
func (s *School) ApplyProfile(p Profile, now time.Time) error {
	p = p.Normalize()
	if err := p.ValidateComplete(); err != nil {
		return err
	}
	s.Name, s.LegalName, s.CNPJ, s.Address, s.Contact = p.Name, p.LegalName, p.CNPJ, p.Address, p.Contact
	s.UpdatedAt = now
	return nil
}
