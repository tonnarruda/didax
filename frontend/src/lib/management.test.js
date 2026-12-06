import assert from 'node:assert/strict'
import { test } from 'node:test'

import { delta, directionInfo, levelInfo, ofTotal, score, signalLabel, trendCaveats, trendSections } from './management.js'

test('rótulos', () => {
  assert.equal(directionInfo('queda').label, 'Queda')
  assert.equal(directionInfo('queda').tone, 'bad')
  assert.equal(directionInfo('xpto').label, 'Sem comparação')
  assert.equal(signalLabel('recorrente'), 'Dificuldade recorrente')
  assert.equal(signalLabel('novo'), 'novo')
  assert.equal(levelInfo('alto').label, 'Risco alto')
  assert.equal(levelInfo('moderado').tone, 'warn')
  assert.equal(ofTotal(1, 1, 'turma', 'turmas'), '1 de 1 turma')
  assert.equal(ofTotal(3, 5, 'turma', 'turmas'), '3 de 5 turmas')
})

test('números pt-BR', () => {
  assert.equal(score(5.4166), '5,4')
  assert.equal(score(10), '10,0')
  assert.equal(score(null), '—')
  assert.equal(delta(-7), '−7,0')
  assert.equal(delta(0.04), '0,0')
  assert.equal(delta(1.25), '+1,3')
  assert.equal(delta(undefined), '—')
})

test('tendências por seção, sem comparação no fim', () => {
  const t = (section, label, direction) => ({ section, label, direction })
  const out = trendSections([t('Escola', 'Todas', 'queda'), t('Turma', '8º A', 'sem_dados'), t('Turma', '7º A', 'queda'), t('Série', '7º ano', 'alta')])
  assert.deepEqual(out.map((s) => s.section), ['Escola', 'Turma', 'Série'])
  assert.deepEqual(out[1].items.map((i) => i.label), ['7º A', '8º A'])
  assert.deepEqual(trendSections(), [])
})

test('cuidados de leitura', () => {
  assert.deepEqual(trendCaveats({ unequal_assessments: true, small_sample: true }),
    ['Quantidades diferentes de avaliações nos dois períodos', 'Amostra pequena'])
  assert.deepEqual(trendCaveats({}), [])
})
