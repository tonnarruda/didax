import assert from 'node:assert/strict'
import { test } from 'node:test'

import { canAffordAI, correctionOptions, correctionRows, enemTotal, isEnemRubric, nextReview, pendingCount, queueActivities } from './correctionQueue.js'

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
  assert.equal(canAffordAI({ mode: 'sombra', available: 0, my_remaining: 0, credits_per_action: per }), true, 'sombra não bloqueia (A-40)')
  assert.equal(canAffordAI({ mode: 'ativo', available: 0, credits_per_action: per }), false, 'ativo sem saldo bloqueia')
  // ENEM tem peso próprio (calibração de dez/2026).
  const both = { letramento_correcao: 8, letramento_enem: 4, letramento_transcricao: 1 }
  assert.equal(canAffordAI({ mode: 'ativo', available: 5, credits_per_action: both }, { enem: true }), true, 'ENEM custa 4')
  assert.equal(canAffordAI({ mode: 'ativo', available: 5, credits_per_action: both }), false, 'produção custa 8')
})

test('correctionRows por aba: ENEM na Redação ENEM, o resto na Produção Textual', () => {
  const waiting = [{ ...w('s1', 'correct'), enem: true }, w('s2', 'correct')]
  const pending = [{ ...p('r1'), result: { id: 'r1', enem_total: 640 } }, p('r2')]
  assert.deepEqual(correctionRows(waiting, pending, '', 'enem').map((r) => r.result?.id ?? r.submission.id), ['r1', 's1'])
  assert.deepEqual(correctionRows(waiting, pending, '', 'writing').map((r) => r.result?.id ?? r.submission.id), ['r2', 's2'])
  assert.equal(pendingCount(waiting, pending, 'enem'), 2)
})

test('enemTotal soma os pontos dos níveis escolhidos', () => {
  const lv = [0, 40, 80, 120, 160, 200].map((pts, i) => ({ code: `n${i}`, points: pts }))
  const rubric = { kind: 'enem', criteria: ['c1', 'c2', 'c3', 'c4', 'c5'].map((key) => ({ key, levels: lv })) }
  assert.equal(isEnemRubric(rubric), true)
  assert.equal(isEnemRubric({ kind: '' }), false)
  assert.deepEqual(enemTotal(rubric, { c1: 'n3', c2: 'n4' }), { total: 280, chosen: 2, count: 5, max: 1000 })
  assert.deepEqual(enemTotal(rubric, {}), { total: 0, chosen: 0, count: 5, max: 1000 })
})
