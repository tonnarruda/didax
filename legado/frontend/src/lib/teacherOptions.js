/**
 * Opções que o professor pode escolher ao criar um plano (série, disciplina):
 * só os valores das turmas dele.
 *
 * A ordem segue a lista completa; valor fora dela vai ao fim, em ordem
 * alfabética. Sem nenhuma turma com o campo preenchido, devolve a lista
 * completa, para não travar a criação do plano de quem ainda não tem turma.
 *
 * @param {Record<string, unknown>[] | null | undefined} classes
 * @param {'grade' | 'subject'} field
 * @param {string[]} all
 * @returns {{ options: string[], restricted: boolean }}
 */
export function teacherOptions(classes, field, all) {
  const own = new Set(
    (classes ?? []).map((c) => String(c?.[field] ?? '').trim()).filter(Boolean),
  )
  if (own.size === 0) return { options: all, restricted: false }
  const known = all.filter((v) => own.has(v))
  const extra = [...own].filter((v) => !all.includes(v)).sort((a, b) => a.localeCompare(b, 'pt-BR'))
  return { options: [...known, ...extra], restricted: true }
}

/**
 * Escopo da geração de prova a partir das turmas do professor: disciplinas
 * dele, séries dele naquela disciplina e as turmas que batem com disciplina e
 * série escolhidas. Assim não aparece combinação que ele não leciona
 * (ex.: Ciências no 9º ano quando só dá Ciências no 7º).
 *
 * Sem turmas (professor novo, ou falha ao carregar), nada é restringido.
 *
 * @param {{ id: string, subject?: string, grade?: string }[] | null | undefined} classes
 * @param {{ subject?: string, grade?: string }} selection
 * @param {{ subjects: string[], grades: string[] }} all
 */
export function examScope(classes, selection, all) {
  const list = classes ?? []
  const subjects = teacherOptions(list, 'subject', all.subjects)
  if (!subjects.restricted) {
    return { subjects: all.subjects, grades: all.grades, classes: list, restricted: false }
  }
  const same = (a, b) => String(a ?? '').trim() === String(b ?? '').trim()
  const ofSubject = list.filter((c) => same(c.subject, selection.subject))
  const grades = teacherOptions(ofSubject.length ? ofSubject : list, 'grade', all.grades).options
  const visible = ofSubject.filter((c) => same(c.grade, selection.grade))
  return { subjects: subjects.options, grades, classes: visible, restricted: true }
}
