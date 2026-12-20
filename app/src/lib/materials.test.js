import { test } from 'node:test'
import assert from 'node:assert/strict'

import {
  canManageMaterials,
  canOpenMaterials,
  filterMaterials,
  materialStatusLabel,
  materialTypeLabel,
} from './materials.js'

test('professor e coordenação gerenciam material; aluno abre o publicado', () => {
  assert.equal(canManageMaterials('professor'), true)
  assert.equal(canManageMaterials('coordenador'), true)
  assert.equal(canManageMaterials('diretor'), false)
  assert.equal(canManageMaterials('aluno'), false)
  assert.equal(canOpenMaterials('aluno'), true)
  assert.equal(canOpenMaterials('diretor'), false)
  assert.equal(canOpenMaterials('professor', true), true)
})

test('rótulos de situação e tipo', () => {
  assert.equal(materialStatusLabel('draft'), 'Rascunho')
  assert.equal(materialStatusLabel('published'), 'Publicado')
  assert.equal(materialTypeLabel('slides'), 'Slides')
  assert.equal(materialTypeLabel('worksheet'), 'Folha de atividades')
  assert.equal(materialTypeLabel('other'), 'Outro')
})

test('a lista de materiais filtra por busca, disciplina, série, tipo e situação', () => {
  const items = [
    { title: 'Slides de frações', subject: 'Matemática', grade: '5º ano', type: 'slides', status: 'published' },
    { title: 'Folha de pizza', subject: 'Matemática', grade: '5º ano', type: 'worksheet', status: 'draft' },
    { title: 'Leitura', subject: 'Português', grade: '4º ano', type: 'other', status: 'published' },
  ]
  assert.equal(filterMaterials(items, { q: 'frações' }).length, 1)
  assert.equal(filterMaterials(items, { type: 'worksheet' })[0].title, 'Folha de pizza')
  assert.equal(filterMaterials(items, { status: 'draft' }).length, 1)
  assert.equal(filterMaterials(items, { subject: 'Português' })[0].title, 'Leitura')
  assert.equal(filterMaterials(items, { grade: '5º ano' }).length, 2)
  assert.equal(filterMaterials(items, { q: 'xyz' }).length, 0)
})
