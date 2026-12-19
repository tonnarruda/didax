// Package classestest ajuda os testes de outros módulos a montar turmas e
// matrículas como a escola monta (SPEC-025): quem cria a turma e matricula é
// a gestão; o professor entra como professor da disciplina.
package classestest

import "github.com/tonnarruda/didax/backend/internal/domain/lessonplan"

// Admin é a administração da escola do ator (mesmo tenant), para montar a
// turma e matricular alunos nos testes.
func Admin(of lessonplan.Actor) lessonplan.Actor {
	return lessonplan.Actor{UserID: "usr_adm_test", Name: "Secretaria", Role: lessonplan.RoleAdmin, TenantID: of.TenantID}
}
