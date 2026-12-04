/**
 * Atividade direcionada (F2-06): avaliação ou material para alguns alunos
 * das turmas. Lista vazia é a turma inteira.
 */

/**
 * Alunos das turmas escolhidas, sem repetir, com o nome da turma. O aluno
 * anonimizado (F4-03) não aparece: continua na turma, mas sai das listas de
 * ação (decisão de 2026-12-04).
 */
export function studentsOf(classes = []) {
  const seen = new Set()
  const out = []
  for (const c of classes) {
    for (const s of c.students ?? []) {
      if (seen.has(s.id) || s.anonymized) continue
      seen.add(s.id)
      out.push({ id: s.id, name: s.name, className: c.name })
    }
  }
  return out.sort((a, b) => a.className.localeCompare(b.className, 'pt-BR') || a.name.localeCompare(b.name, 'pt-BR'))
}

/**
 * Tira da lista os alunos que não estão mais em nenhuma turma escolhida
 * (desmarcar a turma não pode deixar aluno de outra turma na lista: o
 * servidor recusa).
 */
export function pruneTargets(studentIds = [], classes = []) {
  const enrolled = new Set(studentsOf(classes).map((s) => s.id))
  return studentIds.filter((id) => enrolled.has(id))
}

/** Rótulo para listas: "Turma inteira" ou "3 alunos". */
export function targetLabel(studentIds = []) {
  const n = studentIds?.length ?? 0
  if (n === 0) return 'Turma inteira'
  return n === 1 ? '1 aluno' : `${n} alunos`
}

export function toggleTarget(studentIds = [], id) {
  return studentIds.includes(id) ? studentIds.filter((v) => v !== id) : [...studentIds, id]
}
