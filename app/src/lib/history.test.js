import assert from 'node:assert/strict'
import { test } from 'node:test'

import { HISTORY_ACTION, changeText, historyActors, matchesHistory } from './history.js'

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

// Toda ação gravada pelo backend tem texto na tela (achado na F4-05: o
// relatório executivo e a virada do ano apareciam como a chave técnica).
test('toda ação do backend tem rótulo', async () => {
  const { readFile } = await import('node:fs/promises')
  const src = await readFile(new URL('../../../backend/internal/domain/history/entry.go', import.meta.url), 'utf8')
  const block = src.slice(src.indexOf('// Ações registradas.'), src.indexOf('// Origem da alteração.'))
  const actions = [...block.matchAll(/=\s*"([a-z_]+\.[a-z_]+)"/g)].map((m) => m[1])
  assert.ok(actions.length >= 20, `ações lidas: ${actions.length}`)
  for (const a of actions) assert.ok(HISTORY_ACTION[a], `sem rótulo: ${a}`)
})

const entry = {
  action: 'nota.alterar',
  actor_name: 'Bruna Lima',
  target_label: 'Prova de frações · Ana Souza',
  class_ids: ['cls_1'],
  changes: [{ field: 'Nota', before: '7', after: '8' }],
}

test('matchesHistory acha por aluno sem acento e por turma', () => {
  assert.equal(matchesHistory(entry, { q: 'fracoes' }), true)
  assert.equal(matchesHistory(entry, { q: 'ana souza' }), true)
  assert.equal(matchesHistory(entry, { q: '5º A' }, { cls_1: '5º A' }), true)
  assert.equal(matchesHistory(entry, { q: 'Pedro' }), false)
})

test('matchesHistory filtra pela pessoa', () => {
  assert.equal(matchesHistory(entry, { actor: 'Bruna Lima' }), true)
  assert.equal(matchesHistory(entry, { actor: 'Outra Pessoa' }), false)
})

test('historyActors lista cada pessoa uma vez, em ordem', () => {
  assert.deepEqual(historyActors([{ actor_name: 'Bruna' }, { actor_name: 'Ana' }, { actor_name: 'Bruna' }, {}]), ['Ana', 'Bruna'])
})
