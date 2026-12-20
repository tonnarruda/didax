import { test } from 'node:test'
import assert from 'node:assert/strict'

import { loginErrorMessage, sessionDropNotice } from './loginError.js'

test('traduz o código da API para a tela de login', () => {
  assert.equal(loginErrorMessage({ code: 'unauthenticated' }), 'Login ou senha incorretos.')
  assert.equal(loginErrorMessage({ code: 'account_disabled' }), 'Sua conta está desativada. Procure a escola.')
  assert.equal(loginErrorMessage({ code: 'school_suspended' }), 'O acesso da sua escola está desativado no momento. Procure a escola.')
  assert.equal(loginErrorMessage({ code: 'validation_failed' }), 'Informe o login e a senha.')
  assert.equal(loginErrorMessage({}), 'Não foi possível entrar. Tente novamente.')
})

test('mantém o motivo da sessão derrubada quando a consulta seguinte vem 401', () => {
  const suspended = { status: 403, code: 'school_suspended' }
  assert.equal(
    sessionDropNotice(suspended, ''),
    'O acesso da sua escola está desativado no momento. Procure a escola.',
  )
  assert.equal(
    sessionDropNotice({ status: 401, code: 'unauthenticated' }, 'O acesso da sua escola está desativado no momento. Procure a escola.'),
    'O acesso da sua escola está desativado no momento. Procure a escola.',
  )
  assert.equal(sessionDropNotice({ status: 401, code: 'unauthenticated' }, ''), '')
})
