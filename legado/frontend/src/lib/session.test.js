import assert from 'node:assert/strict'
import { describe, it, beforeEach } from 'node:test'

import {
  areaAllowedForRole,
  authHeaders,
  clearSession,
  getAccessToken,
  getUser,
  homePathForRole,
  roleLabel,
  setSession,
} from './session.js'

describe('session', () => {
  beforeEach(() => {
    clearSession()
  })

  it('authHeaders vazio sem token', () => {
    assert.deepEqual(authHeaders(), {})
  })

  it('authHeaders envia só Bearer', () => {
    setSession('abc.def.ghi', { id: 'usr_ana', role: 'professor' })
    assert.deepEqual(authHeaders(), { Authorization: 'Bearer abc.def.ghi' })
    assert.equal(getAccessToken(), 'abc.def.ghi')
    assert.equal(getUser().role, 'professor')
  })

  it('clearSession remove token e usuário', () => {
    setSession('tok', { id: 'u' })
    clearSession()
    assert.deepEqual(authHeaders(), {})
    assert.equal(getUser(), null)
  })

  it('homePathForRole segue o diretório', () => {
    assert.equal(homePathForRole('professor'), '/')
    assert.equal(homePathForRole('coordenador'), '/coordenador')
    assert.equal(homePathForRole('aluno'), '/aluno')
  })

  it('areaAllowedForRole impede papel pela URL', () => {
    assert.equal(areaAllowedForRole('professor', '/coordenador'), false)
    assert.equal(areaAllowedForRole('professor', '/aluno/turmas'), false)
    assert.equal(areaAllowedForRole('professor', '/planos'), true)
    assert.equal(areaAllowedForRole('coordenador', '/coordenador/planos'), true)
    assert.equal(areaAllowedForRole('coordenador', '/'), false)
    assert.equal(areaAllowedForRole('aluno', '/aluno'), true)
    assert.equal(areaAllowedForRole('aluno', '/'), false)
    assert.equal(areaAllowedForRole('aluno', '/coordenador'), false)
    assert.equal(areaAllowedForRole('aluno', '/planos/abc'), false)
    assert.equal(areaAllowedForRole('professor', '/coordenador/planos'), false)
  })
})

describe('direção (F1-01)', () => {
  it('entra em /diretor e só nele', () => {
    assert.equal(homePathForRole('diretor'), '/diretor')
    assert.equal(areaAllowedForRole('diretor', '/diretor/turmas'), true)
    assert.equal(areaAllowedForRole('diretor', '/turmas'), false)
    assert.equal(areaAllowedForRole('diretor', '/coordenador'), false)
    assert.equal(areaAllowedForRole('professor', '/diretor'), false)
  })
})

describe('responsável (F4-02)', () => {
  it('entra só no portal, e ninguém mais entra nele', () => {
    assert.equal(homePathForRole('responsavel'), '/responsavel')
    assert.equal(areaAllowedForRole('responsavel', '/responsavel'), true)
    for (const path of ['/', '/planos', '/turmas', '/relatorios', '/coordenador', '/aluno/boletim', '/diretor', '/gestao', '/configuracoes']) {
      assert.equal(areaAllowedForRole('responsavel', path), false, path)
    }
    for (const role of ['professor', 'coordenador', 'aluno', 'diretor', 'administrador']) {
      assert.equal(areaAllowedForRole(role, '/responsavel'), false, role)
    }
  })
})

describe('SPEC-020 quiz', () => {
  it('a tela pública do jogador vale para qualquer papel', () => {
    for (const role of ['aluno', 'professor', 'coordenador', 'diretor']) {
      assert.equal(areaAllowedForRole(role, '/jogar/482913'), true)
    }
    assert.equal(areaAllowedForRole('aluno', '/jogarx'), false)
  })

  it('roleLabel traduz cada papel e esconde o desconhecido', () => {
    assert.equal(roleLabel('professor'), 'Professor')
    assert.equal(roleLabel('coordenador'), 'Coordenador')
    assert.equal(roleLabel('diretor'), 'Diretor')
    assert.equal(roleLabel('administrador'), 'Administrador')
    assert.equal(roleLabel('aluno'), 'Aluno')
    assert.equal(roleLabel('responsavel'), 'Responsável')
    assert.equal(roleLabel('xpto'), '')
    assert.equal(roleLabel(undefined), '')
  })
})
