import { test } from 'node:test'
import assert from 'node:assert/strict'

import { menuFor } from './nav.js'

test('professor não vê cadastro da escola nem crédito', () => {
  const items = menuFor({ role: 'professor', modules: ['gestao', 'fluencia'] })
  assert.equal(items.some((item) => item.id === 'alunos'), false)
  assert.equal(items.some((item) => item.id === 'creditos'), false)
  assert.equal(items.some((item) => item.id === 'inicio'), true)
})

test('coordenador vê alunos e professores', () => {
  const items = menuFor({ role: 'coordenador', modules: [] })
  assert.equal(items.some((item) => item.id === 'alunos'), true)
  assert.equal(items.some((item) => item.id === 'professores'), true)
})

test('módulo desligado some do menu', () => {
  const items = menuFor({ role: 'professor', modules: [] })
  assert.equal(items.some((item) => item.id === 'materiais'), false)
  assert.equal(items.some((item) => item.id === 'letramento'), false)
})

test('diretor só vê consulta', () => {
  const items = menuFor({ role: 'diretor', modules: ['gestao'] })
  assert.equal(items.some((item) => item.id === 'banco'), false)
  assert.equal(items.some((item) => item.id === 'turmas'), true)
})

test('administrador vê alunos e professores', () => {
  const items = menuFor({ role: 'administrador', modules: [] })
  assert.equal(items.some((item) => item.id === 'alunos'), true)
  assert.equal(items[0].id, 'inicio')
})
