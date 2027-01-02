import assert from 'node:assert/strict'
import test from 'node:test'

import { actionTitle, codesText, effectSummary, gapText, periodOptions, periodWord, share, shares, skillBar } from './radarOverview.js'

test('porcentagens: inteiras, somam 100, e zero sem total', () => {
  assert.deepEqual(shares([2, 1, 0]), [67, 33, 0])
  assert.deepEqual(shares([1, 1, 1]).reduce((a, b) => a + b), 100)
  assert.deepEqual(shares([0, 0]), [0, 0])
  assert.equal(share(5, 10), 50)
  assert.equal(share(1, 0), 0)
})

test('período: marca o de hoje e usa o nome que a escola usa', () => {
  const data = { current_period: '2026-4', periods: [{ id: '2026-4', name: '4º bimestre' }, { id: '2026', name: 'Ano todo' }] }
  assert.deepEqual(periodOptions(data).map((o) => o.label), ['4º Bimestre (Atual)', 'Ano todo'])
  assert.equal(periodWord(data.periods[1]), 'ano')
  assert.equal(gapText('insufficient', { id: '2026-1', name: '1º Trimestre' }), 'Faltam diagnósticos para fechar o trimestre')
})

test('ações: severa só quando é, e os códigos não crescem sem fim', () => {
  assert.equal(actionTitle({ students: [1], severe: 1 }), '1 aluno com dificuldade severa')
  assert.equal(actionTitle({ students: [1, 2, 3], severe: 1 }), '3 alunos com dificuldade, 1 severa')
  assert.equal(actionTitle({ students: [1, 2], severe: 0 }), '2 alunos com dificuldade')
  const s = ['A', 'B', 'C', 'D'].map((skill_code) => ({ skill_code }))
  assert.equal(codesText(s.slice(0, 2)), 'A e B pendentes')
  assert.equal(codesText(s), 'A, B e mais 2 pendentes')
})

test('barra da habilidade: quem falta avaliar não vira "sem dificuldade"', () => {
  const b = skillBar({ students: 2, evaluated: 6, enrolled: 10 })
  assert.deepEqual([b.ok, b.hit], [40, 20])
  assert.match(b.text, /4 ainda sem avaliação/)
})

test('efeito: sem evidência conta no total, e "alunos" só se cada um conta uma vez', () => {
  const counts = { total: 3, reached: 1, improved: 1, unchanged: 0, worse: 0, insufficient_evidence: 1 }
  const e = effectSummary({ counts, pairs: [{ student_id: 'a' }, { student_id: 'b' }, { student_id: 'c' }] })
  assert.equal(e.pct, 67)
  assert.equal(e.text, '2 de 3 alunos recuperaram nota/habilidade')
  assert.equal(e.goal, '1 de 3 atingiu a meta')
  assert.match(effectSummary({ counts, pairs: [{ student_id: 'a' }, { student_id: 'a' }, { student_id: 'c' }] }).text, /^2 de 3 resultados/)
  assert.equal(effectSummary({ counts: { total: 0 } }), null)
})
