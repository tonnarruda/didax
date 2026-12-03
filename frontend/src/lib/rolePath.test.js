import assert from 'node:assert/strict'
import { describe, it } from 'node:test'

import {
  areaFromPath,
  hrefForRole,
  isCoordinatorPath,
  isStudentPath,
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

describe('isStudentPath', () => {
  it('reconhece index e subrotas', () => {
    assert.equal(isStudentPath('/aluno'), true)
    assert.equal(isStudentPath('/aluno/'), true)
    assert.equal(isStudentPath('/aluno/turmas'), true)
  })

  it('rejeita outras áreas', () => {
    assert.equal(isStudentPath('/'), false)
    assert.equal(isStudentPath('/coordenador'), false)
    assert.equal(isStudentPath('/alunos'), false)
  })
})

describe('hrefForRole', () => {
  it('professor mantém path limpo', () => {
    assert.equal(hrefForRole(false, '/planos'), '/planos')
    assert.equal(hrefForRole('professor', 'avaliacoes'), '/avaliacoes')
    assert.equal(hrefForRole(false, '/'), '/')
  })

  it('coordenador prefixa /coordenador', () => {
    assert.equal(hrefForRole(true, '/'), '/coordenador')
    assert.equal(hrefForRole('coordenador', '/planos'), '/coordenador/planos')
    assert.equal(hrefForRole(true, 'relatorios'), '/coordenador/relatorios')
  })

  it('aluno prefixa /aluno', () => {
    assert.equal(hrefForRole('aluno', '/'), '/aluno')
    assert.equal(hrefForRole('aluno', '/turmas'), '/aluno/turmas')
    assert.equal(hrefForRole('aluno', 'avaliacoes'), '/aluno/avaliacoes')
  })
})

describe('roleFromPath', () => {
  it('coordenador é readOnly com basePath', () => {
    const got = roleFromPath('/coordenador/planos')
    assert.equal(got.area, 'coordenador')
    assert.equal(got.isCoordinator, true)
    assert.equal(got.isStudent, false)
    assert.equal(got.readOnly, true)
    assert.equal(got.basePath, '/coordenador')
    assert.equal(got.href('/avaliacoes'), '/coordenador/avaliacoes')
  })

  it('aluno é readOnly com basePath', () => {
    const got = roleFromPath('/aluno/turmas')
    assert.equal(got.area, 'aluno')
    assert.equal(got.isStudent, true)
    assert.equal(got.isCoordinator, false)
    assert.equal(got.readOnly, true)
    assert.equal(got.basePath, '/aluno')
    assert.equal(got.href('/avaliacoes'), '/aluno/avaliacoes')
  })

  it('professor não é readOnly', () => {
    const got = roleFromPath('/planos')
    assert.equal(got.area, 'professor')
    assert.equal(got.isCoordinator, false)
    assert.equal(got.isStudent, false)
    assert.equal(got.readOnly, false)
    assert.equal(got.basePath, '')
    assert.equal(got.href('/avaliacoes'), '/avaliacoes')
  })
})

describe('areaFromPath', () => {
  it('classifica as três áreas', () => {
    assert.equal(areaFromPath('/aluno'), 'aluno')
    assert.equal(areaFromPath('/coordenador/planos'), 'coordenador')
    assert.equal(areaFromPath('/planos'), 'professor')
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

describe('área da direção (F1-01)', () => {
  it('reconhece /diretor e monta os links com o prefixo', () => {
    assert.equal(areaFromPath('/diretor'), 'diretor')
    assert.equal(areaFromPath('/diretor/turmas/1'), 'diretor')
    assert.equal(hrefForRole('diretor', '/turmas'), '/diretor/turmas')
    assert.equal(hrefForRole('diretor', '/'), '/diretor')
    const r = roleFromPath('/diretor/relatorios')
    assert.equal(r.isDirector, true)
    assert.equal(r.readOnly, true)
    assert.equal(r.basePath, '/diretor')
  })
})
