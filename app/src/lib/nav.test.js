import { test } from 'node:test'
import assert from 'node:assert/strict'

import { menuFor, supportMenu } from './nav.js'

test('professor não vê cadastro da escola nem crédito', () => {
  const items = menuFor({ role: 'professor', modules: ['gestao', 'fluencia'] })
  assert.equal(items.some((item) => item.id === 'alunos'), false)
  assert.equal(items.some((item) => item.id === 'creditos'), false)
  assert.equal(items.some((item) => item.id === 'inicio'), true)
  assert.equal(items.find((item) => item.id === 'planos')?.label, 'Planos de Aula')
  assert.equal(items.find((item) => item.id === 'banco')?.label, 'Banco de Questões')
})

test('menu do professor segue a ordem do legado', () => {
  const items = menuFor({ role: 'professor', modules: ['gestao', 'fluencia'] })
  assert.deepEqual(items.map((item) => item.id), [
    'inicio', 'planos', 'avaliacoes', 'banco', 'materiais', 'letramento',
    'turmas', 'correcoes', 'relatorios', 'diagnostico', 'intervencoes', 'biblioteca',
    'calendario', 'configuracoes',
  ])
  assert.equal(items.some((item) => item.id === 'periodo'), false)
})

test('coordenador vê alunos e professores', () => {
  const items = menuFor({ role: 'coordenador', modules: ['gestao', 'fluencia'] })
  assert.equal(items.some((item) => item.id === 'alunos'), true)
  assert.equal(items.some((item) => item.id === 'professores'), true)
  assert.deepEqual(items.map((item) => item.id), [
    'inicio', 'planos', 'avaliacoes', 'materiais', 'turmas', 'alunos',
    'professores', 'correcoes', 'letramento', 'relatorios', 'diagnostico',
    'gestao', 'intervencoes', 'biblioteca', 'calendario', 'historico', 'configuracoes',
  ])
  assert.equal(items.some((item) => item.id === 'banco'), false)
  assert.equal(items.some((item) => item.id === 'periodo'), false)
  assert.equal(items.some((item) => item.id === 'virada'), false)
})

test('módulo desligado some do menu', () => {
  const items = menuFor({ role: 'professor', modules: [] })
  assert.equal(items.some((item) => item.id === 'materiais'), false)
  assert.equal(items.some((item) => item.id === 'letramento'), false)
})

test('aluno abre material pela home; o menu segue o legado', () => {
  const on = menuFor({ role: 'aluno', modules: ['gestao', 'fluencia'] })
  assert.deepEqual(on.map((item) => item.id), [
    'inicio', 'turmas', 'avaliacoes', 'letramento', 'correcoes',
    'boletim', 'calendario', 'configuracoes',
  ])
  assert.equal(on.some((item) => item.id === 'materiais'), false)
})

test('diretor só vê consulta', () => {
  const items = menuFor({ role: 'diretor', modules: ['gestao', 'fluencia'] })
  assert.equal(items.some((item) => item.id === 'banco'), false)
  assert.equal(items.some((item) => item.id === 'turmas'), true)
  assert.equal(items.some((item) => item.id === 'virada'), false)
  assert.deepEqual(items.map((item) => item.id), [
    'inicio', 'turmas', 'alunos', 'avaliacoes', 'planos', 'letramento',
    'relatorios', 'diagnostico', 'gestao', 'intervencoes', 'calendario', 'historico',
    'configuracoes',
  ])
  assert.equal(items.some((item) => item.id === 'periodo'), false)
})

test('administrador vê alunos e professores', () => {
  const items = menuFor({ role: 'administrador', modules: [] })
  assert.equal(items.some((item) => item.id === 'alunos'), true)
  assert.equal(items[0].id, 'inicio')
})

test('admin de suporte vê o menu da visão escolhida', () => {
  const teacher = supportMenu(['gestao', 'fluencia'], 'professor')
  const coordinator = supportMenu(['gestao', 'fluencia'], 'coordenador')
  const director = supportMenu(['gestao', 'fluencia'], 'diretor')
  assert.deepEqual(teacher.map((item) => item.id), menuFor({ role: 'professor', modules: ['gestao', 'fluencia'] }).map((item) => item.id))
  assert.deepEqual(coordinator.map((item) => item.id), menuFor({ role: 'coordenador', modules: ['gestao', 'fluencia'] }).map((item) => item.id))
  assert.deepEqual(director.map((item) => item.id), menuFor({ role: 'diretor', modules: ['gestao', 'fluencia'] }).map((item) => item.id))
  assert.equal(teacher.some((item) => item.id === 'banco'), true)
  assert.equal(teacher.some((item) => item.id === 'alunos'), false)
  assert.equal(coordinator.some((item) => item.id === 'alunos'), true)
  assert.equal(director.some((item) => item.id === 'banco'), false)
})
