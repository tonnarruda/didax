import assert from 'node:assert/strict'
import { test } from 'node:test'

import { canAffordAI, correctionOptions, correctionRows, nextReview, pendingCount, queueActivities } from './correctionQueue.js'

const w = (id, action, activity = 'a1', title = 'Meu bairro', at = '2026-12-10T10:00:00Z') => ({ submission: { id, submitted_at: at }, action, activity_id: activity, activity_title: title })
const p = (id, activity = 'a1', manual = false, title = 'Meu bairro') => ({ result: { id, manual }, submission: { activity_id: activity, submitted_at: '2026-12-09T10:00:00Z' }, activity_title: title })

test('correctionRows: uma lista, o que dá para concluir primeiro', () => {
  const rows = correctionRows(
    [w('s1', 'correct', 'a1', 'Meu bairro', '2026-12-11T10:00:00Z'), w('s2', 'validate'), w('s3', 'queued'), w('s4', 'retry'), w('s5', 'correct')],
    [p('r1'), p('r2', 'a1', true)],
  )
  assert.deepEqual(
    rows.map((r) => [r.kind, r.result?.id ?? r.submission.id]),
    [
      ['approve', 'r1'],
      ['manual_draft', 'r2'],
      ['correct', 's5'],
      ['correct', 's1'],
      ['validate', 's2'],
      ['failed', 's4'],
      ['queued', 's3'],
    ],
  )
})

test('filtro por atividade e lista de atividades', () => {
  const rows = correctionRows([w('s1', 'correct', 'a1'), w('s2', 'correct', 'a2', 'Carta')], [p('r1', 'a2', false, 'Carta')], 'a2')
  assert.deepEqual(rows.map((r) => r.kind), ['approve', 'correct'])
  assert.deepEqual(queueActivities([w('s1', 'correct', 'a1'), w('s2', 'correct', 'a2', 'Carta')], [p('r1', 'a3', false, 'Abelhas')]).map((a) => a.title), ['Abelhas', 'Carta', 'Meu bairro'])
})

test('pendingCount ignora o que a IA está corrigindo; nextReview prefere a mesma atividade', () => {
  assert.equal(pendingCount([w('s1', 'queued'), w('s2', 'correct')], [p('r1')]), 2)
  const list = [p('r1', 'a1'), p('r2', 'a2'), p('r3', 'a1')]
  assert.equal(nextReview(list, 'r1', 'a1'), 'r3')
  assert.equal(nextReview([p('r1')], 'r1', 'a1'), null)
})

test('correctionOptions: quando a IA não consegue, corrigir à mão vem primeiro', () => {
  assert.deepEqual(correctionOptions('correct').map((o) => o.id), ['ai', 'manual'])
  assert.deepEqual(correctionOptions('approve').map((o) => o.id), ['open_ai', 'manual'])
  assert.deepEqual(correctionOptions('failed').map((o) => o.id), ['manual', 'retry'])
  assert.deepEqual(correctionOptions('no_credits').map((o) => o.id), ['manual', 'follow'])
  assert.equal(correctionOptions('queued')[1].disabled, true)
})

test('canAffordAI: saldo do professor e da escola contra o custo da correção', () => {
  const per = { letramento_correcao: 4, letramento_transcricao: 1 }
  assert.equal(canAffordAI(null), true, 'sem dados, o servidor decide')
  assert.equal(canAffordAI({ available: 516, my_remaining: 1, credits_per_action: per }), false, 'professor com 1 não paga 4')
  assert.equal(canAffordAI({ available: 516, my_remaining: 4, credits_per_action: per }), true)
  assert.equal(canAffordAI({ available: 516, my_remaining: 4, credits_per_action: per }, { needsReading: true }), false, 'foto: leitura + correção = 5')
  assert.equal(canAffordAI({ available: 3, credits_per_action: per }), false, 'escola sem saldo')
  assert.equal(canAffordAI({ blocked: true, available: 100 }), false)
})
