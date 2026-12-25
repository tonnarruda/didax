import assert from 'node:assert/strict'
import { test } from 'node:test'

import { readingState, studentWritingGroups, writingState } from './studentWork.js'

const act = (id, extra = {}) => ({ id, status: 'published', prompt: { grade: 'EF5' }, max_rewrites: 1, rubric_id: 'rub_x', ...extra })

test('writingState: a situação do aluno, não a da atividade', () => {
  assert.equal(writingState(act('a'), null).label, 'Para fazer')
  assert.equal(writingState(act('a', { status: 'closed' }), null).group, 'closed')
  assert.equal(writingState(act('a'), { status: 'draft' }).label, 'Rascunho')
  assert.equal(writingState(act('a'), { status: 'draft', rewriting: true }).label, 'Reescrevendo')
  assert.equal(writingState(act('a'), { status: 'processing' }).label, 'Em correção')
  assert.equal(writingState(act('a'), { status: 'evaluating' }).label, 'Em correção')
  assert.equal(writingState(act('a'), { status: 'awaiting_validation' }).label, 'Professor conferindo a leitura')
  assert.equal(writingState(act('a', { prompt: { grade: 'EF8' } }), { status: 'awaiting_validation' }).label, 'Professor conferindo a leitura')
  assert.equal(writingState(act('a'), { status: 'submitted' }).label, 'Entregue · aguardando o professor')
  assert.equal(writingState(act('a'), { status: 'submitted', left_page: true }).note, 'Entregue ao sair da página.')
  assert.equal(writingState(act('a'), { status: 'submitted', no_text: true }).label, 'Entregue sem texto')
  assert.equal(writingState(act('a'), { status: 'failed' }).label, 'Problema na correção')
  assert.equal(writingState(act('a'), { status: 'completed' }).label, 'Entregue · aguardando o professor')
  const fb = writingState(act('a'), { status: 'completed', result_status: 'published', rewrite_count: 0 })
  assert.deepEqual([fb.label, fb.note], ['Feedback disponível', 'Você pode reescrever.'])
  assert.equal(writingState(act('a'), { status: 'completed', result_status: 'published', rewrite_count: 1 }).note, '')
})

test('studentWritingGroups agrupa, ordena e tira as da matriz ENEM', () => {
  const acts = [
    act('nova-tarde', { due_at: '2026-12-20T00:00:00Z' }),
    act('nova-cedo', { due_at: '2026-12-12T00:00:00Z' }),
    act('corrigida', { published_at: '2026-11-01T00:00:00Z' }),
    act('enem', { rubric_id: 'rub_didax_enem' }),
    act('perdida', { status: 'closed' }),
  ]
  const subs = [{ activity_id: 'corrigida', status: 'completed', result_status: 'published' }]
  const g = studentWritingGroups(acts, subs)
  assert.deepEqual(
    g.map((x) => [x.id, x.items.map((i) => i.activity.id)]),
    [
      ['todo', ['nova-cedo', 'nova-tarde']],
      ['done', ['corrigida']],
      ['closed', ['perdida']],
    ],
  )
})

test('readingState pelo my_attempt', () => {
  assert.equal(readingState({ status: 'published' }).label, 'Para gravar')
  assert.equal(readingState({ status: 'published', my_attempt: { status: 'in_progress' } }).label, 'Gravação começada')
  assert.equal(readingState({ status: 'published', my_attempt: { status: 'completed' } }).label, 'Enviada · aguardando o professor')
  assert.equal(readingState({ status: 'published', my_attempt: { status: 'published' } }).label, 'Resultado disponível')
  assert.equal(readingState({ status: 'closed' }).group, 'closed')
  assert.equal(readingState({ status: 'published', my_attempt: { status: 'in_progress', rerecording: true } }).label, 'Gravar de novo')
})

test('deliveryMode: reescrita digita, fotos recebidas são papel, senão a escolha', async () => {
  const { deliveryMode } = await import('./studentWork.js')
  const both = { modes: ['digital', 'handwritten'] }
  assert.equal(deliveryMode(both, { rewriting: true, input_type: 'handwritten', file_count: 2 }, 'papel'), 'digitar')
  assert.equal(deliveryMode(both, { input_type: 'handwritten', file_count: 1 }, 'digitar'), 'papel')
  assert.equal(deliveryMode(both, { input_type: 'digital' }, undefined), 'digitar')
  assert.equal(deliveryMode(both, { input_type: 'digital' }, 'papel'), 'papel')
  assert.equal(deliveryMode({ modes: ['digital'] }, { input_type: 'digital' }, 'papel'), 'digitar')
  assert.equal(deliveryMode({ modes: ['handwritten'] }, { input_type: 'digital' }, undefined), 'papel')
  assert.equal(deliveryMode(null, null), null)
})

test('teacherSubmissionLabel e canAskAI', async () => {
  const { canAskAI, teacherSubmissionLabel } = await import('./studentWork.js')
  assert.equal(teacherSubmissionLabel({ status: 'submitted', left_page: true, late: true }), 'Entregue · aguardando correção por IA · entregue ao sair · atrasada')
  assert.equal(teacherSubmissionLabel({ status: 'submitted', no_text: true, left_page: true }), 'Entregue sem texto')
  assert.equal(teacherSubmissionLabel({ status: 'completed', result_status: 'pending_review' }), 'Correção pendente de revisão')
  assert.equal(teacherSubmissionLabel({ status: 'draft' }), 'Escrevendo')
  assert.equal(canAskAI({ status: 'submitted' }), true)
  assert.equal(canAskAI({ status: 'submitted', no_text: true }), false)
  assert.equal(canAskAI({ status: 'evaluating' }), false)
  assert.equal(canAskAI({ status: 'submitted', job_status: 'queued' }), false)
  assert.equal(canAskAI({ status: 'submitted', job_status: 'done' }), true) // reescrita depois de uma correção
  assert.equal(teacherSubmissionLabel({ status: 'submitted', job_status: 'queued' }), 'Na fila de correção')
})

test('leitura rejeitada não aparece como resultado nem como espera', () => {
  const st = readingState({ status: 'published', my_attempt: { status: 'rejected' } })
  assert.equal(st.group, 'closed')
})
