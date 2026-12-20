import { test } from 'node:test'
import assert from 'node:assert/strict'

import { activityStatusLabel, litField, literacyHome, literacySections, promptStatusLabel, submissionStatusLabel } from './literacy.js'

test('letramento usa as seções do legado', () => {
  assert.deepEqual(literacySections('professor').map((item) => item.id), [
    'producao-textual', 'leitura', 'redacao-enem', 'evolucao',
  ])
  assert.equal(literacySections('aluno')[0].label, 'Minhas redações')
  assert.equal(literacyHome('diretor'), 'visao-geral')
  assert.equal(literacyHome('professor'), 'producao-textual')
})

test('lê o campo PascalCase da API e traduz a situação', () => {
  assert.equal(litField({ Title: 'O recreio' }, 'title'), 'O recreio')
  assert.equal(litField({ id: 'abc' }, 'id'), 'abc')
  assert.equal(litField({ ID: 'xyz' }, 'id'), 'xyz')
  assert.equal(litField({ ActivityID: 'act' }, 'activity_id'), 'act')
  assert.equal(promptStatusLabel('approved'), 'Aprovada')
  assert.equal(activityStatusLabel('published'), 'Publicada')
  assert.equal(submissionStatusLabel('submitted'), 'Entregue')
})
