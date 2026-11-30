import assert from 'node:assert/strict'
import { test } from 'node:test'

import { accessInfo, inviteMessage } from './studentAccess.js'

test('accessInfo: selo e ação por situação', () => {
  assert.deepEqual(accessInfo('none'), { label: 'Sem acesso', tone: 'warn', action: 'Criar acesso' })
  assert.equal(accessInfo('pending').action, 'Gerar novo link')
  assert.equal(accessInfo('active').label, null)
  assert.equal(accessInfo('active').action, 'Redefinir senha')
  assert.equal(accessInfo('disabled').action, null)
  assert.equal(accessInfo(undefined).action, null)
})

test('inviteMessage traz nome, usuário, validade e link', () => {
  const msg = inviteMessage({
    name: 'Pedro Alves', login: 'pedro.alves',
    link: 'https://app.didax.com.br/convite#token=abc', expires_at: '2026-12-07T15:00:00Z',
  })
  assert.match(msg, /Pedro Alves/)
  assert.match(msg, /Usuário: pedro\.alves/)
  assert.match(msg, /vale até 07\/12\/2026/)
  assert.ok(msg.endsWith('https://app.didax.com.br/convite#token=abc'))
})
