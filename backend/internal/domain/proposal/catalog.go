package proposal

import "github.com/tonnarruda/didax/backend/internal/domain/school"

// baseFeatures valem para qualquer escola: não são recurso do catálogo.
var baseFeatures = []string{
	"Turmas, alunos e professores",
	"Calendário escolar",
}

// Features lista o que a escola recebe, no vocabulário da escola: a base e
// cada recurso contratado (DIDAX-COM-004).
func Features(mods []school.Module) []string {
	out := append([]string{}, baseFeatures...)
	for _, m := range mods {
		if c, ok := m.Item(); ok {
			out = append(out, c.Label+": "+c.Description)
		}
	}
	return out
}
