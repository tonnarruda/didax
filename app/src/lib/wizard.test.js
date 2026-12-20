import { test } from 'node:test'
import assert from 'node:assert/strict'

import {
  MAX_WIZARD_FILE_BYTES,
  WIZARD_DURATIONS,
  WIZARD_SCOPES,
  WIZARD_STEPS,
  WIZARD_SUBJECTS,
  wizardCanAdvance,
  wizardExample,
  wizardFileError,
  wizardGenerateBody,
} from './wizard.js'

test('assistente do plano tem briefing, alinhamento e geração', () => {
  assert.deepEqual(WIZARD_STEPS.map((step) => step.label), [
    'Briefing essencial',
    'Alinhamento com Tuco',
    'Geração do plano',
  ])
})

test('briefing só avança com tema, disciplina e série', () => {
  assert.equal(wizardCanAdvance(0, { theme: '', subject: 'Matemática', grade: '5º ano' }), false)
  assert.equal(wizardCanAdvance(0, { theme: 'Frações', subject: 'Matemática', grade: '5º ano' }), true)
})

test('briefing de livro pede o resumo e o arquivo respeita 12 MB', () => {
  assert.equal(wizardCanAdvance(0, { base: 'livro', theme: '', book_summary: '', subject: 'Matemática', grade: '5º ano' }), false)
  assert.equal(wizardCanAdvance(0, { base: 'livro', theme: '', book_summary: 'Capítulo 3', subject: 'Matemática', grade: '5º ano' }), true)
  assert.equal(wizardFileError({ size: MAX_WIZARD_FILE_BYTES + 1 }), 'O arquivo passa de 12 MB.')
  assert.equal(wizardFileError({ size: 1024 }), '')
  assert.deepEqual(WIZARD_SCOPES.map((item) => item.label), ['Aula', 'Bimestre', 'Trimestre', 'Semestre', 'Ano'])
})

test('briefing do assistente cobre as disciplinas e durações do legado', () => {
  assert.ok(WIZARD_SUBJECTS.includes('Educação Física'))
  assert.ok(WIZARD_SUBJECTS.includes('Biologia'))
  assert.deepEqual(WIZARD_DURATIONS, [30, 45, 50, 100, 120, 150])
  assert.equal(wizardExample('Matemática').theme, 'Frações equivalentes')
})

test('geração envia o contrato do assistente', () => {
  assert.deepEqual(
    wizardGenerateBody({
      subject: 'Matemática',
      grade: '5º ano',
      theme: 'Frações',
      duration: 50,
      methodology: 'Aula dialogada',
      answers: ['Identificar meios'],
      learning_objectives: 'Comparar frações',
      class_context: 'Turma com TDAH',
    }),
    {
      subject: 'Matemática',
      grade: '5º ano',
      theme: 'Frações',
      duration: 50,
      methodology: 'Aula dialogada',
      answers: ['Identificar meios', 'Objetivos: Comparar frações', 'Contexto da turma: Turma com TDAH'],
    },
  )
})
