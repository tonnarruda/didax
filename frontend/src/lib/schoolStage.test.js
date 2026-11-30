import assert from 'node:assert/strict'
import { test } from 'node:test'

import { gradesForStage, stageOfGrade, stagesFor } from './schoolStage.js'

test('stageOfGrade: Infantil, Fundamental e Médio pelo nome da série', () => {
  for (const g of ['Infantil 5', 'Infantil V', 'Pré II', 'Maternal I', 'Berçário']) assert.equal(stageOfGrade(g), 'EI', g)
  for (const g of ['1º ano', '5º ano', '9º ano']) assert.equal(stageOfGrade(g), 'EF', g)
  for (const g of ['1º ano EM', '2ª série Ensino Médio']) assert.equal(stageOfGrade(g), 'EM', g)
  assert.equal(stageOfGrade('Turma Azul'), '')
  assert.equal(stageOfGrade(''), '')
})

test('gradesForStage: só as séries da etapa; série sem etapa aparece em todas', () => {
  const grades = ['Infantil 5', '5º ano', '1º ano EM', 'Turma Azul']
  assert.deepEqual(gradesForStage('EI', grades), ['Infantil 5', 'Turma Azul'])
  assert.deepEqual(gradesForStage('EF', grades), ['5º ano', 'Turma Azul'])
  assert.deepEqual(gradesForStage('EM', grades), ['1º ano EM', 'Turma Azul'])
})

test('stagesFor: só as etapas das turmas do professor; sem pista, todas', () => {
  assert.deepEqual(stagesFor(['Infantil 5']).map((s) => s.value), ['EI'])
  assert.deepEqual(stagesFor(['Infantil 5', '3º ano']).map((s) => s.value), ['EI', 'EF'])
  assert.deepEqual(stagesFor(['Turma Azul']).map((s) => s.value), ['EI', 'EF', 'EM'])
})
