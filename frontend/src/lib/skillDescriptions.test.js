import assert from 'node:assert/strict'
import { test } from 'node:test'

import { createSkillDescriber, skillTitle } from './skillDescriptions.js'

const catalog = { EF05MA03: 'Identificar frações.', EF05MA04: 'Frações equivalentes.' }

test('junta os pedidos do mesmo instante numa chamada e guarda em cache', async () => {
  const calls = []
  const describe = createSkillDescriber(async (codes) => {
    calls.push(codes)
    return { items: codes.filter((c) => catalog[c]).map((code) => ({ code, description: catalog[code] })) }
  })
  const [a, b] = await Promise.all([describe(['EF05MA03']), describe(['EF05MA04', 'EF99XX99', 'EF05MA03'])])
  assert.equal(calls.length, 1, 'uma chamada só para os dois cartões')
  assert.deepEqual(calls[0].sort(), ['EF05MA03', 'EF05MA04', 'EF99XX99'])
  assert.deepEqual(a, { EF05MA03: 'Identificar frações.' })
  assert.deepEqual(b, { EF05MA04: 'Frações equivalentes.', EF05MA03: 'Identificar frações.' })
  await describe(['EF05MA03', 'EF99XX99'])
  assert.equal(calls.length, 1, 'o que já veio (inclusive o inexistente) não é pedido de novo')
})

test('respeita o limite de códigos por chamada', async () => {
  const calls = []
  const describe = createSkillDescriber(async (codes) => { calls.push(codes.length); return { items: [] } }, { batchSize: 2 })
  await describe(['A', 'B', 'C'])
  assert.deepEqual(calls, [2, 1])
})

test('falha na API não quebra: o chip fica só com o código', async () => {
  const describe = createSkillDescriber(async () => { throw new Error('rede') })
  assert.deepEqual(await describe(['EF05MA03']), {})
})

test('texto do tooltip', () => {
  assert.equal(skillTitle('EF05MA03', catalog), 'EF05MA03: Identificar frações.')
  assert.equal(skillTitle('EF99XX99', catalog), 'Habilidade BNCC EF99XX99')
})
