import assert from 'node:assert/strict'
import { test } from 'node:test'

import { groupByGrade, groupState, toggleGroup } from './coordinatorAssignments.js'

const classes = [
  { id: 'b', name: '6º B', grade: '6º ano' },
  { id: 'x', name: 'Reforço', grade: '' },
  { id: 'c', name: '7º A', grade: '7º ano' },
  { id: 'a', name: '6º A', grade: '6º ano' },
]

test('agrupa por série, em ordem, com "sem série" no fim', () => {
  const groups = groupByGrade(classes)
  assert.deepEqual(groups.map((g) => g.label), ['6º ano', '7º ano', 'Sem série'])
  assert.deepEqual(groups[0].classes.map((c) => c.name), ['6º A', '6º B'])
})

test('marca e desmarca a série inteira', () => {
  const [sexto] = groupByGrade(classes)
  let sel = toggleGroup(new Set(['c']), sexto, true)
  assert.deepEqual([...sel].sort(), ['a', 'b', 'c'])
  assert.equal(groupState(sel, sexto), 'all')
  sel = toggleGroup(sel, sexto, false)
  assert.deepEqual([...sel], ['c'])
  assert.equal(groupState(new Set(['a']), sexto), 'some')
  assert.equal(groupState(new Set(), sexto), 'none')
})
