import assert from 'node:assert/strict'
import { describe, it } from 'node:test'

import { filterOptions } from './filterOptions.js'

describe('filterOptions', () => {
  it('soma aos padrões os valores dos dados, sem repetir nem diferenciar maiúsculas', () => {
    const got = filterOptions(['Matemática', 'História'], ['matemática', 'Matematica', ' Robótica ', '', null, 'Robótica'])
    assert.deepEqual(got.map((o) => o.value), ['Matemática', 'História', 'Matematica', 'Robótica'])
  })
  it('sem dados, só os padrões', () => {
    assert.deepEqual(filterOptions(['5º ano'], undefined), [{ value: '5º ano', label: '5º ano' }])
  })
})
