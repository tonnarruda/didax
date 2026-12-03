import assert from 'node:assert/strict'
import { test } from 'node:test'

import { changeText, HISTORY_ACTION } from './history.js'

test('changeText mostra antes → depois, só o novo, ou removido', () => {
  assert.equal(changeText({ before: '8', after: '9' }), '8 → 9')
  assert.equal(changeText({ before: '', after: '8' }), '8')
  assert.equal(changeText({ before: '1º bimestre: 01/02/2026 a 15/04/2026', after: '' }), '1º bimestre: 01/02/2026 a 15/04/2026 → removido')
})

test('toda ação do backend tem rótulo', () => {
  for (const a of ['nota.lancar', 'nota.alterar', 'nota.sugerir', 'avaliacao.publicar', 'periodo.fechar', 'periodo.reabrir', 'calendario.alterar', 'turma.situacao', 'coordenacao.turmas']) {
    assert.ok(HISTORY_ACTION[a], a)
  }
})
