import assert from 'node:assert/strict'
import { test } from 'node:test'

import { enabledModuleLabels, filterByModule, hasModule, livePlayErrorMessage, modulesStale, MODULES_STALE_MS } from './modules.js'

test('módulos: sessão sem o campo vale todos; [] é só o Essencial', () => {
  assert.equal(hasModule(null, 'fluencia'), true)
  assert.equal(hasModule({ role: 'professor' }, 'fluencia'), true)
  assert.equal(hasModule({ modules: [] }, 'fluencia'), false)
  assert.equal(hasModule({ modules: ['fluencia'] }, 'fluencia'), true)
  assert.equal(hasModule({ modules: ['familia'] }, 'engajamento'), false)
})

test('módulos: o menu esconde só o item do módulo desligado', () => {
  const items = [
    { id: 'planos' },
    { id: 'materiais', module: 'engajamento' },
    { id: 'fluencia', module: 'fluencia' },
  ]
  assert.deepEqual(filterByModule(items, { modules: ['fluencia'] }).map((i) => i.id), ['planos', 'fluencia'])
  assert.deepEqual(filterByModule(items, { modules: [] }).map((i) => i.id), ['planos'])
  assert.deepEqual(filterByModule(items, {}).map((i) => i.id), ['planos', 'materiais', 'fluencia'])
})

test('módulos: lista da escola na ordem fixa', () => {
  assert.deepEqual(enabledModuleLabels({ modules: ['fluencia', 'engajamento'] }).map((m) => m.id), ['engajamento', 'fluencia'])
  assert.deepEqual(enabledModuleLabels({ modules: [] }), [])
})

test('módulos: releitura só depois de 5 minutos', () => {
  assert.equal(modulesStale(0, 1000), true)
  assert.equal(modulesStale(1000, 1000 + MODULES_STALE_MS - 1), false)
  assert.equal(modulesStale(1000, 1000 + MODULES_STALE_MS), true)
})

test('módulos: jogador de escola sem Engajamento recebe texto próprio, sem "sua escola"', () => {
  assert.equal(livePlayErrorMessage({ code: 'module_disabled', userMessage: 'Este recurso não faz parte do plano da sua escola.' }), 'O quiz ao vivo não está disponível para esta escola.')
  assert.equal(livePlayErrorMessage({ code: 'not_found', userMessage: 'Sala não encontrada.' }), 'Sala não encontrada.')
  assert.equal(livePlayErrorMessage(undefined), 'Não foi possível entrar na partida.')
})
