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
