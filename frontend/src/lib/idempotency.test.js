import { test } from 'node:test'
import assert from 'node:assert/strict'

import { beginAttempt, isAIRoute } from '../api/idempotency.js'

test('idempotência: só as rotas de IA levam chave', () => {
  assert.ok(isAIRoute('/v1/assessments/generate'))
  assert.ok(isAIRoute('/v1/lesson-plans/pln_1/ai/simplify'))
  assert.ok(!isAIRoute('/v1/corrections/import')) // importação livre removida (dez/2026)
  assert.ok(isAIRoute('/v1/diagnosis/recovery')) // recuperação (F2-07)
  assert.ok(!isAIRoute('/v1/diagnosis/attention'))
  assert.ok(isAIRoute('/v1/ai/threads/current/messages'))
  assert.ok(!isAIRoute('/v1/assessments'))
  assert.ok(!isAIRoute('/v1/lesson-plans/pln_1'))
  assert.equal(beginAttempt('GET', '/v1/ai/threads/current/messages'), null) // ler o chat não gera
  assert.equal(beginAttempt('POST', '/v1/assessments', { title: 'x' }), null)
})

test('idempotência: reenviar o mesmo pedido reusa a chave até dar certo', () => {
  const body = { subject: 'História', theme: `ditadura ${Math.random()}` }
  const a = beginAttempt('POST', '/v1/assessments/generate', body)
  const b = beginAttempt('POST', '/v1/assessments/generate', { ...body })
  assert.ok(a.key)
  assert.equal(b.key, a.key, 'conexão caiu e o professor reenviou: mesma chave')
  // Pedido diferente: chave diferente.
  assert.notEqual(beginAttempt('POST', '/v1/assessments/generate', { ...body, theme: 'outro' }).key, a.key)
  // Mesmo pedido com e sem stream são tentativas diferentes (respostas diferentes).
  assert.notEqual(beginAttempt('POST', '/v1/assessments/generate?stream=1', body).key, a.key)
  // Deu certo: pedir de novo, de propósito, gera de novo.
  a.settle()
  assert.notEqual(beginAttempt('POST', '/v1/assessments/generate', body).key, a.key)
})

test('idempotência: chave pendente expira', () => {
  const body = { text: `oi ${Math.random()}` }
  const t0 = 1_000_000
  const a = beginAttempt('POST', '/v1/ai/threads/current/messages', body, t0)
  assert.equal(beginAttempt('POST', '/v1/ai/threads/current/messages', body, t0 + 60_000).key, a.key)
  assert.notEqual(beginAttempt('POST', '/v1/ai/threads/current/messages', body, t0 + 31 * 60_000).key, a.key)
})

test('idempotência: upload compara arquivos pelo nome, tamanho e data', () => {
  const form = (name) => {
    const f = new FormData()
    f.append('assessment_id', 'asm_1')
    f.append('files', new File(['abc'], name, { lastModified: 1 }))
    return f
  }
  const a = beginAttempt('POST', '/v1/quizzes/generate', form(`p-${Math.random()}.jpg`))
  const same = beginAttempt('POST', '/v1/quizzes/generate', form(a ? 'x' : 'y'))
  assert.notEqual(same.key, a.key)
  const name = `q-${Math.random()}.jpg`
  assert.equal(beginAttempt('POST', '/v1/quizzes/generate', form(name)).key, beginAttempt('POST', '/v1/quizzes/generate', form(name)).key)
})
