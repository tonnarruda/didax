import assert from 'node:assert/strict'
import { test } from 'node:test'

import { Feature, filterByModule, hasFeature, hasModule, interventionsOn, LETRAMENTO, letramentoOn, livePlayErrorMessage, Module, modulesStale, MODULES_STALE_MS } from './modules.js'

const CORE = ['planejamento', 'avaliacoes', 'correcao', 'paineis']

test('recursos: sessão sem o campo vale todos; lista vale só ela (DIDAX-COM-004)', () => {
  assert.equal(hasModule(null, Module.redacaoEnem), true)
  assert.equal(hasModule({ role: 'professor' }, Module.materiais), true)
  assert.equal(hasModule({ modules: ['redacao_enem'] }, Module.redacaoEnem), true)
  assert.equal(hasModule({ modules: ['redacao_enem'] }, Module.planejamento), false)
  assert.equal(hasModule({ modules: ['redacao_enem'] }, LETRAMENTO), true)
  assert.equal(hasModule({ modules: CORE }, LETRAMENTO), false)
})

test('recursos: sessão gravada antes da troca lê os módulos antigos como recursos', () => {
  // [] era "só o Core".
  assert.equal(hasModule({ modules: [] }, Module.planejamento), true)
  assert.equal(hasModule({ modules: [] }, Module.materiais), false)
  for (const old of ['gestao', 'engajamento', 'familia', 'vida_escolar']) {
    assert.equal(hasModule({ modules: [old] }, Module.diagnostico), true)
    assert.equal(hasModule({ modules: [old] }, Module.correcao), true)
    assert.equal(hasModule({ modules: [old] }, Module.redacaoEnem), false)
  }
  assert.equal(hasModule({ modules: ['fluencia'] }, Module.producaoTextual), true)
  assert.equal(hasModule({ modules: ['fluencia'] }, Module.materiais), false)
})

test('recursos: o menu esconde só o item do recurso desligado', () => {
  const items = [
    { id: 'turmas' },
    { id: 'planos', module: Module.planejamento },
    { id: 'materiais', module: Module.materiais },
    { id: 'letramento', module: LETRAMENTO },
  ]
  // Plano avulso: só Redação ENEM.
  assert.deepEqual(filterByModule(items, { modules: ['redacao_enem'] }).map((i) => i.id), ['turmas', 'letramento'])
  assert.deepEqual(filterByModule(items, { modules: CORE }).map((i) => i.id), ['turmas', 'planos'])
  assert.deepEqual(filterByModule(items, {}).map((i) => i.id), ['turmas', 'planos', 'materiais', 'letramento'])
})

test('recursos: releitura só depois de 5 minutos', () => {
  assert.equal(modulesStale(0, 1000), true)
  assert.equal(modulesStale(1000, 1000 + MODULES_STALE_MS - 1), false)
  assert.equal(modulesStale(1000, 1000 + MODULES_STALE_MS), true)
})

test('recursos: jogador de escola sem Quiz ao vivo recebe texto próprio, sem "sua escola"', () => {
  assert.equal(livePlayErrorMessage({ code: 'module_disabled', userMessage: 'Este recurso não faz parte do plano da sua escola.' }), 'O quiz ao vivo não está disponível para esta escola.')
  assert.equal(livePlayErrorMessage({ code: 'not_found', userMessage: 'Sala não encontrada.' }), 'Sala não encontrada.')
  assert.equal(livePlayErrorMessage(undefined), 'Não foi possível entrar na partida.')
})

test('hasFeature: só com a flag na sessão; sem o campo, desligada (SPEC-023 D-07)', () => {
  assert.equal(hasFeature({ features: ['literacy_writing'] }, Feature.literacyWriting), true)
  assert.equal(hasFeature({ features: [] }, Feature.literacyWriting), false)
  assert.equal(hasFeature({ modules: ['redacao_enem'] }, Feature.literacyWriting), false)
  assert.equal(hasFeature(null, Feature.literacyWriting), false)
})

test('letramento: qualquer parte com a flag da escola liga; sem a flag, não (D-07)', () => {
  const flag = [Feature.literacyWriting]
  assert.equal(letramentoOn({ modules: ['producao_textual'], features: flag }), true)
  assert.equal(letramentoOn({ modules: ['redacao_enem'], features: [] }), false)
  assert.equal(letramentoOn({ modules: ['redacao_enem'] }), false)
  assert.equal(letramentoOn({ modules: CORE, features: flag }), false)
})

test('intervenções: o recurso ou o Letramento com flag', () => {
  const flag = [Feature.literacyWriting]
  assert.equal(interventionsOn({ modules: ['intervencoes'] }), true)
  assert.equal(interventionsOn({ modules: ['diagnostico'] }), false)
  assert.equal(interventionsOn({ modules: ['producao_textual'], features: flag }), true)
  assert.equal(interventionsOn({ modules: ['producao_textual'], features: [] }), false)
  const items = [{ id: 'turmas' }, { id: 'intervencoes', when: interventionsOn }]
  assert.deepEqual(filterByModule(items, { modules: ['redacao_enem'], features: [] }).map((i) => i.id), ['turmas'])
  assert.deepEqual(filterByModule(items, { modules: ['redacao_enem'], features: flag }).map((i) => i.id), ['turmas', 'intervencoes'])
})
