import { test } from 'node:test'
import assert from 'node:assert/strict'

import { greetingName, initials, roleLabel } from './session.js'

test('o rodapé do menu mostra o papel em português', () => {
  assert.equal(roleLabel('professor'), 'Professor')
  assert.equal(roleLabel('coordenador'), 'Coordenador')
  assert.equal(roleLabel('diretor'), 'Diretor')
  assert.equal(roleLabel('administrador'), 'Administrador')
  assert.equal(roleLabel('aluno'), 'Aluno')
  assert.equal(roleLabel('responsavel'), 'Responsável')
  assert.equal(roleLabel('outro'), '')
})

test('o avatar usa as iniciais do nome', () => {
  assert.equal(initials('Ana Souza'), 'AS')
  assert.equal(initials('Célia'), 'C')
  assert.equal(initials(''), '')
})

test('o avatar ignora o título do diretório', () => {
  assert.equal(initials('Prof. Ana Silva'), 'AS')
  assert.equal(initials('Profa. Márcia'), 'M')
})

test('a saudação mantém o título e o primeiro nome', () => {
  assert.equal(greetingName('Prof. Ana Silva'), 'Prof. Ana')
  assert.equal(greetingName('Márcia Souza'), 'Márcia')
  assert.equal(greetingName(''), '')
})
