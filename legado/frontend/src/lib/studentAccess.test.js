import assert from 'node:assert/strict'
import { test } from 'node:test'

import { accessInfo, inviteMessage, invitesCSV, invitesText } from './studentAccess.js'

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

test('invitesCSV: cabeçalho, uma linha por aluno, aspas quando precisa', () => {
  const csv = invitesCSV([
    { name: 'Caio; Reis', login: 'caio.reis', link: 'https://x/convite#token=a', expires_at: '2026-12-07T15:00:00Z' },
    { name: 'Duda', login: 'duda@familia.com', link: 'https://x/convite#token=b', expires_at: '2026-12-07T15:00:00Z' },
  ])
  const lines = csv.replace('﻿', '').split('\r\n')
  assert.equal(lines.length, 3)
  assert.equal(lines[0], 'Aluno;Usuário;Link para criar a senha;Vale até')
  assert.equal(lines[1], '"Caio; Reis";caio.reis;https://x/convite#token=a;07/12/2026')
})

test('invitesText junta as mensagens', () => {
  const text = invitesText([
    { name: 'A', login: 'a', link: 'L1', expires_at: '' },
    { name: 'B', login: 'b', link: 'L2', expires_at: '' },
  ])
  assert.equal(text.split('\n\n').length, 2)
})
