import { test } from 'node:test'
import assert from 'node:assert/strict'
import { canManageGuardians, canSeePrivacy, isAnonymized, portalEmpty } from './guardians.js'

test('admin e coordenação vinculam responsável', () => {
  assert.equal(canManageGuardians('administrador', false), true)
  assert.equal(canManageGuardians('coordenador', false), true)
  assert.equal(canManageGuardians('professor', false), false)
  assert.equal(canManageGuardians('diretor', false), false)
})

test('só a administração vê privacidade', () => {
  assert.equal(canSeePrivacy('administrador', false), true)
  assert.equal(canSeePrivacy('coordenador', false), false)
  assert.equal(canSeePrivacy('professor', true), true)
})

test('portal vazio e aluno anonimizado', () => {
  assert.equal(portalEmpty([]), true)
  assert.equal(portalEmpty([{ student_id: '1' }]), false)
  assert.equal(isAnonymized('Aluno removido 7F3A'), true)
  assert.equal(isAnonymized('Aluno Demo'), false)
})
