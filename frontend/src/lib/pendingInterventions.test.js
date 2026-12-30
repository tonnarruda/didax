import assert from 'node:assert/strict'
import { test } from 'node:test'

import { baseText, byClass, calmMessage, historyText, pendingHelp, topThree, waitingText } from './pendingInterventions.js'

test('só diz que todos têm acompanhamento quando há dificuldade e tudo está coberto', () => {
  assert.equal(calmMessage({ state: 'pending', students_in_difficulty: 3 }), '')
  assert.match(calmMessage({ state: 'clear', students_in_difficulty: 3 }), /^Todos os alunos .* têm acompanhamento/)
  for (const d of [
    { state: 'insufficient_data', students_in_difficulty: 0 },
    { state: 'awaiting_evaluation', students_in_difficulty: 2 },
    { state: 'clear', students_in_difficulty: 0 },
    { state: 'clear' }, // total do Core: não traz students_in_difficulty
  ]) assert.doesNotMatch(calmMessage(d), /Todos/, d.state)
})

test('singular e plural', () => {
  assert.equal(baseText({ students_conclusive: 1, students_enrolled: 1 }), '1 de 1 aluno tem evidência suficiente para o diagnóstico')
  assert.equal(baseText({ students_conclusive: 8, students_enrolled: 10 }), '8 de 10 alunos têm evidência suficiente para o diagnóstico')
  assert.equal(waitingText({ students_waiting: 1 }), '1 aluno aguarda nova avaliação')
  assert.equal(waitingText({ students_waiting: 2 }), '2 alunos aguardam nova avaliação')
  assert.equal(waitingText({ students_waiting: 0 }), '')
})

test('byClass separa por turma e por disciplina, sem perder aluno', () => {
  const st = (student_id, class_id, class_name, subject) => ({ student_id, class_id, class_name, subject })
  const groups = byClass({ students: [st('a', 'c10', '10º A', 'Ciências'), st('b', 'c7', '7º A', 'Matemática'), st('c', 'c7', '7º A', 'Ciências'), st('d', 'c7', '7º A', 'Ciências')] })
  assert.deepEqual(groups.map((g) => [g.className, g.subject, g.students.map((s) => s.student_id).join()]),
    [['7º A', 'Ciências', 'c,d'], ['7º A', 'Matemática', 'b'], ['10º A', 'Ciências', 'a']])
})

test('topThree, histórico e critério', () => {
  assert.deepEqual(topThree([1, 2, 3, 4, 5]), { shown: [1, 2, 3], more: 2 })
  assert.deepEqual(topThree(undefined), { shown: [], more: 0 })
  assert.equal(historyText({ had_intervention: false }), '')
  assert.equal(historyText({ had_intervention: true, intervention_closed_at: '2026-12-29T15:00:00Z' }), 'Já teve intervenção, concluída em 29/12/2026')
  assert.match(pendingHelp({ difficulty_below: 40 }), /abaixo de 40%/)
})
