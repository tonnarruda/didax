package school

import "strings"

// Slug é o nome da escola no endereço (colegio-azul em
// colegio-azul-didax.app-edu.workers.dev). Sai do ID, que é único e não muda
// depois do cadastro: link de convite já enviado não quebra. Endereço não
// aceita "_", que vira "-".
func Slug(id string) string {
	return strings.Trim(strings.ReplaceAll(strings.TrimPrefix(id, "sch_"), "_", "-"), "-")
}

// URLSlug é o slug em uso: o escolhido para a escola ou, sem ele, o do ID.
func (s School) URLSlug() string {
	if s.Slug != "" {
		return s.Slug
	}
	return Slug(s.ID)
}
