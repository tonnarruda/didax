import assert from 'node:assert/strict'
import { describe, it } from 'node:test'

import { distinctMessages, importInBatches } from './scanBatches.js'

const files = (n) => Array.from({ length: n }, (_, i) => ({ name: `scan-${i}.jpg` }))
const nameOf = (f) => f.name
const okBatch = async (batch) => ({ items: batch.map((f) => ({ id: f.name })), errors: [] })

describe('importInBatches', () => {
  it('junta itens e corrige o índice dos erros para a lista original', async () => {
    const send = async (batch) => ({
      items: batch.slice(1).map((f) => ({ id: f.name })),
      errors: [{ index: 0, filename: batch[0].name, message: 'ilegível' }],
    })
    const result = await importInBatches(files(25), send, 10, nameOf)
    assert.equal(result.items.length, 22)
    assert.deepEqual(result.errors.map((e) => e.index), [0, 10, 20])
  })

  it('mantém o lote já importado quando o 2º lote falha', async () => {
    let call = 0
    const send = async (batch) => {
      call += 1
      if (call === 2) throw Object.assign(new Error('HTTP 429'), { userMessage: 'Cota excedida' })
      return okBatch(batch)
    }
    const result = await importInBatches(files(25), send, 10, nameOf)
    assert.equal(call, 2, 'não tenta o 3º lote depois da falha')
    assert.equal(result.items.length, 10)
    assert.equal(result.errors.length, 15)
    assert.deepEqual(result.errors[0], { index: 10, filename: 'scan-10.jpg', message: 'Cota excedida' })
    assert.equal(result.errors.at(-1).index, 24)
  })

  it('propaga a falha do 1º lote, sem nada importado', async () => {
    const err = new Error('falha de rede')
    await assert.rejects(importInBatches(files(15), async () => { throw err }, 10, nameOf), err)
  })

  it('propaga o cancelamento mesmo com progresso', async () => {
    let call = 0
    const abort = Object.assign(new Error('aborted'), { name: 'AbortError' })
    const send = async (batch) => {
      call += 1
      if (call === 2) throw abort
      return okBatch(batch)
    }
    await assert.rejects(importInBatches(files(15), send, 10, nameOf), abort)
  })
})

describe('distinctMessages', () => {
  it('remove mensagens repetidas e vazias', () => {
    assert.deepEqual(
      distinctMessages([{ message: 'a' }, { message: 'a' }, { message: '' }, { message: 'b' }]),
      ['a', 'b'],
    )
  })
})
