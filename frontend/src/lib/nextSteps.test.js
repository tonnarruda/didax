import assert from 'node:assert/strict'
import { test } from 'node:test'

import { canSnooze, inPeriod, othersLabel, splitItems, stepAction, stepReasons, stepText } from './nextSteps.js'

const item = (over) => ({ class_id: 'cls 1', class_name: '7º A', subject: 'Língua Portuguesa', students: 20, students_waiting: 0, published_in_period: 0, graded_in_period: 2, others: [], ...over })
const period = { id: '2026-4', name: '4º bimestre' }
const criteria = { difficulty_below: 50 }
const correct = (kinds) => ({ kind: 'correct', ungraded: 12, assessments: kinds.map((kind, i) => ({ id: `a${i}`, title: `T${i}`, kind, ungraded: 12 / kinds.length })) })
const intervene = (n, more) => ({
  kind: 'intervene', students_total: n, other_skills: more,
  skill: { skill_code: 'EF05MA03', description: 'Frações', students: Array.from({ length: n }, (_, i) => ({ student_id: `s${i}`, student_name: `Aluno ${i}`, percent: 20 })) },
})
const itv = (over) => ({ id: 'itv_1', title: 'Reforço', students: 5, with_result: 3, ...over })

test('as frases da tabela do PRD', () => {
  const t = (step, o) => stepText(step, item(), { period, ...o })
  assert.equal(t(correct(['prova', 'prova'])), '12 provas para corrigir')
  assert.equal(t(correct(['prova', 'atividade'])), '12 entregas para corrigir')
  assert.equal(t({ ...correct(['prova']), ungraded: 1 }), '1 prova para corrigir')
  assert.equal(t(intervene(7)), '7 alunos com dificuldade em EF05MA03')
  assert.equal(t(intervene(1)), '1 aluno com dificuldade em EF05MA03')
  assert.equal(t({ kind: 'check_result', intervention: itv() }), 'Já dá para ver se funcionou')
  assert.equal(t({ kind: 'create_activity', intervention: itv() }), 'Intervenção sem atividade')
  assert.equal(t({ kind: 'assess' }), 'Ainda sem diagnóstico neste bimestre')
  assert.equal(t({ kind: 'assess' }, { hasDiagnosis: false }), 'Nenhuma avaliação corrigida neste bimestre')
  assert.equal(t({ kind: 'clear' }), 'Em dia')
  assert.equal(stepText({ kind: 'clear' }, item({ students: 0 })), 'Turma sem alunos')
  assert.equal(inPeriod({ name: 'Etapa 2' }), 'neste período')
})

test('o "por quê?" traz os números usados', () => {
  const r = (step, over) => stepReasons(step, item(over), { period, criteria }).join(' ')
  assert.match(r(correct(['prova', 'prova'])), /2 avaliações: T0 \(6\) e T1 \(6\)\./)
  assert.match(r(intervene(7, [{ skill_code: 'EF05MA07', students: 1 }])), /abaixo de 50%.*Aluno 4 \(20%\) e mais 2\..*EF05MA07 \(1 aluno\)\. Ao todo, 7 alunos/)
  assert.match(r({ kind: 'check_result', intervention: itv(), other_interventions: 1 }), /3 de 5 alunos .* têm nota.*1 outra intervenção/)
  assert.match(r({ kind: 'create_activity', intervention: itv({ draft_id: 'd1' }) }), /não foi publicada/)
  assert.match(r({ kind: 'assess' }, { published_in_period: 1 }), /4º bimestre.*1 avaliação publicada, ainda sem entrega/)
})

test('prova publicada sem entrega leva ao envio das fotos', () => {
  const step = { kind: 'assess', assessments: [{ id: 'p1', title: 'Prova 1', kind: 'prova', ungraded: 0 }] }
  assert.deepEqual(stepAction(step, item()), { label: 'Enviar fotos das provas', to: '/correcoes/p1?turma=cls%201' })
  assert.match(stepReasons(step, item({ published_in_period: 1 }), { period }).join(' '), /1 prova publicada ainda sem entrega: Prova 1\. Se já aplicou em papel, envie as fotos\./)
})

test('em dia não promete mais do que foi conferido', () => {
  const text = (o, over) => stepReasons({ kind: 'clear' }, item(over), o).join(' ')
  assert.match(text({ period, criteria }, { students_waiting: 2 }), /2 alunos aguardam nova avaliação/)
  assert.doesNotMatch(text({ period }), /intervenção/)
  assert.doesNotMatch(text({ period, criteria }, { students: 0 }), /corrigir/)
})

test('a ação abre preenchida', () => {
  const to = (step, o) => stepAction(step, item(), o)
  assert.equal(to(correct(['prova'])).to, '/correcoes/a0?turma=cls%201')
  assert.equal(to(intervene(1)).dialog, true)
  assert.equal(to({ kind: 'check_result', intervention: itv() }).to, '/radar/intervencoes/itv_1')
  assert.equal(to({ kind: 'create_activity', intervention: itv() }).to, '/radar/intervencoes/itv_1?atividade=1')
  assert.equal(to({ kind: 'create_activity', intervention: itv({ draft_id: 'd1' }) }).to, '/avaliacoes/d1')
  assert.equal(to({ kind: 'assess' }).to, '/avaliacoes/novo?turma=cls%201&disciplina=L%C3%ADngua%20Portuguesa')
  assert.match(to({ kind: 'clear' }).to, /^\/radar\/diagnostico\?turma=/)
  assert.equal(to({ kind: 'clear' }, { hasDiagnosis: false }), null)
})

test('adiar, contar e separar', () => {
  assert.equal(canSnooze({ kind: 'correct' }), false)
  assert.equal(canSnooze({ kind: 'intervene' }), true)
  assert.equal(canSnooze({ kind: 'clear' }), false)
  assert.equal(othersLabel(item()), '')
  assert.equal(othersLabel(item({ others: [{}, {}] })), 'mais 2 pendências')
  const s = splitItems(['correct', 'assess', 'snoozed', 'clear', 'clear'].map((kind) => ({ step: { kind } })))
  assert.deepEqual([s.pending.length, s.snoozed.length, s.clear.length], [2, 1, 2])
})
