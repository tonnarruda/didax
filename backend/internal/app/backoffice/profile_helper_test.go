package backoffice_test

import (
	"fmt"

	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// testProfile monta um cadastro completo com CNPJ válido e único por seed.
func testProfile(name string, seed int) school.Profile {
	base := fmt.Sprintf("11222333%04d", seed)
	return school.Profile{
		Name: name, LegalName: name + " Ltda", CNPJ: base + school.CNPJCheckDigits(base),
		Address: school.Address{CEP: "01310-100", Street: "Av. Paulista", Number: "1000", District: "Bela Vista", City: "São Paulo", UF: "SP"},
		Contact: school.Contact{Name: "Diretora", Email: "direcao@escola.com.br", Phone: "(11) 98888-7777"},
	}
}
