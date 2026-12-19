import assert from 'node:assert/strict'
import { test } from 'node:test'

import {
  LOGIN_AFTER_INVITE,
  MIN_PASSWORD_LENGTH,
  parseInviteToken,
  validateNewPassword,
} from './invite.js'

test('parseInviteToken lê o token do fragmento', () => {
  assert.equal(parseInviteToken('#token=abc_DEF-123'), 'abc_DEF-123')
  assert.equal(parseInviteToken('token=xyz'), 'xyz')
  assert.equal(parseInviteToken('#outra=1&token=t1'), 't1')
})

test('parseInviteToken devolve vazio sem token', () => {
  assert.equal(parseInviteToken(''), '')
  assert.equal(parseInviteToken('#'), '')
  assert.equal(parseInviteToken('#token='), '')
  assert.equal(parseInviteToken('#tok=abc'), '')
})

test('validateNewPassword exige mínimo de caracteres', () => {
  assert.equal(MIN_PASSWORD_LENGTH, 8)
  assert.match(validateNewPassword('1234567', '1234567'), /pelo menos 8/)
  assert.equal(validateNewPassword('12345678', '12345678'), '')
})

test('validateNewPassword conta caracteres, não bytes', () => {
  // 8 caracteres acentuados ocupam 16 bytes, mas são 8 caracteres.
  assert.equal(validateNewPassword('ãããããããã', 'ãããããããã'), '')
})

test('validateNewPassword recusa senha só de espaços, vazia e longa demais', () => {
  assert.match(validateNewPassword('        ', '        '), /Informe/)
  assert.match(validateNewPassword('', ''), /Informe/)
  const long = 'ç'.repeat(37) // 74 bytes
  assert.match(validateNewPassword(long, long), /longa/)
})

test('validateNewPassword exige confirmação igual', () => {
  assert.match(validateNewPassword('senhaforte1', 'senhaforte2'), /não são iguais/)
})

test('destino após o convite é o login com aviso', () => {
  assert.equal(LOGIN_AFTER_INVITE, '/login?convite=ok')
})
