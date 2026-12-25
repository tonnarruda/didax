import assert from 'node:assert/strict'
import { test } from 'node:test'

import { confirmMatches, erasurePlan, erasureSummary, isAnonymized } from './privacy.js'

test('confirmação igual à do servidor', () => {
  assert.equal(confirmMatches('  elisa   freitas ', 'Elisa Freitas'), true)
  assert.equal(confirmMatches('Otavio Prado', 'Otávio Prado'), true)
  assert.equal(confirmMatches('Elisa', 'Elisa Freitas'), false)
  assert.equal(confirmMatches('', ''), false)
})

test('anonimizado e plano da anonimização', () => {
  assert.equal(isAnonymized('Aluno removido 7F3A'), true)
  assert.equal(isAnonymized('Ana Souza'), false)
  const plan = erasurePlan({ categories: [
    { name: 'Identificação', on_erasure: 'aliased' }, { name: 'Conta', on_erasure: 'erased' }, { name: 'Notas', on_erasure: 'aliased' },
  ] })
  assert.deepEqual(plan, { kept: ['Identificação', 'Notas'], erased: ['Conta'] })
  assert.deepEqual(erasurePlan(null), { kept: [], erased: [] })
})

test('resumo do resultado', () => {
  assert.equal(erasureSummary({ mode: 'anonymized', alias: 'Aluno removido 7F3A', report: { submissions: 3, fluency: 1, results: 2, files_deleted: 1, account: 1 } }),
    'Aluno anonimizado como “Aluno removido 7F3A”: 3 correções, 1 leitura, 2 boletins, 1 arquivo apagado; conta de acesso apagada.')
  assert.equal(erasureSummary({ mode: 'deleted', report: { classes: 1, account: 0 } }), 'Cadastro excluído: o aluno saiu de 1 turma.')
  assert.equal(erasureSummary(null), '')
})

test('trabalhos do Letramento entram no resumo', () => {
  assert.match(erasureSummary({ mode: 'anonymized', alias: 'Aluno removido 1A2B', report: { fluency: 1, readings: 2, writings: 1 } }), /3 leituras, 1 redação, /)
  assert.match(erasureSummary({ mode: 'anonymized', alias: 'x', report: { files_failed: 1 } }), / 1 arquivo não pôde ser apagado agora/)
})

test('vínculos com responsáveis apagados entram no resumo (F4-02)', () => {
  assert.match(erasureSummary({ mode: 'anonymized', alias: 'Aluno removido 1A2B', report: { guardian_links: 2 } }), /; 2 vínculos com responsáveis apagados\.$/)
  assert.match(erasureSummary({ mode: 'deleted', report: { classes: 1, guardian_links: 1 } }), /; 1 vínculo com responsável apagado\.$/)
  assert.doesNotMatch(erasureSummary({ mode: 'deleted', report: { classes: 1 } }), /responsáve/)
})
