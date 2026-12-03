/**
 * Histórico de avaliações da turma (F1-05): uma linha por avaliação, na ordem
 * do calendário (período mais recente primeiro; dentro do período, a mais
 * nova primeiro), com quantos alunos entregaram, quantos foram corrigidos e a
 * média da turma nas corrigidas.
 *
 * - assessments: as avaliações da turma (já filtradas pela API).
 * - corrections: os envios da turma (GET /corrections?class_id=…).
 * - periods: os períodos do ano letivo, na ordem do calendário.
 */
export function classAssessmentHistory(assessments = [], corrections = [], periods = []) {
  const order = new Map(periods.map((p, i) => [p.id, i]))
  const names = new Map(periods.map((p) => [p.id, p.name]))
  const stats = new Map()
  for (const c of corrections) {
    const s = stats.get(c.assessment_id) ?? { submitted: 0, graded: 0, sum: 0, scored: 0 }
    s.submitted += 1
    if (c.status === 'graded') {
      s.graded += 1
      if (c.score !== null && c.score !== undefined && Number.isFinite(Number(c.score))) {
        s.sum += Number(c.score)
        s.scored += 1
      }
    }
    stats.set(c.assessment_id, s)
  }
  const rows = assessments.map((a) => {
    const s = stats.get(a.id) ?? { submitted: 0, graded: 0, sum: 0, scored: 0 }
    return {
      id: a.id,
      title: a.title,
      status: a.status,
      kind: a.kind,
      countsForGrade: a.counts_for_grade,
      periodId: a.period_id || '',
      periodName: names.get(a.period_id) ?? (a.period_id || 'Sem período'),
      createdAt: a.created_at,
      submitted: s.submitted,
      graded: s.graded,
      pending: s.submitted - s.graded,
      average: s.scored > 0 ? s.sum / s.scored : null,
    }
  })
  // Período desconhecido (fora do calendário) vai para o fim.
  const rank = (r) => (order.has(r.periodId) ? order.get(r.periodId) : -1)
  rows.sort((x, y) => rank(y) - rank(x) || String(y.createdAt).localeCompare(String(x.createdAt)))
  return rows
}
