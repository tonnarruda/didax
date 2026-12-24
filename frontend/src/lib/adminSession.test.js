import assert from 'node:assert/strict'
import { test } from 'node:test'

import {
  clearOperator, findSchools, getLastSchool, getOperator, getView, isAdminHost, operatorIsStale, saveLastSchool, saveOperator, saveView, startSchool,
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

test('trocar de visão não leva rascunho de uma escola para outra', () => {
  const st = fakeStorage()
  saveOperator({ access_token: 't', expires_at: '2999-01-01T00:00:00Z', operator: {} }, 0, st)
  saveView({ role: 'professor', schoolId: 's1' }, st)
  st.setItem('didax.assessment.handoff', 'rascunho da escola A')
  saveView({ role: 'aluno', schoolId: 's2' }, st)
  assert.equal(st.getItem('didax.assessment.handoff'), null)
  assert.equal(getView(st).schoolId, 's2')
  assert.ok(getOperator(1, st), 'o operador continua dentro')
  saveView({ role: 'responsavel', schoolId: 's2' }, st)
  assert.equal(getView(st), null, 'papel que o admin não abre')
  saveView(null, st)
  assert.equal(getView(st), null)
})

const schools = [
  { id: 'b', name: 'Escola 10', cnpj: '11.222.333/0001-81', organization_name: 'Grupo Sul' },
  { id: 'a', name: 'Escola 2', organization_name: 'Colégio São João' },
]

test('busca de escola sem acento, por organização e por CNPJ', () => {
  const ids = (t) => findSchools(schools, t).map((s) => s.id)
  assert.deepEqual(ids(''), ['a', 'b'], '2 vem antes de 10')
  assert.deepEqual(ids('sao joao'), ['a'])
  assert.deepEqual(ids('11222333'), ['b'])
  assert.deepEqual(ids('11.222.333'), ['b'])
  assert.deepEqual(ids('escola 2'), ['a'])
  assert.deepEqual(ids('xyz'), [])
})

test('página inicial: última escola, a única, ou nenhuma', () => {
  const st = fakeStorage()
  saveLastSchool('b', st)
  assert.equal(startSchool(schools, getLastSchool(st)).id, 'b')
  assert.equal(startSchool(schools, 'apagada'), null)
  assert.equal(startSchool([schools[1]], '').id, 'a')
  assert.equal(startSchool([], ''), null)
})
