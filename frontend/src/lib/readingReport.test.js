import assert from 'node:assert/strict'
import { test } from 'node:test'

import { average, groupChange, prosodyCounts, signed, studentChange } from './readingReport.js'

test('números em português, com sinal e sem "−0"', () => {
  assert.equal(average(null), '—')
  assert.equal(average(61.25), '61,3')
  assert.deepEqual([8.24, -3, 0.01, -0.01].map(signed), ['+8,2', '−3', '0', '0'])
  assert.equal(prosodyCounts({ media: 2, boa: 3, indefinida: 1 }), 'Boa 3 · Média 2')
  assert.equal(prosodyCounts({}), '—')
})

test('turma: a variação sempre diz de quantos alunos vem', () => {
  assert.deepEqual(groupChange({ students: 0, compared: 0 }), { main: '—', note: '' })
  assert.deepEqual(groupChange({ students: 4, compared: 0 }), { main: '—', note: 'sem leituras comparáveis' })
  assert.deepEqual(groupChange({ students: 4, compared: 1, same_text: 0, words_per_minute_change: 5 }), { main: '+5 palavras/min', note: '1 aluno comparado' })
  assert.equal(groupChange({ students: 4, compared: 3, same_text: 3, words_per_minute_change: 5 }).note, '3 alunos comparados, todos no mesmo texto')
})

test('aluno: motivo quando não compara; avisos quando compara', () => {
  assert.equal(studentChange({ no_comparison: 'textos_nao_equivalentes' }).note, 'leu textos que não se comparam')
  const at = (words_per_minute, accuracy, prosody_label) => ({ words_per_minute, accuracy, prosody_label })
  assert.deepEqual(studentChange({ comparison: { first: at(50, 0.9, 'media'), last: at(58.2, 0.93, 'boa'), same_text: true, other_rule: true } }), {
    main: '+8,2 palavras/min',
    note: 'precisão +3 pontos · expressividade de média para boa · mesmo texto relido · medidas por versões diferentes do sistema',
  })
  assert.equal(studentChange({ comparison: { first: at(50, 0.9, 'media'), last: at(50, 0.91, 'media') } }).note, 'precisão +1 ponto')
})
