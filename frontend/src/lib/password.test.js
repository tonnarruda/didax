import { test } from 'node:test'
import assert from 'node:assert/strict'

import { confirmError, passwordError } from './password.js'

test('tamanho em bytes, como o bcrypt', () => {
  assert.equal(passwordError(''), 'Crie uma senha.')
  assert.match(passwordError('1234567'), /pelo menos 8/)
  assert.equal(passwordError('12345678'), '')
  assert.equal(passwordError('a'.repeat(72)), '')
  assert.equal(passwordError('a'.repeat(73)), 'Senha longa demais.')
  // "ç" tem 2 bytes: 36 deles são 72 bytes; 37 passam do limite
  assert.equal(passwordError('ç'.repeat(36)), '')
  assert.equal(passwordError('ç'.repeat(37)), 'Senha longa demais.')
  // 4 "ç" são 8 bytes: passa, embora tenha 4 caracteres
  assert.equal(passwordError('çççç'), '')
})

test('não pode ser o e-mail', () => {
  assert.match(passwordError('ana@escola.com', ' ANA@escola.com '), /e-mail/)
  assert.equal(passwordError('ana@escola.com.br', 'ana@escola.com'), '')
})

test('confirmação', () => {
  assert.equal(confirmError('abc', ''), 'Repita a senha.')
  assert.equal(confirmError('abc', 'abd'), 'As senhas não são iguais.')
  assert.equal(confirmError('abc', 'abc'), '')
})
