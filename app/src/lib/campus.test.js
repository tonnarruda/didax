import { test } from 'node:test'
import assert from 'node:assert/strict'

import {
  canConsultCampus,
  canManageStudents,
  canOrganize,
  canTakeAttendance,
  canWriteObservation,
  classDetailTabs,
  classStatusLabel,
} from './campus.js'

test('diretor consulta e não monta a escola', () => {
  assert.equal(canOrganize('diretor'), false)
  assert.equal(canManageStudents('diretor'), false)
  assert.equal(canConsultCampus('diretor'), true)
})

test('administração e coordenação montam turmas e alunos', () => {
  assert.equal(canOrganize('administrador'), true)
  assert.equal(canOrganize('coordenador'), true)
  assert.equal(canManageStudents('administrador'), true)
})

test('professor registra frequência e observação', () => {
  assert.equal(canOrganize('professor'), false)
  assert.equal(canTakeAttendance('professor'), true)
  assert.equal(canWriteObservation('professor'), true)
})

test('suporte altera dado da escola', () => {
  assert.equal(canOrganize('diretor', true), true)
  assert.equal(canManageStudents('', true), true)
})

test('rótulo da situação da turma', () => {
  assert.equal(classStatusLabel('ended'), 'Encerrada')
  assert.equal(classStatusLabel('active'), 'Ativa')
})

test('a ficha da turma usa as abas do legado', () => {
  const staff = classDetailTabs('professor', ['gestao']).map((tab) => tab.id)
  assert.deepEqual(staff, ['overview', 'activities', 'resources', 'students', 'grades', 'boletim', 'desempenho', 'ai', 'attendance'])
  const student = classDetailTabs('aluno', ['gestao']).map((tab) => tab.id)
  assert.deepEqual(student, ['overview', 'activities', 'resources', 'grades', 'attendance'])
  const essencial = classDetailTabs('professor', []).map((tab) => tab.id)
  assert.deepEqual(essencial, ['overview', 'activities', 'students', 'grades', 'desempenho', 'ai'])
})
