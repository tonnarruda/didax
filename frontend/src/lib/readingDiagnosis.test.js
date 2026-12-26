import assert from 'node:assert/strict'
import { test } from 'node:test'

import { aptitude, comparison, diagnosisCell, isPending } from './readingDiagnosis.js'

test('a coluna mostra a situação ou a categoria', () => {
  assert.equal(diagnosisCell({}), '—')
  assert.equal(diagnosisCell({ diagnosis: { status: 'pendente' } }), 'Analisando…')
  assert.equal(diagnosisCell({ diagnosis: { status: 'falhou' } }), 'Análise falhou')
  assert.equal(diagnosisCell({ diagnosis: { status: 'pronto', level_label: 'Leitor fluente' } }), 'Leitor fluente')
  assert.equal(isPending({}), false)
})

test('inconclusivo e série sem referência não viram "não apto"', () => {
  assert.equal(aptitude({ verdict: false, apt: false }), null)
  assert.equal(aptitude(undefined), null)
  assert.equal(aptitude({ verdict: true, apt: true }).label, 'Apto para a série')
  assert.equal(aptitude({ verdict: true, apt: false }).label, 'Ainda não apto')
})

test('compara com a referência sem arredondar em cima do corte', () => {
  const d = { verdict: true, mark: { words_per_minute: 65, above: true, accuracy: 0.9 }, speed_met: false, accuracy_met: true }
  const [speed, acc] = comparison(d, { words_per_minute: 64.8, accuracy: 0.904 })
  assert.deepEqual([speed.value, speed.goal, speed.met], ['64,8 palavras corretas por minuto', 'mais de 65', false])
  assert.deepEqual([acc.value, acc.goal, acc.met], ['90,4%', 'mais de 90%', true])
  assert.equal(comparison({ verdict: true, mark: { ...d.mark, above: false } }, { words_per_minute: 1, accuracy: 1 })[0].goal, '65 ou mais')
  assert.deepEqual(comparison({ ...d, verdict: false }, { words_per_minute: 125, accuracy: 0.5 }), []) // inconclusivo
  assert.deepEqual(comparison({}, { words_per_minute: 1 }), [])
})
