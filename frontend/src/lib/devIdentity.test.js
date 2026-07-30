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
})
