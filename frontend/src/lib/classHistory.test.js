import assert from 'node:assert/strict'
import { test } from 'node:test'

import { classAssessmentHistory } from './classHistory.js'

const periods = [
  { id: '2026-1', name: '1º bimestre' },
  { id: '2026-2', name: '2º bimestre' },
]

test('ordena pelo calendário e calcula entregas, correções e média', () => {
  const rows = classAssessmentHistory(
    [
      { id: 'a1', title: 'Prova 1', period_id: '2026-1', created_at: '2026-03-10T10:00:00Z' },
      { id: 'a2', title: 'Prova 2', period_id: '2026-2', created_at: '2026-05-10T10:00:00Z' },
      { id: 'a3', title: 'Trabalho', period_id: '2026-2', created_at: '2026-06-01T10:00:00Z' },
      { id: 'a4', title: 'Antiga', period_id: '2025-4', created_at: '2025-11-01T10:00:00Z' },
    ],
    [
      { assessment_id: 'a2', status: 'graded', score: 8 },
      { assessment_id: 'a2', status: 'graded', score: 6.5 },
      { assessment_id: 'a2', status: 'pending', score: 7 },
      { assessment_id: 'a1', status: 'pending', score: null },
    ],
    periods,
  )
  assert.deepEqual(rows.map((r) => r.id), ['a3', 'a2', 'a1', 'a4'])
  const a2 = rows.find((r) => r.id === 'a2')
  assert.equal(a2.periodName, '2º bimestre')
  assert.deepEqual([a2.submitted, a2.graded, a2.pending], [3, 2, 1])
  // A sugestão pendente (7) não entra na média.
  assert.equal(a2.average, 7.25)
  const a1 = rows.find((r) => r.id === 'a1')
  assert.equal(a1.average, null)
  assert.equal(rows.find((r) => r.id === 'a4').periodName, '2025-4')
})

test('sem envios: zeros e sem média', () => {
  const [row] = classAssessmentHistory([{ id: 'x', title: 'X' }], [], periods)
  assert.deepEqual([row.submitted, row.graded, row.pending, row.average, row.periodName], [0, 0, 0, null, 'Sem período'])
})
