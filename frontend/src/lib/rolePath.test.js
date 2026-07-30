import assert from 'node:assert/strict'
import { describe, it } from 'node:test'

import {
  hrefForRole,
  isCoordinatorPath,
  roleFromPath,
  showApproveAction,
} from './rolePath.js'

describe('isCoordinatorPath', () => {
  it('reconhece index e subrotas', () => {
    assert.equal(isCoordinatorPath('/coordenador'), true)
    assert.equal(isCoordinatorPath('/coordenador/'), true)
    assert.equal(isCoordinatorPath('/coordenador/planos'), true)
    assert.equal(isCoordinatorPath('/coordenador/planos/abc'), true)
  })

  it('rejeita área do professor e prefixos parciais', () => {
    assert.equal(isCoordinatorPath('/'), false)
    assert.equal(isCoordinatorPath('/planos'), false)
    assert.equal(isCoordinatorPath('/coordenadoria'), false)
    assert.equal(isCoordinatorPath('/foo/coordenador'), false)
    assert.equal(isCoordinatorPath(''), false)
  })
})

describe('hrefForRole', () => {
  it('professor mantém path limpo', () => {
    assert.equal(hrefForRole(false, '/planos'), '/planos')
    assert.equal(hrefForRole(false, 'avaliacoes'), '/avaliacoes')
    assert.equal(hrefForRole(false, '/'), '/')
  })

  it('coordenador prefixa /coordenador', () => {
    assert.equal(hrefForRole(true, '/'), '/coordenador')
    assert.equal(hrefForRole(true, '/planos'), '/coordenador/planos')
    assert.equal(hrefForRole(true, 'relatorios'), '/coordenador/relatorios')
    assert.equal(hrefForRole(true, '/avaliacoes/xyz'), '/coordenador/avaliacoes/xyz')
  })
})

describe('roleFromPath', () => {
  it('coordenador é readOnly com basePath', () => {
    const got = roleFromPath('/coordenador/planos')
    assert.equal(got.isCoordinator, true)
    assert.equal(got.readOnly, true)
    assert.equal(got.basePath, '/coordenador')
    assert.equal(got.href('/avaliacoes'), '/coordenador/avaliacoes')
  })

  it('professor não é readOnly', () => {
    const got = roleFromPath('/planos')
    assert.equal(got.isCoordinator, false)
    assert.equal(got.readOnly, false)
    assert.equal(got.basePath, '')
    assert.equal(got.href('/avaliacoes'), '/avaliacoes')
  })
})

describe('showApproveAction', () => {
  it('só coordenador em rascunho', () => {
    assert.equal(showApproveAction(true, 'draft'), true)
    assert.equal(showApproveAction(true, 'published'), false)
    assert.equal(showApproveAction(false, 'draft'), false)
    assert.equal(showApproveAction(false, 'published'), false)
  })
})
