package school_test

import (
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// BO-11: CNPJ com dígitos verificadores.
func TestValidCNPJ(t *testing.T) {
	for _, ok := range []string{"11.222.333/0001-81", "11222333000181", "11.444.777/0001-61"} {
		if !school.ValidCNPJ(ok) {
			t.Errorf("%s deveria ser válido", ok)
		}
	}
	for _, bad := range []string{"", "11.222.333/0001-80", "11111111111111", "1122233300018", "112223330001811"} {
		if school.ValidCNPJ(bad) {
			t.Errorf("%s deveria ser inválido", bad)
		}
	}
	if school.FormatCNPJ("11222333000181") != "11.222.333/0001-81" {
		t.Error("FormatCNPJ")
	}
	if school.FormatPhone("11988887777") != "(11) 98888-7777" || school.FormatPhone("1133334444") != "(11) 3333-4444" {
		t.Error("FormatPhone")
	}
}

func completo() school.Profile {
	return school.Profile{
		Name: " Colégio X ", LegalName: "Colégio X Ltda", CNPJ: "11.222.333/0001-81",
		Address: school.Address{CEP: "01310-100", Street: "Av. Paulista", Number: "1000", District: "Bela Vista", City: "São Paulo", UF: "sp"},
		Contact: school.Contact{Name: "Diretora", Email: " Direcao@X.com ", Phone: "(11) 98888-7777"},
	}
}

// BO-11: cadastro completo exigido; normalização.
func TestApplyProfile(t *testing.T) {
	s, _ := school.New("sch_x", "Colégio X", time.Now())
	later := time.Now().Add(time.Hour)
	if err := s.ApplyProfile(completo(), later); err != nil {
		t.Fatal(err)
	}
	if s.Name != "Colégio X" || s.CNPJ != "11222333000181" || s.Address.CEP != "01310100" || s.Address.UF != "SP" ||
		s.Contact.Email != "direcao@x.com" || s.Contact.Phone != "11988887777" || !s.UpdatedAt.Equal(later) {
		t.Fatalf("normalizado = %+v", s)
	}
	if s.Profile().Contact.Name != "Diretora" {
		t.Error("Profile()")
	}

	cases := map[string]func(p *school.Profile){
		"razão social":            func(p *school.Profile) { p.LegalName = "" },
		"CNPJ":                    func(p *school.Profile) { p.CNPJ = "11.222.333/0001-80" },
		"CEP":                     func(p *school.Profile) { p.Address.CEP = "123" },
		"logradouro":              func(p *school.Profile) { p.Address.Street = " " },
		"número":                  func(p *school.Profile) { p.Address.Number = "" },
		"bairro":                  func(p *school.Profile) { p.Address.District = "" },
		"cidade":                  func(p *school.Profile) { p.Address.City = "" },
		"UF":                      func(p *school.Profile) { p.Address.UF = "XX" },
		"complemento":             func(p *school.Profile) { p.Address.Complement = strings.Repeat("c", 81) },
		"nome do responsável":     func(p *school.Profile) { p.Contact.Name = "" },
		"e-mail do responsável":   func(p *school.Profile) { p.Contact.Email = "sem-arroba" },
		"telefone do responsável": func(p *school.Profile) { p.Contact.Phone = "98888-7777" },
	}
	for want, mutate := range cases {
		p := completo()
		mutate(&p)
		s2, _ := school.New("sch_y", "Y", time.Now())
		err := s2.ApplyProfile(p, time.Now())
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v", want, err)
		}
	}
	// Complemento é opcional.
	p := completo()
	p.Address.Complement = ""
	s3, _ := school.New("sch_z", "Z", time.Now())
	if err := s3.ApplyProfile(p, time.Now()); err != nil {
		t.Fatalf("sem complemento: %v", err)
	}
}
