import { test } from 'node:test'
import assert from 'node:assert/strict'

import { canSearch, canSeeTip, homeLayout, searchHref, searchPlaceholder } from './desk.js'

test('busca é do professor, da coordenação e da administração', () => {
  assert.equal(canSearch('professor'), true)
  assert.equal(canSearch('coordenador'), true)
  assert.equal(canSearch('administrador'), true)
  assert.equal(canSearch('diretor'), false)
  assert.equal(canSearch('aluno'), false)
})

test('dica do dia é do professor e da coordenação', () => {
  assert.equal(canSeeTip('professor'), true)
  assert.equal(canSeeTip('coordenador'), true)
  assert.equal(canSeeTip('diretor'), false)
  assert.equal(canSeeTip('aluno'), false)
})

test('placeholder da busca fala de planos, avaliações e materiais', () => {
  assert.equal(searchPlaceholder('professor'), 'Buscar planos, avaliações, materiais…')
  assert.equal(searchPlaceholder('aluno'), '')
})

test('busca do topo abre a biblioteca como no legado', () => {
  assert.equal(searchHref(''), '/biblioteca')
  assert.equal(searchHref('  frações '), '/biblioteca?q=fra%C3%A7%C3%B5es')
})

test('home de cada papel usa o layout do legado', () => {
  assert.equal(homeLayout('professor'), 'teacher')
  assert.equal(homeLayout('administrador', true), 'teacher')
  assert.equal(homeLayout('coordenador', true), 'coordinator')
  assert.equal(homeLayout('diretor', true), 'director')
  assert.equal(homeLayout('coordenador'), 'coordinator')
  assert.equal(homeLayout('administrador'), 'coordinator')
  assert.equal(homeLayout('diretor'), 'director')
  assert.equal(homeLayout('aluno'), 'student')
})
