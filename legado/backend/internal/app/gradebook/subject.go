package gradebook

import (
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
)

// SubjectOf diz de qual disciplina da turma é a avaliação (F1-02). A
// avaliação não guarda a disciplina da turma, só um texto livre; a regra:
//
//  1. Entre as disciplinas que o autor dá na turma, a que bate com o texto
//     da avaliação; se não bater nenhuma e ele der uma só, essa.
//  2. Autor sem vínculo na turma (administração, professor que saiu): a
//     disciplina da turma que bate com o texto.
//  3. Turma com uma disciplina só: essa (como era antes da F1-02).
//
// Sem resposta, ok é falso: a avaliação fica fora do boletim e da trava de
// fechamento, e a tela avisa.
func SubjectOf(c *classroom.Class, a *assessment.Assessment) (subject string, ok bool) {
	text := strings.TrimSpace(a.Subject)
	own := c.SubjectsOf(a.OwnerID)
	for _, s := range own {
		if strings.EqualFold(s, text) {
			return s, true
		}
	}
	if len(own) == 1 {
		return own[0], true
	}
	if len(own) == 0 {
		for _, t := range c.Teachers {
			if strings.EqualFold(t.Subject, text) {
				return t.Subject, true
			}
		}
	}
	if len(c.Teachers) == 1 {
		return c.Teachers[0].Subject, true
	}
	return "", false
}
