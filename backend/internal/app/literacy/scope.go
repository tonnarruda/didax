package literacy

import (
	"slices"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

// Recorte da coordenação (F1-01b, D3) no Letramento. Sem recorte (professor,
// direção, administração, coordenação que vê a escola inteira), nada muda.

// seesAnyClass vale para a atividade: aparece se alguma das turmas dela está no
// recorte. As produções e leituras são filtradas uma a uma, pela turma do aluno.
func seesAnyClass(actor lessonplan.Actor, classIDs []string) bool {
	return actor.Scope == nil || slices.ContainsFunc(classIDs, actor.SeesClass)
}

func seesActivity(actor lessonplan.Actor, a *lit.Activity) bool {
	return seesAnyClass(actor, a.ClassIDs)
}

func seesReadingActivity(actor lessonplan.Actor, a *lit.ReadingActivity) bool {
	return seesAnyClass(actor, a.ClassIDs)
}

func seesSubmission(actor lessonplan.Actor, sub *lit.Submission) bool {
	return actor.SeesClass(sub.ClassID)
}
