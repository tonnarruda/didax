import assert from 'node:assert/strict'
import { test } from 'node:test'

import { Feature, filterByModule, hasFeature, hasModule, interventionsOn, letramentoOn, livePlayErrorMessage, modulesStale, MODULES_STALE_MS } from './modules.js'

test('módulos: sessão sem o campo vale todos; [] é só o Essencial', () => {
  assert.equal(hasModule(null, 'fluencia'), true)
  assert.equal(hasModule({ role: 'professor' }, 'fluencia'), true)
  assert.equal(hasModule({ modules: [] }, 'fluencia'), false)
  assert.equal(hasModule({ modules: ['fluencia'] }, 'fluencia'), true)
  assert.equal(hasModule({ modules: ['fluencia'] }, ['gestao', 'fluencia']), true)
  assert.equal(hasModule({ modules: ['gestao'] }, 'fluencia'), false)
  assert.equal(hasModule({ modules: ['fluencia'] }, 'gestao'), false)
})

test('módulos: sessão gravada antes da unificação lê os nomes antigos como o Gestão', () => {
  for (const old of ['engajamento', 'familia', 'vida_escolar']) {
    assert.equal(hasModule({ modules: [old] }, 'gestao'), true)
    assert.equal(hasModule({ modules: [old] }, 'fluencia'), false)
  }
})

test('módulos: o menu esconde só o item do módulo desligado', () => {
  const items = [
    { id: 'planos' },
    { id: 'materiais', module: 'gestao' },
    { id: 'fluencia', module: 'fluencia' },
  ]
  assert.deepEqual(filterByModule(items, { modules: ['fluencia'] }).map((i) => i.id), ['planos', 'fluencia'])
  assert.deepEqual(filterByModule(items, { modules: [] }).map((i) => i.id), ['planos'])
  assert.deepEqual(filterByModule(items, {}).map((i) => i.id), ['planos', 'materiais', 'fluencia'])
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

test('hasFeature: só com a flag na sessão; sem o campo, desligada (SPEC-023 D-07)', () => {
  assert.equal(hasFeature({ features: ['literacy_writing'] }, Feature.literacyWriting), true)
  assert.equal(hasFeature({ features: [] }, Feature.literacyWriting), false)
  assert.equal(hasFeature({ modules: ['fluencia'] }, Feature.literacyWriting), false)
  assert.equal(hasFeature(null, Feature.literacyWriting), false)
})

test('letramento: módulo sem a flag da escola não vale (D-07)', () => {
  const flag = [Feature.literacyWriting]
  assert.equal(letramentoOn({ modules: ['fluencia'], features: flag }), true)
  assert.equal(letramentoOn({ modules: ['fluencia'], features: [] }), false)
  assert.equal(letramentoOn({ modules: ['fluencia'] }), false)
  assert.equal(letramentoOn({ modules: ['gestao'], features: flag }), false)
})

test('intervenções: Gestão ou Letramento com flag; só o módulo fluencia esconde', () => {
  const flag = [Feature.literacyWriting]
  assert.equal(interventionsOn({ modules: ['gestao'] }), true)
  assert.equal(interventionsOn({ modules: ['fluencia'], features: flag }), true)
  assert.equal(interventionsOn({ modules: ['fluencia'], features: [] }), false)
  assert.equal(interventionsOn({ modules: [] }), false)
  const items = [{ id: 'planos' }, { id: 'intervencoes', when: interventionsOn }]
  assert.deepEqual(filterByModule(items, { modules: ['fluencia'], features: [] }).map((i) => i.id), ['planos'])
  assert.deepEqual(filterByModule(items, { modules: ['fluencia'], features: flag }).map((i) => i.id), ['planos', 'intervencoes'])
})
