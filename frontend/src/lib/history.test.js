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

// Toda ação gravada pelo backend tem texto na tela (achado na F4-05: o
// relatório executivo e a virada do ano apareciam como a chave técnica).
test('toda ação do backend tem rótulo', async () => {
  const { readFile } = await import('node:fs/promises')
  const src = await readFile(new URL('../../../backend/internal/domain/audit/audit.go', import.meta.url), 'utf8')
  const block = src.slice(src.indexOf('// Ações registradas.'), src.indexOf('// Origem da alteração.'))
  const actions = [...block.matchAll(/=\s*"([a-z_]+\.[a-z_]+)"/g)].map((m) => m[1])
  assert.ok(actions.length >= 20, `ações lidas: ${actions.length}`)
  for (const a of actions) assert.ok(HISTORY_ACTION[a], `sem rótulo: ${a}`)
})
