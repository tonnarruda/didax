import assert from 'node:assert/strict'
import { test } from 'node:test'

import { attentionByClass, delta, directionInfo, levelInfo, lowEvidence, ofTotal, score, signalLabel, trendCaveats, trendSections } from './management.js'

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

test('attentionByClass junta alertas, habilidades e hipóteses por turma, em ordem de gravidade', () => {
  const data = {
    risks: [
      { class_id: 'b', class_name: '6º B', level: 'moderado', signals: [{ kind: 'queda' }] },
      { class_id: 'a', class_name: '5º A', level: 'alto', signals: [{ kind: 'atencao' }] },
    ],
    critical_skills: [
      { skill_code: 'EF05MA20', link: '/d?h=20', classes: [{ class_id: 'a', class_name: '5º A', percent: 30 }, { class_id: 'c', class_name: '7º C', percent: 40 }] },
      { skill_code: 'EF05MA06', classes: [{ class_id: 'a', class_name: '5º A', percent: 31 }] },
    ],
    hypothesis_skills: [{ skill_code: 'EF05MA08', classes: [{ class_id: 'a', class_name: '5º A', percent: 65 }] }],
  }
  const out = attentionByClass(data)
  assert.deepEqual(out.map((e) => e.className), ['5º A', '6º B', '7º C'])
  assert.deepEqual(out[0].critical.map((s) => s.skill_code), ['EF05MA20', 'EF05MA06'])
  assert.equal(out[0].critical[0].percent, 30)
  assert.equal(out[0].hypothesis.length, 1)
  assert.equal(out[2].level, null)
  assert.equal(out[2].critical[0].percent, 40)
  assert.deepEqual(attentionByClass(undefined), [])
})

test('lowEvidence: menos avaliações que o critério no período', () => {
  assert.equal(lowEvidence({ criteria: { min_assessments: 2 }, summary: { assessments: 1 } }), true)
  assert.equal(lowEvidence({ criteria: { min_assessments: 2 }, summary: { assessments: 2 } }), false)
})
