import assert from 'node:assert/strict'
import { test } from 'node:test'

import {
  acceptAllSaebSuggestions, acceptSaebSuggestion, addSaeb, descriptorLabel, dismissSaebSuggestion, groupDescriptors,
  hasSaeb, pendingSaebCount, removeSaeb, saebCycleGrade, saebUnavailableReason,
} from './saeb.js'

test('addSaeb e removeSaeb não mexem na BNCC', () => {
  const item = { skill_codes: ['EF05MA03'], saeb_codes: ['5N1.1'] }
  const added = addSaeb(item, '5N1.9')
  assert.deepEqual(added.saeb_codes, ['5N1.1', '5N1.9'])
  assert.deepEqual(added.skill_codes, ['EF05MA03'])
  assert.equal(addSaeb(added, '5N1.9'), added, 'repetido não muda')
  assert.equal(addSaeb(added, '  '), added, 'vazio não muda')
  assert.deepEqual(removeSaeb(added, '5N1.1').saeb_codes, ['5N1.9'])
})

test('sugestão do Saeb: aceitar, descartar, aceitar todas', () => {
  const item = { saeb_codes: [], suggested_saeb_codes: ['5N1.1', '5N2.1'], suggested_skill_codes: ['EF05MA03'] }
  const one = acceptSaebSuggestion(item, '5N1.1')
  assert.deepEqual(one.saeb_codes, ['5N1.1'])
  assert.deepEqual(one.suggested_saeb_codes, ['5N2.1'])
  assert.deepEqual(one.suggested_skill_codes, ['EF05MA03'], 'sugestão BNCC fica como estava')
  assert.deepEqual(dismissSaebSuggestion(item, '5N2.1').suggested_saeb_codes, ['5N1.1'])
  const all = acceptAllSaebSuggestions(item)
  assert.deepEqual(all.saeb_codes, ['5N1.1', '5N2.1'])
  assert.deepEqual(all.suggested_saeb_codes, [])
  assert.equal(pendingSaebCount([item, one, {}]), 3)
  assert.equal(hasSaeb([item]), false)
  assert.equal(hasSaeb([item, one]), true)
})

test('saebCycleGrade segue a regra do servidor', () => {
  const cases = { '1º ano': 2, '2º ano': 2, '3º ano': 5, '5º ano': 5, '6º ano': 9, '9º ano': 9, '1º ano EM': 0, 'Infantil 5': 0, '': 0, 'Turma Azul': 0 }
  for (const [grade, want] of Object.entries(cases)) assert.equal(saebCycleGrade(grade), want, grade)
})

test('groupDescriptors agrupa por componente e eixo, na ordem da matriz', () => {
  const groups = groupDescriptors([
    { code: '5N1.1', component_name: 'Matemática', knowledge_axis: 'Números' },
    { code: '5A1.1', component_name: 'Matemática', knowledge_axis: 'Álgebra' },
    { code: '5N1.2', component_name: 'Matemática', knowledge_axis: 'Números' },
    { code: '5AR-R1', component_name: 'Arte', knowledge_axis: 'Arte' },
  ])
  assert.deepEqual(groups.map((g) => g.label), ['Matemática · Números', 'Matemática · Álgebra', 'Arte'])
  assert.deepEqual(groups[0].items.map((d) => d.code), ['5N1.1', '5N1.2'])
})

test('descriptorLabel e motivo de indisponibilidade', () => {
  assert.equal(
    descriptorLabel({ code: '5CN-A1', cognitive_axis: 'Reconhecer e identificar (baixa complexidade)', description: 'Matéria' }),
    '5CN-A1 (Reconhecer e identificar) — Matéria',
  )
  assert.match(saebUnavailableReason({ subject: '', grade: '5º ano', count: 0 }), /disciplina e a série/)
  assert.match(saebUnavailableReason({ subject: 'Matemática', grade: '1º ano EM', count: 0 }), /2º, o 5º e o 9º/)
  assert.match(saebUnavailableReason({ subject: 'Ensino Religioso', grade: '5º ano', count: 0 }), /não avalia/)
  assert.equal(saebUnavailableReason({ subject: 'Matemática', grade: '5º ano', count: 10 }), '')
})
