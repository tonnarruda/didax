import { test } from 'node:test'
import assert from 'node:assert/strict'

import { aiButton, concludePayload, estimateText, jobText, originLabel, questionStatus, quickPoints, rowAccepted, rowsOf, runSummary, shortcut } from './openGrading.js'

const question = {
  item_index: 3,
  max: 2,
  groups: [
    { key: 'g1', text: 'A inclinação do eixo', points: 2, comment: '', source: 'ai', cache: '', students: [{ submission_id: 's1' }, { submission_id: 's2' }, { submission_id: 's3' }] },
    { key: 'g2', text: 'o eixo', points: 1, comment: 'Faltou a inclinação.', source: 'ai', cache: 'self', students: [{ submission_id: 's4' }] },
    { key: 'g3', text: 'não sei', points: null, comment: '', source: '', cache: '', students: [{ submission_id: 's5' }] },
  ],
  blank: [{ submission_id: 's6' }],
}

test('originLabel segue o cache antes da origem', () => {
  assert.equal(originLabel(question.groups[1]), 'mesma resposta corrigida antes por você')
  assert.equal(originLabel({ ...question.groups[1], cache: 'ai' }), 'mesma resposta corrigida antes (IA)')
  assert.equal(originLabel({ ...question.groups[1], cache: 'teacher' }), 'mesma resposta corrigida antes por um professor da escola')
  assert.equal(originLabel(question.groups[0]), 'sugerido pela IA')
  assert.equal(originLabel({ ...question.groups[0], reviewed: true }), 'IA, revisada pelo professor')
  assert.equal(originLabel(question.groups[2]), 'sem nota ainda')
})

test('estimateText mostra o que vai para a IA e quanto custa', () => {
  assert.equal(
    estimateText({ answers: 33, groups: 20, suggested: 0, cached: 8, new: 12, credits: 2 }),
    '33 respostas · 20 distintas · 8 já corrigidas antes · 12 novas para a IA · 2 créditos',
  )
  assert.equal(estimateText({ answers: 1, groups: 1, new: 1, credits: 1 }), '1 resposta · 1 nova para a IA · 1 crédito')
  assert.equal(estimateText({ answers: 0 }), 'Nenhuma resposta escrita nesta turma ainda')
})

test('aiButton: tudo em cache aplica sem crédito; nada a fazer desliga', () => {
  assert.deepEqual(aiButton({ new: 3, cached: 1 }), { label: 'Corrigir a turma com IA', disabled: false })
  assert.equal(aiButton({ new: 0, cached: 4 }).label, 'Aplicar as notas já corrigidas · 0 crédito')
  assert.equal(aiButton({ new: 0, cached: 0 }).disabled, true)
})

test('atalhos e pontos rápidos', () => {
  assert.equal(shortcut('A'), 'accept')
  assert.equal(shortcut('Enter'), 'next')
  assert.equal(shortcut('ArrowUp'), 'up')
  assert.equal(shortcut('x'), '')
  assert.equal(quickPoints('zero', 2), 0)
  assert.equal(quickPoints('half', 3), 1.5)
  assert.equal(quickPoints('full', 2.5), 2.5)
})

test('desfazer o grupo vira uma linha por aluno', () => {
  const rows = rowsOf(question, { g1: true })
  assert.equal(rows.length, 5)
  assert.deepEqual(rows.slice(0, 3).map((r) => r.id), ['g1:s1', 'g1:s2', 'g1:s3'])
  assert.equal(rows[0].group.points, 2)
})

test('concludePayload: aceita, ajusta e recusa linha sem nota', () => {
  const rows = rowsOf(question)
  const edits = { g2: { points: '1,5', comment: 'Quase.' } }
  const { grades, missing } = concludePayload(question, rows, edits)
  assert.deepEqual(missing, ['g3'])
  assert.deepEqual(grades[0], { submission_ids: ['s1', 's2', 's3'], points: 2, comment: '', accepted: true })
  assert.deepEqual(grades[1], { submission_ids: ['s4'], points: 1.5, comment: 'Quase.', accepted: false })
  const done = concludePayload(question, rows, { ...edits, g3: { points: '0' } })
  assert.equal(done.missing.length, 0)
  assert.equal(done.grades[2].accepted, false)
  assert.equal(concludePayload(question, rows, { g3: { points: '3' } }).missing.includes('g3'), true)
})

test('rowAccepted: comentário mudado deixa de ser aceite', () => {
  const [row] = rowsOf(question).slice(1)
  assert.equal(rowAccepted(row, {}), true)
  assert.equal(rowAccepted(row, { g2: { comment: 'outro' } }), false)
})

test('questionStatus', () => {
  assert.equal(questionStatus(question), '1 sem nota')
  assert.equal(questionStatus({ ...question, concluded: true }), 'concluída')
  assert.equal(questionStatus({ groups: [], blank: [{}] }), 'só em branco')
})

test('jobText e runSummary', () => {
  assert.equal(jobText(null), null)
  assert.equal(jobText({ status: 'running', created_at: '2026-12-16T14:03:00Z' }).tone, 'info')
  assert.equal(jobText({ status: 'failed', error: 'x' }).tone, 'warning')
  assert.equal(jobText({ status: 'done', failed_units: 1, finished_at: '2026-12-16T14:10:00Z' }).tone, 'warning')
  assert.equal(jobText({ status: 'done', failed_units: 0, finished_at: '2026-12-16T14:10:00Z' }).tone, 'success')
  assert.equal(runSummary({ from_ai: 3, from_cache: 2, credits: 1 }), '3 respostas corrigidas pela IA · 2 vieram de correções anteriores · 1 crédito.')
})
