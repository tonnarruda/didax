/**
 * Disciplinas da turma (F1-02). Cada disciplina tem um professor; chamada,
 * fechamento e boletim são por disciplina.
 */

/** As disciplinas que o usuário escolhe na tela: o professor, as suas; coordenação e direção, todas. */
export function subjectOptions(klass, user) {
  const teachers = klass?.teachers ?? []
  const own = teachers.filter((t) => t.teacher_id === user?.id).map((t) => t.subject)
  if (user?.role === 'professor' && own.length > 0) return own
  return teachers.map((t) => t.subject)
}

/** A disciplina escolhida, se ainda existe; senão a primeira. */
export function pickSubject(options, chosen) {
  return options.includes(chosen) ? chosen : (options[0] ?? '')
}

/** Rótulo de exibição: turma antiga pode ter disciplina sem nome. */
export function subjectLabel(subject) {
  return subject || 'Sem disciplina'
}

/** Situação da turma (F1-03). */
export const CLASS_STATUS_LABEL = { active: 'Ativa', ended: 'Encerrada', archived: 'Arquivada' }
