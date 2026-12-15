import { test } from 'node:test'
import assert from 'node:assert/strict'

import { ApiError } from '../api/client.js'
import { describeError, fieldErrors, reasonText, sentence, waitText } from './errors.js'

const err = (status, code, message, extra = {}) => new ApiError({ status, code, message, ...extra })

// Mensagens reais do backend (SPEC-002..004): se o texto mudar lá, este teste avisa.
test('os três 402 do backend', () => {
  assert.equal(describeError(err(402, 'PAYMENT_REQUIRED', 'Créditos de IA insuficientes.')).kind, 'credits')
  const sub = describeError(err(402, 'PAYMENT_REQUIRED', 'A assinatura da escola não permite usar a IA.'))
  assert.equal(sub.kind, 'subscription')
  assert.match(sub.message, /direção/)
  assert.equal(describeError(err(402, 'PAYMENT_REQUIRED', 'Assinatura suspensa ou cancelada: novos convites e reativações estão bloqueados.')).kind, 'subscription')
  assert.equal(describeError(err(402, 'PAYMENT_REQUIRED', 'Limite de professores contratados atingido.')).kind, 'seats')
})

test('409 de versão pede recarregar; outro 409 só avisa', () => {
  const v = describeError(err(409, 'CONFLICT', 'O plano foi alterado por outra pessoa ou em outra aba: recarregue e tente de novo.'))
  assert.equal(v.kind, 'version')
  assert.equal(describeError(err(409, 'CONFLICT', 'Esta ação ainda está em andamento.')).kind, 'conflict')
})

test('422 marca os campos', () => {
  const d = describeError(
    err(422, 'UNPROCESSABLE', 'dados inválidos', {
      details: [
        { field: 'subjects[0].subjectId', reason: 'NOT_IN_MATRIX' },
        { field: 'name', reason: 'required' },
        { field: 'name', reason: 'too_long' },
        { field: 'x', reason: 'motivo_novo' },
      ],
    }),
  )
  assert.equal(d.kind, 'invalid')
  assert.deepEqual(d.fields, {
    'subjects[0].subjectId': 'Disciplina fora da matriz desta série.',
    name: 'Preencha este campo.',
    x: 'Valor inválido.',
  })
  assert.deepEqual(fieldErrors(undefined), {})
  assert.equal(reasonText('NOT_IN_GRADE_SUBJECT'), 'Habilidade fora da série e disciplina da turma.')
  assert.equal(reasonText('incorrect'), 'Senha atual incorreta.') // SPEC-002 FR-18
})

test('429 com o tempo; IA com a mensagem do backend', () => {
  const r = describeError(err(429, 'RATE_LIMITED', 'Muitas ações de IA em pouco tempo.', { retryAfter: 90 }))
  assert.equal(r.kind, 'rate')
  assert.equal(r.message, 'Tente de novo em 2 min.')
  const ai = describeError(err(503, 'UNAVAILABLE', 'A IA está indisponível no momento. Seus créditos não foram debitados.'))
  assert.equal(ai.kind, 'ai')
  assert.match(ai.title, /não foram debitados/)
  assert.equal(describeError(err(502, 'BAD_GATEWAY', 'A IA devolveu um resultado inválido. Seus créditos não foram debitados.')).kind, 'ai')
})

test('sessão, permissão, não encontrado, rede e o resto', () => {
  assert.equal(describeError(err(401, 'UNAUTHENTICATED', 'x')).kind, 'session')
  assert.equal(describeError(err(403, 'FORBIDDEN', 'Só quem criou o plano pode alterá-lo.')).title, 'Sem permissão.')
  assert.equal(describeError(err(404, 'NOT_FOUND', 'plano não encontrado')).kind, 'notFound')
  assert.equal(describeError(err(0, 'NETWORK', 'Sem conexão')).kind, 'network')
  const other = describeError(err(500, 'INTERNAL', 'erro interno'))
  assert.equal(other.kind, 'other')
  assert.equal(describeError(new Error('qualquer')).kind, 'other')
})

test('tempo de espera', () => {
  assert.equal(waitText(0), '')
  assert.equal(waitText(45), '45 s')
  assert.equal(waitText(60), '1 min')
  assert.equal(waitText(61), '2 min')
})

test('mensagem do backend começa com maiúscula', () => {
  assert.equal(sentence('a escola já tem um ano letivo ativo: feche-o antes'), 'A escola já tem um ano letivo ativo: feche-o antes')
  assert.equal(sentence('ético'), 'Ético')
  assert.equal(sentence(''), '')
  assert.equal(describeError(err(409, 'CONFLICT', 'a escola já tem um ano letivo ativo')).title, 'A escola já tem um ano letivo ativo')
  assert.equal(describeError(err(404, 'NOT_FOUND', 'plano não encontrado')).message, 'Plano não encontrado')
})
