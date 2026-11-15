/**
 * Agrupa as turmas do aluno pela turma em si ("6º ano A"): no seed e na
 * importação cada disciplina é uma turma separada, mas para o aluno é uma
 * turma só, com várias disciplinas.
 */
export function groupStudentClasses(items = []) {
  const groups = new Map()
  for (const c of items) {
    const key = `${(c.name || '').trim().toLowerCase()}|${(c.grade || '').trim().toLowerCase()}`
    if (!groups.has(key)) groups.set(key, { key, name: c.name || 'Turma', grade: c.grade || '', subjects: [] })
    groups.get(key).subjects.push({ id: c.id, subject: c.subject || 'Sem disciplina' })
  }
  const out = [...groups.values()]
  for (const g of out) g.subjects.sort((a, b) => a.subject.localeCompare(b.subject, 'pt-BR'))
  return out.sort((a, b) => a.name.localeCompare(b.name, 'pt-BR', { numeric: true }))
}

/** Resumo da frequência do próprio aluno: { present, total, percent }. */
export function ownAttendance(sessions = [], studentId) {
  let present = 0
  let total = 0
  for (const s of sessions) {
    const mark = (s.marks || []).find((m) => m.student_id === studentId)
    if (!mark) continue
    total += 1
    if (mark.present) present += 1
  }
  return { present, total, percent: total ? Math.round((present * 1000) / total) / 10 : null }
}
