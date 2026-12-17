import test from 'node:test'
import assert from 'node:assert/strict'

import { batchSummary, gradeOptions, isWorking, optionLabel, pointsLabel, reasonText, reviewOrder, sheetQuestionLabel } from './scanSheets.js'

test('optionLabel: letras, V/F e em branco', () => {
  assert.equal(optionLabel('mcq', 0), 'A')
  assert.equal(optionLabel('mcq', 4), 'E')
  assert.equal(optionLabel('true_false', 0), 'V')
  assert.equal(optionLabel('true_false', 1), 'F')
  assert.equal(optionLabel('mcq', null), 'Em branco')
})

test('batchSummary e isWorking', () => {
  const b = { counts: { committed: 3, needs_review: 1, failed: 1, duplicate: 0, queued: 2, processing: 1 } }
  assert.equal(batchSummary(b), '3 notas lançadas · 1 para revisar · 1 não lida · 3 na fila')
  assert.equal(isWorking(b), true)
  assert.equal(isWorking({ counts: { committed: 1 } }), false)
  assert.equal(batchSummary({ counts: {} }), 'Nenhuma página')
})

test('reasonText junta o motivo e o detalhe do servidor', () => {
  assert.match(reasonText({ reason: 'no_markers' }), /quadrados pretos/)
  assert.equal(reasonText({ reason: '', message: 'foto acima de 15 MB' }), 'foto acima de 15 MB')
  assert.match(reasonText({ reason: 'unsupported_image', message: 'foto HEIC' }), /\(foto HEIC\)$/)
  // QA 07/12/2026 (TC-07): a página de PDF sem imagem repetia o motivo entre parênteses.
  assert.equal(reasonText({ reason: 'pdf_page_without_image', message: 'página sem imagem: envie o PDF do scanner ou fotos' }),
    'Página do PDF sem imagem: envie o PDF do scanner ou fotos.')
})

test('folha do modelo antigo pede nova impressão', () => {
  assert.match(reasonText({ reason: 'old_sheet_version' }), /Baixe e imprima as folhas de novo/)
})

test('reviewOrder põe as pendentes primeiro', () => {
  const got = reviewOrder([
    { item_index: 0, resolved: true }, { item_index: 3, resolved: false }, { item_index: 1, resolved: false },
  ]).map((a) => a.item_index)
  assert.deepEqual(got, [1, 3, 0])
})

test('linha de nota: rótulo e escala de meio em meio ponto', () => {
  assert.equal(pointsLabel(3.5), '3,5')
  assert.equal(pointsLabel(2), '2')
  assert.equal(pointsLabel(null), '—')
  assert.deepEqual(gradeOptions(2.5), [0, 0.5, 1, 1.5, 2, 2.5])
  assert.equal(gradeOptions(10).length, 21)
})

test('sheetQuestionLabel: número do aluno e o da avaliação quando difere', () => {
  assert.equal(sheetQuestionLabel({ item_index: 2 }), 'Questão 3')
  assert.equal(sheetQuestionLabel({ item_index: 2, number: 3 }), 'Questão 3')
  assert.equal(sheetQuestionLabel({ item_index: 2, number: 1 }), 'Questão 1 (nº 3 na avaliação)')
  assert.equal(sheetQuestionLabel({ item_index: 0, number: 0 }), 'Questão 1')
})

test('reviewOrder: na prova embaralhada segue o número da folha do aluno', () => {
  const answers = [
    { item_index: 0, number: 3, resolved: true },
    { item_index: 1, number: 1, resolved: true },
    { item_index: 2, number: 2, resolved: false },
  ]
  assert.deepEqual(reviewOrder(answers).map((a) => a.item_index), [2, 1, 0])
})
