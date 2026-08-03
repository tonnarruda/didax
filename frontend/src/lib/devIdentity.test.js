import assert from 'node:assert/strict'
import { describe, it } from 'node:test'

import { identityHeadersForPath } from './devIdentity.js'

describe('identityHeadersForPath', () => {
  it('área coordenador envia X-Didax-Role coordenador', () => {
    const got = identityHeadersForPath('/coordenador/planos', {})
    assert.equal(got['X-Didax-Role'], 'coordenador')
    assert.equal(got['X-Didax-User'], 'usr_coord')
    assert.equal(got['X-Didax-Tenant'], 'sch_a')
  })

  it('área aluno envia X-Didax-Role aluno', () => {
    const got = identityHeadersForPath('/aluno/turmas', {})
    assert.equal(got['X-Didax-Role'], 'aluno')
    assert.equal(got['X-Didax-User'], 'stu_e582edf5eced3b15')
    assert.equal(got['X-Didax-Name'], 'Ana Beatriz')
    assert.equal(got['X-Didax-Classes'], 'cls_51b630a6ad43a2df')
  })

  it('área professor envia X-Didax-Role professor', () => {
    const got = identityHeadersForPath('/planos', {})
    assert.equal(got['X-Didax-Role'], 'professor')
    assert.equal(got['X-Didax-User'], 'usr_ana')
  })

  it('respeita overrides de env', () => {
    const got = identityHeadersForPath('/coordenador', {
      VITE_DEV_TENANT: 'sch_b',
      VITE_DEV_COORD_USER: 'usr_x',
    })
    assert.equal(got['X-Didax-Tenant'], 'sch_b')
    assert.equal(got['X-Didax-User'], 'usr_x')
    assert.equal(got['X-Didax-Role'], 'coordenador')
  })

  it('respeita overrides de aluno', () => {
    const got = identityHeadersForPath('/aluno', {
      VITE_DEV_STUDENT_USER: 'stu_joao',
      VITE_DEV_STUDENT_NAME: 'João',
      VITE_DEV_STUDENT_CLASSES: 'cls_8b',
    })
    assert.equal(got['X-Didax-User'], 'stu_joao')
    assert.equal(got['X-Didax-Name'], 'João')
    assert.equal(got['X-Didax-Classes'], 'cls_8b')
    assert.equal(got['X-Didax-Role'], 'aluno')
  })
})
