import { test } from 'node:test'
import assert from 'node:assert/strict'

import { gradeRowEligible, sheetSummary, sheetSupport } from './answerSheet.js'

const mcq = (n = 4) => ({ type: 'mcq', choices: Array.from({ length: n }, (_, i) => `op${i}`) })
const open = (points) => ({ type: 'open', points })

test('linha de nota aceita nota até 10 em meios pontos', () => {
  assert.deepEqual([0.5, 1, 2.5, 10, '3'].map(gradeRowEligible), [true, true, true, true, true])
  assert.deepEqual([0, -1, 1.25, 10.5, '', undefined].map(gradeRowEligible), [false, false, false, false, false, false])
})

test('folha separa objetivas, linhas de nota e rodapé', () => {
  const s = sheetSupport([mcq(), open(2.5), open(1.25), { type: 'true_false' }, open(12)])
  assert.equal(s.ok, true)
  assert.deepEqual([s.objective, s.gradeRows, s.footer], [[1, 4], [2], [3, 5]])
  assert.equal(sheetSummary(s), '2 questões objetivas com bolhas para o aluno · a discursiva 2 com linha de nota para você pintar · as discursivas 3, 5 ficam fora e você dá a nota depois')
})

test('folha só com discursivas que cabem na linha', () => {
  const s = sheetSupport([open(3)])
  assert.equal(s.ok, true)
  assert.deepEqual(s.gradeRows, [1])
})

test('no máximo 10 linhas de nota', () => {
  const s = sheetSupport(Array.from({ length: 12 }, () => open(2)))
  assert.equal(s.gradeRows.length, 10)
  assert.deepEqual(s.footer, [11, 12])
})

test('objetivas demais para a v3 tiram a Área do professor', () => {
  const s = sheetSupport([...Array.from({ length: 67 }, () => mcq()), open(2)])
  assert.equal(s.ok, true)
  assert.deepEqual([s.gradeRows, s.footer], [[], [68]])
})

test('explica quando a folha não cabe', () => {
  assert.match(sheetSupport([mcq(6)]).reason, /mais de 5 alternativas/)
  assert.match(sheetSupport(Array.from({ length: 91 }, () => mcq())).reason, /91 questões objetivas/)
  assert.equal(sheetSupport([open(1.25)]).ok, false)
  assert.equal(sheetSupport([]).ok, false)
})
