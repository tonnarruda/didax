import assert from 'node:assert/strict'
import { test } from 'node:test'

import { editingAfterRemove, editingAfterRestore, promptSnippet, removeAt, removedLabel, undoLast } from './undoRemove.js'

const q = ['q1', 'q2', 'q3', 'q4', 'q5']

test('remover tira o item e guarda de onde saiu', () => {
  const { items, removed } = removeAt(q, 2)
  assert.deepEqual(items, ['q1', 'q2', 'q4', 'q5'])
  assert.deepEqual(removed, { item: 'q3', index: 2 })
  assert.equal(removeAt(q, 9).removed, null)
})

test('desfazer devolve na posição original', () => {
  const { items, removed } = removeAt(q, 1)
  const back = undoLast(items, [removed])
  assert.deepEqual(back.items, q)
  assert.deepEqual(back.stack, [])
})

test('várias remoções seguidas voltam na ordem inversa, cada uma no lugar', () => {
  let items = q
  const stack = []
  for (const i of [0, 2, 0]) {
    const r = removeAt(items, i)
    items = r.items
    stack.push(r.removed)
  }
  assert.deepEqual(items, ['q3', 'q5'])
  let state = { items, stack }
  state = undoLast(state.items, state.stack)
  assert.deepEqual(state.items, ['q2', 'q3', 'q5'])
  state = undoLast(state.items, state.stack)
  assert.deepEqual(state.items, ['q2', 'q3', 'q4', 'q5'])
  state = undoLast(state.items, state.stack)
  assert.deepEqual(state.items, q)
  assert.equal(state.stack.length, 0)
})

test('posição além do fim vai para o fim (lista mudou no meio)', () => {
  const back = undoLast(['a'], [{ item: 'x', index: 5 }])
  assert.deepEqual(back.items, ['a', 'x'])
  assert.equal(back.restored.index, 1)
})

test('a questão em edição acompanha a remoção e a volta', () => {
  assert.equal(editingAfterRemove(3, 1), 2)
  assert.equal(editingAfterRemove(1, 1), null)
  assert.equal(editingAfterRemove(0, 2), 0)
  assert.equal(editingAfterRemove(null, 0), null)
  assert.equal(editingAfterRestore(2, 1), 3)
  assert.equal(editingAfterRestore(0, 1), 0)
})

test('falsificação: desfazer com a pilha vazia não muda nada', () => {
  const back = undoLast(q, [])
  assert.equal(back.items, q)
  assert.equal(back.restored, null)
})

test('o aviso diz qual questão saiu pelo enunciado, não pelo número', () => {
  const a = { item: { prompt: 'Em um debate regrado, a moderação organiza as falas' }, index: 0 }
  const b = { item: { prompt: 'Um jornal publica uma notícia' }, index: 0 }
  assert.deepEqual(removedLabel([a]), { title: 'Questão removida', detail: '“Em um debate regrado, a moderação organiza as falas”' })
  assert.deepEqual(removedLabel([a, b]), { title: '2 questões removidas', detail: 'Última: “Um jornal publica uma notícia”' })
  assert.deepEqual(removedLabel([]), { title: '', detail: '' })
})

test('trecho limpa formatação e corta enunciado longo', () => {
  assert.equal(promptSnippet('  **Leia**   o\ntexto  '), 'Leia o texto')
  assert.equal(promptSnippet('a'.repeat(80)), `${'a'.repeat(60)}…`)
  assert.equal(promptSnippet(''), '')
})

test('falsificação: sem enunciado, cai no número da questão', () => {
  assert.deepEqual(removedLabel([{ item: { prompt: '' }, index: 4 }]), { title: 'Questão removida', detail: 'Questão 5' })
})
