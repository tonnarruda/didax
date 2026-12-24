import assert from 'node:assert/strict'
import { test } from 'node:test'

import {
  clearOperator, getOperator, getView, isAdminHost, matches, operatorIsStale, peopleOf, saveOperator, saveView, viewOptions,
} from './adminSession.js'

function fakeStorage() {
  const m = new Map()
  return {
    getItem: (k) => m.get(k) ?? null, setItem: (k, v) => m.set(k, String(v)), removeItem: (k) => m.delete(k), clear: () => m.clear(), size: () => m.size,
  }
}

test('só o endereço do admin é admin', () => {
  assert.equal(isAdminHost('admin.didaxedu.app'), true)
  assert.equal(isAdminHost('Admin.localhost'), true)
  for (const h of ['escola-demo.didaxedu.app', 'didaxedu.app', 'admin.didaxedu.app.evil.com', 'admin-x.didaxedu.app', 'localhost', '']) {
    assert.equal(isAdminHost(h), false, h)
  }
})

test('sessão do operador: vence, renova e some ao sair', () => {
  const st = fakeStorage()
  const now = Date.parse('2026-12-24T12:00:00Z')
  saveOperator({ access_token: 't', expires_at: '2026-12-24T12:30:00Z', operator: { name: 'Ops' } }, now, st)
  assert.equal(getOperator(now, st).operator.name, 'Ops')
  assert.equal(getOperator(now + 31 * 60000, st), null, 'vencida')
  assert.equal(operatorIsStale(getOperator(now, st), now + 4 * 60000), false)
  assert.equal(operatorIsStale(getOperator(now, st), now + 5 * 60000), true)
  clearOperator(st)
  assert.equal(getOperator(now, st), null)
  st.setItem('didax.admin.operador', '{lixo')
  assert.equal(getOperator(now, st), null)
})

test('trocar de pessoa não leva rascunho de uma escola para outra', () => {
  const st = fakeStorage()
  saveOperator({ access_token: 't', expires_at: '2999-01-01T00:00:00Z', operator: {} }, 0, st)
  saveView({ userId: 'u1' }, st)
  st.setItem('didax.assessment.handoff', 'rascunho da escola A')
  saveView({ userId: 'u2' }, st)
  assert.equal(st.getItem('didax.assessment.handoff'), null)
  assert.equal(getView(st).userId, 'u2')
  assert.ok(getOperator(1, st), 'o operador continua dentro')
  saveView(null, st)
  assert.equal(getView(st), null)
})

const users = [
  { name: 'Zuleica', role: 'professor', status: 'active', login: 'z@a.com', classes: [{ name: '9º ano A' }] },
  { name: 'Ângela', role: 'professor', status: 'pending', login: 'angela', classes: [] },
  { name: 'Beto', role: 'professor', status: 'disabled', login: 'b' },
  { name: 'Lia', role: 'aluno', status: 'active', login: 'lia' },
]

test('visões contam só quem dá para abrir', () => {
  const n = Object.fromEntries(viewOptions(users).map((v) => [v.role, v.count]))
  assert.deepEqual(n, { diretor: 0, coordenador: 0, professor: 2, aluno: 1, responsavel: 0 })
})

test('pessoas em ordem, com busca sem acento por nome, login e turma', () => {
  const names = (t) => peopleOf(users, 'professor', t).map((u) => u.name)
  assert.deepEqual(names(''), ['Ângela', 'Zuleica'])
  assert.deepEqual(names('angela'), ['Ângela'])
  assert.deepEqual(names('9º ano'), ['Zuleica'])
  assert.deepEqual(names('beto'), [])
  assert.equal(matches('  ', undefined), true)
})
