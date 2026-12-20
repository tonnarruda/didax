import { test } from 'node:test'
import assert from 'node:assert/strict'

import {
  INVALID_INVITE_MESSAGE,
  LOGIN_AFTER_INVITE,
  MIN_PASSWORD_LENGTH,
  parseInviteToken,
  validateNewPassword,
} from './invite.js'

test('lê o token do fragmento e ignora o resto', () => {
  assert.equal(parseInviteToken('#token=abc123'), 'abc123')
  assert.equal(parseInviteToken('token=abc123'), 'abc123')
  assert.equal(parseInviteToken('#outro=1'), '')
  assert.equal(parseInviteToken(''), '')
})

test('valida a senha nova', () => {
  assert.equal(validateNewPassword('', ''), 'Informe uma senha.')
  assert.equal(validateNewPassword('1234567', '1234567'), `A senha precisa ter pelo menos ${MIN_PASSWORD_LENGTH} caracteres.`)
  assert.equal(validateNewPassword('senha-ok', 'outra'), 'As senhas não são iguais.')
  assert.equal(validateNewPassword('senha-ok', 'senha-ok'), '')
})

test('mensagem única para convite inválido', () => {
  assert.match(INVALID_INVITE_MESSAGE, /inválido/)
})

test('depois do aceite o convidado volta ao login da escola', () => {
  assert.equal(LOGIN_AFTER_INVITE, '/?convite=ok')
})
