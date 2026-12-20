import { test } from 'node:test'
import assert from 'node:assert/strict'

import {
  canGradeCorrections,
  canSeeCorrectionQueue,
  canSeeOwnGrades,
  correctionDetailTabs,
  correctionStatusLabel,
  scanReasonLabel,
} from './corrections.js'

test('professor corrige; coordenação vê a fila; aluno vê as próprias notas', () => {
  assert.equal(canGradeCorrections('professor'), true)
  assert.equal(canSeeCorrectionQueue('coordenador'), true)
  assert.equal(canGradeCorrections('diretor'), false)
  assert.equal(canSeeOwnGrades('aluno'), true)
  assert.equal(canSeeOwnGrades('professor'), false)
})

test('rótulos de correção e de folha', () => {
  assert.equal(correctionStatusLabel('pending'), 'Pendente')
  assert.equal(correctionStatusLabel('graded'), 'Corrigida')
  assert.equal(scanReasonLabel('illegible'), 'Página ilegível')
  assert.equal(scanReasonLabel('unidentified'), 'Aluno não identificado')
  assert.equal(scanReasonLabel('duplicate'), 'Folha duplicada')
})

test('a correção da turma usa as abas do legado', () => {
  assert.deepEqual(correctionDetailTabs(true).map((tab) => tab.id), ['alunos', 'discursivas', 'folhas'])
  assert.deepEqual(correctionDetailTabs(false).map((tab) => tab.id), ['alunos', 'discursivas'])
})
