import assert from 'node:assert/strict'
import { test } from 'node:test'

import { attentionByClass, classRows, levelInfo, lowEvidence, ofTotal, score } from './management.js'

test('rótulos', () => {
  assert.equal(levelInfo('alto').label, 'Risco alto')
  assert.equal(levelInfo('moderado').tone, 'warn')
  assert.equal(ofTotal(1, 1, 'turma', 'turmas'), '1 de 1 turma')
  assert.equal(ofTotal(3, 5, 'turma', 'turmas'), '3 de 5 turmas')
})

test('números pt-BR', () => {
  assert.equal(score(5.4166), '5,4')
  assert.equal(score(10), '10,0')
  assert.equal(score(null), '—')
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

test('classRows: um motivo por turma, e quem só tem aluno esperando também entra', () => {
  const data = {
    risks: [{ class_id: 'a', class_name: '6º A', level: 'alto', signals: [{ kind: 'atencao', text: '2 de 6 alunos.', caveat: 'Amostra pequena.' }, { kind: 'queda', text: 'x' }] }],
    critical_skills: [{ skill_code: 'S1', classes: [{ class_id: 'b', class_name: '7º B' }] }],
    hypothesis_skills: [{ skill_code: 'S2', classes: [{ class_id: 'c', class_name: '8º C' }] }],
  }
  const rows = classRows(data, [{ class_id: 'a', class_name: '6º A', students: 1 }, { class_id: 'd', class_name: '9º D', students: 2 }])
  assert.deepEqual(rows.map((r) => [r.className, r.reason, r.note]), [
    ['6º A', '2 de 6 alunos.', '1 aluno sem intervenção · mais 1 alerta · amostra pequena'],
    ['7º B', '1 habilidade em dificuldade.', ''],
    ['8º C', '1 habilidade em hipótese: pode ser dificuldade, falta confirmar.', ''],
    ['9º D', '2 alunos com dificuldade sem intervenção.', ''],
  ])
  assert.deepEqual(classRows(null), [])
})
