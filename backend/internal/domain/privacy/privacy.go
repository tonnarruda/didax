// Package privacy descreve os direitos do titular sobre os dados de um aluno.
package privacy

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// Fate é o que a anonimização faz com uma categoria.
type Fate string

const (
	// FateErased: o dado é apagado.
	FateErased Fate = "erased"
	// FateAliased: o dado fica, ligado ao código anônimo.
	FateAliased Fate = "aliased"
)

// Category é uma categoria de dado do aluno.
type Category struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Data      string `json:"data"`
	Purpose   string `json:"purpose"`
	LegalBase string `json:"legal_base"`
	Retention string `json:"retention"`
	OnErasure Fate   `json:"on_erasure"`
}

// CatalogVersion identifica o registro de finalidade.
const CatalogVersion = "2026-12-04.2"

// Catalog devolve o registro de finalidade e base legal.
func Catalog() []Category {
	const minors = " Por serem dados de crianças e adolescentes, o tratamento observa o melhor interesse do titular (art. 14)."
	return []Category{
		{ID: "identification", Name: "Identificação", Data: "Nome, e-mail e turmas do aluno.",
			Purpose: "Identificar o aluno nas turmas, avaliações, chamadas e relatórios.",
			LegalBase: "Execução do contrato de prestação de serviços educacionais (art. 7º, V) e cumprimento de obrigação legal da escola (art. 7º, II)." + minors,
			Retention: "Enquanto o aluno estiver matriculado; depois, enquanto a escola precisar do registro da vida escolar.",
			OnErasure: FateAliased},
		{ID: "account", Name: "Conta de acesso", Data: "E-mail de login, senha cifrada, sessões abertas, convites e foto de perfil.",
			Purpose: "Permitir que o aluno entre no Didax e faça as atividades.",
			LegalBase: "Execução do contrato (art. 7º, V)." + minors,
			Retention: "Enquanto o aluno usar o Didax.", OnErasure: FateErased},
		{ID: "guardians", Name: "Vínculos com responsáveis", Data: "Quem é responsável pelo aluno no portal.",
			Purpose: "Dar ao responsável acesso ao que a escola liberou no portal sobre o aluno.",
			LegalBase: "Execução do contrato com a família (art. 7º, V) e melhor interesse da criança (art. 14, § 1º)." + minors,
			Retention: "Enquanto o vínculo estiver ativo; o revogado fica registrado para a auditoria.",
			OnErasure: FateErased},
		{ID: "school_record", Name: "Notas, frequência e boletim", Data: "Notas por avaliação, presenças, médias e boletins fechados.",
			Purpose: "Registrar a vida escolar e acompanhar a aprendizagem.",
			LegalBase: "Cumprimento de obrigação legal da escola (art. 7º, II) e execução do contrato (art. 7º, V)." + minors,
			Retention: "Pelo prazo que a escola for obrigada a guardar o registro da vida escolar.",
			OnErasure: FateAliased},
	}
}

// Alias é o código anônimo do aluno.
func Alias(tenantID, studentID string) string {
	h := sha256.Sum256([]byte("didax-privacy|" + tenantID + "|" + studentID))
	return "Aluno removido " + strings.ToUpper(hex.EncodeToString(h[:2]))
}

// IsAlias diz se o nome já é um código anônimo.
func IsAlias(name string) bool { return strings.HasPrefix(name, "Aluno removido ") }
