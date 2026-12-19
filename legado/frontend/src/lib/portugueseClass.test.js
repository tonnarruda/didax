import assert from 'node:assert/strict'
import { describe, it } from 'node:test'

import { hasPortugueseClass, isPortugueseSubject } from './portugueseClass.js'

describe('isPortugueseSubject', () => {
  it('reconhece as grafias de Português', () => {
    for (const s of ['Português', 'portugues', 'PORTUGUÊS', 'Língua Portuguesa', ' Português ']) {
      assert.equal(isPortugueseSubject(s), true, s)
    }
  })

  it('recusa outras disciplinas e vazio', () => {
    for (const s of ['Matemática', 'História', 'Inglês', '', null, undefined]) {
      assert.equal(isPortugueseSubject(s), false, String(s))
    }
  })
})

describe('hasPortugueseClass', () => {
  it('libera com ao menos uma turma de Português', () => {
    assert.equal(hasPortugueseClass([{ subject: 'Matemática' }, { subject: 'Português' }]), true)
  })

  it('bloqueia sem turma de Português, sem turmas ou sem resposta (falsificação)', () => {
    assert.equal(hasPortugueseClass([{ subject: 'História' }, { subject: 'Ciências' }]), false)
    assert.equal(hasPortugueseClass([]), false)
    assert.equal(hasPortugueseClass(null), false)
  })
})
