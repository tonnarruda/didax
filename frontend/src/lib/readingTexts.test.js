import assert from 'node:assert/strict'
import { test } from 'node:test'

import { countWords, emptyText, genreOptions, hasComparablePair, textProblem, textToForm } from './readingTexts.js'

const ok = { ...emptyText('EF6'), title: 'A canoa', content: 'O menino pescava no lago.', difficulty: 'media' }

test('conta palavras, não sinais soltos', () => {
  assert.equal(countWords('  O menino — pescava\nno lago. '), 5)
  assert.equal(countWords(''), 0)
})

test('diz o primeiro problema; dificuldade só é exigida no texto novo', () => {
  assert.equal(textProblem(ok, { isNew: true }), '')
  assert.match(textProblem({ ...ok, title: ' ' }), /título/)
  assert.match(textProblem({ ...ok, content: 'O menino' }), /5 palavras/)
  assert.match(textProblem({ ...ok, content: 'ção '.repeat(4000) }), /longo/)
  assert.match(textProblem({ ...ok, difficulty: '' }, { isNew: true }), /dificuldade/)
  assert.equal(textProblem({ ...ok, difficulty: '' }), '')
})

test('o formulário só leva os campos editáveis e mantém o gênero gravado', () => {
  assert.deepEqual(Object.keys(textToForm({ id: 'x', title: 'T', word_count: 3 })), Object.keys(emptyText()))
  assert.ok(!genreOptions({ grade: 'EF2', genre: '' }).includes('noticia'))
  assert.ok(genreOptions({ grade: 'EF2', genre: 'noticia' }).includes('noticia'))
})

test('par comparável exige mesma série e mesma dificuldade informada', () => {
  const t = (grade, difficulty) => ({ grade, difficulty })
  assert.equal(hasComparablePair([t('EF6', 'facil'), t('EF6', 'media'), t('EF7', 'facil')]), false)
  assert.equal(hasComparablePair([t('EF6', ''), t('EF6', '')]), false)
  assert.equal(hasComparablePair([t('EF6', 'facil'), t('EF6', 'facil')]), true)
})
