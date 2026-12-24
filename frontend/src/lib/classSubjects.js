import { ownsContent } from './session.js'

/**
 * Disciplinas da turma (F1-02). Cada disciplina tem um professor; chamada,
 * fechamento e boletim são por disciplina.
 */

/** As disciplinas que o usuário escolhe na tela: o professor, as suas; coordenação e direção, todas. */
export function subjectOptions(klass, user) {
  const teachers = klass?.teachers ?? []
  const own = teachers.filter((t) => ownsContent(user, t.teacher_id)).map((t) => t.subject)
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

/**
 * Uma linha por disciplina que o usuário escolhe na turma (`my_subjects`),
 * com `subject` sendo essa disciplina. As telas de criação (plano, avaliação,
 * material) comparam `c.subject` com a disciplina escolhida; com o rótulo
 * juntado ("Ciências, Matemática") a professora de Ciências não achava a
 * própria turma. Turma antiga, sem disciplinas, fica como veio.
 */
export function bySubject(classes) {
  const out = []
  for (const c of classes ?? []) {
    const subjects = [...new Set(c?.my_subjects?.length ? c.my_subjects : c?.subjects ?? [])].filter(Boolean)
    if (subjects.length === 0) {
      out.push(c)
      continue
    }
    for (const subject of subjects) out.push({ ...c, subject, subject_label: c.subject })
  }
  return out
}

/** Tira turmas repetidas (a mesma turma em duas disciplinas), mantendo a ordem. */
export function uniqueById(classes) {
  const seen = new Set()
  return (classes ?? []).filter((c) => (seen.has(c.id) ? false : (seen.add(c.id), true)))
}
