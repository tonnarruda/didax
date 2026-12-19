import assert from 'node:assert/strict'
import { test } from 'node:test'

import { loginErrorMessage } from './loginError.js'

test('login: cada código tem sua mensagem, nunca "sessão expirou"', () => {
  assert.equal(loginErrorMessage({ code: 'unauthenticated', userMessage: 'Sua sessão expirou. Entre novamente.' }), 'Login ou senha incorretos.')
  assert.equal(loginErrorMessage({ code: 'account_disabled' }), 'Sua conta está desativada. Procure a escola.')
  assert.equal(loginErrorMessage({ code: 'school_suspended' }), 'O acesso da sua escola está desativado no momento. Procure a escola.')
  assert.equal(loginErrorMessage({ code: 'guardian_portal_unavailable' }), 'O portal dos responsáveis não está disponível para esta escola. Procure a escola.')
  assert.match(loginErrorMessage({ code: 'rate_limited' }), /Muitas tentativas/)
  assert.equal(loginErrorMessage({ code: 'validation_failed' }), 'Informe o login e a senha.')
  assert.equal(loginErrorMessage({ code: 'offline', userMessage: 'Sem conexão.' }), 'Sem conexão.')
  assert.equal(loginErrorMessage(undefined), 'Não foi possível entrar. Tente novamente.')
})
