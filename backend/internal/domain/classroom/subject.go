package classroom

import (
	"strings"

	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
)

// subjectAliases leva nomes diferentes da mesma disciplina a uma chave só
// (a turma diz "Português", o material importado diz "Língua Portuguesa").
var subjectAliases = map[string]string{
	"lingua portuguesa": "portugues",
	"lingua inglesa":    "ingles",
	"educacao fisica":   "educacao fisica",
	"artes":             "arte",
}

// SubjectKey é a chave para comparar disciplinas: sem acento, sem caixa e
// sem espaço sobrando, com os apelidos unificados. Vazio continua vazio.
func SubjectKey(subject string) string {
	k := strings.Join(strings.Fields(strings.ToLower(domainid.FoldAccents(subject))), " ")
	if alias, ok := subjectAliases[k]; ok {
		return alias
	}
	return k
}

// TeacherSubjects são as chaves das disciplinas que o professor dá nas
// turmas ativas.
func TeacherSubjects(classes []*Class, teacherID string) map[string]bool {
	out := map[string]bool{}
	for _, c := range classes {
		if c == nil || (c.Status != "" && c.Status != StatusActive) {
			continue
		}
		for _, a := range c.Teachers {
			if a.TeacherID == teacherID {
				if k := SubjectKey(a.Subject); k != "" {
					out[k] = true
				}
			}
		}
	}
	return out
}

// SameSubject compara duas disciplinas sem ligar para caixa, acento e espaço.
func SameSubject(a, b string) bool { return SubjectKey(a) == SubjectKey(b) }
