import assert from 'node:assert/strict'
import { describe, it } from 'node:test'

import { ownAttendance } from './classGroups.js'

describe('ownAttendance', () => {
  it('conta só as marcações do aluno', () => {
    const r = ownAttendance([
      { marks: [{ student_id: 'a', present: true }] },
      { marks: [{ student_id: 'a', present: false }] },
      { marks: [{ student_id: 'b', present: true }] },
      { marks: [{ student_id: 'a', present: true }] },
    ], 'a')
    assert.deepEqual(r, { present: 2, total: 3, percent: 66.7 })
    assert.equal(ownAttendance([], 'a').percent, null)
  })
})
