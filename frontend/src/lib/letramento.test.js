import assert from 'node:assert/strict'
import { test } from 'node:test'

import { canAdd, canSave, counter, filterTeachers, showFluencyItem, toggleTeacher } from './letramento.js'

test('toggleTeacher: não passa do limite; desmarcar sempre pode', () => {
  let s = new Set(['a'])
  s = toggleTeacher(s, 'b', true, 2)
  assert.deepEqual([...s], ['a', 'b'])
  s = toggleTeacher(s, 'c', true, 2)
  assert.deepEqual([...s], ['a', 'b'])
  assert.equal(canAdd(s, 2), false)
  s = toggleTeacher(s, 'a', false, 2)
  assert.deepEqual([...s], ['b'])
})

test('canSave: acima do limite só tirando gente, sem trocar', () => {
  const saved = new Set(['a', 'b', 'c'])
  assert.equal(canSave(new Set(['a', 'b']), saved, 1), true) // tirou um, ainda acima
  assert.equal(canSave(new Set(['a', 'd']), saved, 1), false) // trocou
  assert.equal(canSave(new Set(['a']), saved, 1), true)
  assert.equal(canSave(new Set(), new Set(), 0), false) // sem limite não há o que escolher
})

test('counter: texto e tom', () => {
  assert.deepEqual(counter(new Set(['a']), 8), { text: '1 de 8 professores escolhidos', tone: 'ok' })
  assert.equal(counter(new Set(['a']), 1).tone, 'full')
  assert.equal(counter(new Set(['a', 'b']), 1).text, '2 de 1 professor escolhido')
  assert.equal(counter(new Set(['a', 'b']), 1).tone, 'over')
})

test('filterTeachers: sem acento e por e-mail', () => {
  const list = [{ name: 'Márcia', email: 'marcia@x.com' }, { name: 'João', email: 'jp@x.com' }]
  assert.deepEqual(filterTeachers(list, 'marc').map((t) => t.name), ['Márcia'])
  assert.deepEqual(filterTeachers(list, 'jp@').map((t) => t.name), ['João'])
})

test('showFluencyItem: com limite manda a escolha; sem limite, a turma de Português', () => {
  assert.equal(showFluencyItem({ restricted: true, allowed: true }, false), true)
  assert.equal(showFluencyItem({ restricted: true, allowed: false }, true), false)
  assert.equal(showFluencyItem({ restricted: false, allowed: true }, false), false)
  assert.equal(showFluencyItem(null, true), true)
})
