import assert from 'node:assert/strict'
import { test } from 'node:test'

import {
  acceptAllSuggestions, acceptSuggestion, addChoice, addSkill, cleanItem, dismissSuggestion, editChoice, itemProblems, markAnswer, removeChoice,
  pendingSuggestionCount, removeSkill, setType, tfValue,
} from './questionEdit.js'

const mcq = { prompt: 'Quantas palmas?', type: 'mcq', choices: ['1', '2', '3'], answer: '2', points: 1, skill_codes: [] }

test('editar a alternativa correta leva o gabarito junto; outra alternativa não', () => {
  assert.equal(editChoice(mcq, 1, 'duas').answer, 'duas')
  assert.equal(editChoice(mcq, 0, 'uma').answer, '2')
})

test('remover a alternativa correta deixa o gabarito em aberto', () => {
  const out = removeChoice(mcq, 1)
  assert.deepEqual(out.choices, ['1', '3'])
  assert.equal(out.answer, '')
  assert.deepEqual(itemProblems(out), ['Marque a alternativa correta.'])
  assert.equal(removeChoice(mcq, 0).answer, '2')
})

test('marcar e adicionar alternativa', () => {
  assert.equal(markAnswer(mcq, 2).answer, '3')
  assert.deepEqual(addChoice(mcq).choices, ['1', '2', '3', ''])
})

test('troca de tipo aproveita o que serve', () => {
  const open = setType(mcq, 'open')
  assert.deepEqual(open.choices, [])
  assert.equal(open.answer, '2')
  const tf = setType({ ...mcq, answer: 'true' }, 'true_false')
  assert.equal(tf.answer, 'true')
  assert.equal(setType(mcq, 'true_false').answer, '')
  const fromOpen = setType({ prompt: 'x', type: 'open', choices: [], answer: 'livre', points: 1 }, 'mcq')
  assert.deepEqual(fromOpen.choices, ['', '', '', ''])
  assert.equal(fromOpen.answer, '')
})

test('itemProblems aponta o que o servidor recusaria', () => {
  assert.deepEqual(itemProblems(mcq), [])
  assert.deepEqual(itemProblems({ ...mcq, prompt: ' ' }), ['Escreva o enunciado.'])
  assert.deepEqual(itemProblems({ ...mcq, choices: ['2', ''], answer: '2' }), ['Preencha ao menos duas alternativas.'])
  assert.deepEqual(itemProblems({ ...mcq, choices: ['2', '2'], answer: '2' }), ['Há alternativas repetidas.'])
  assert.deepEqual(itemProblems({ ...mcq, type: 'true_false', choices: [], answer: '' }), ['Marque se a afirmação é verdadeira ou falsa.'])
  assert.deepEqual(itemProblems({ ...mcq, points: 0 }), ['O peso precisa ser maior que zero.'])
  assert.deepEqual(itemProblems({ prompt: 'x', type: 'open', choices: [], answer: '', points: 1 }), [])
})

test('cleanItem tira alternativas vazias e espaços', () => {
  const out = cleanItem({ ...mcq, prompt: ' P ', choices: [' 1 ', '', '2'], answer: '2' })
  assert.equal(out.prompt, 'P')
  assert.deepEqual(out.choices, ['1', '2'])
})

test('BNCC: maiúsculo, sem repetir, vários de uma vez; remover', () => {
  const a = addSkill(mcq, 'ei03ef01, EI03EF09')
  assert.deepEqual(a.skill_codes, ['EI03EF01', 'EI03EF09'])
  assert.equal(addSkill(a, 'EI03EF01'), a)
  assert.deepEqual(removeSkill(a, 'EI03EF01').skill_codes, ['EI03EF09'])
})

test('V/F: aceita o formato das provas antigas ("Verdadeiro"/"Falso")', () => {
  assert.equal(tfValue('Verdadeiro'), 'true')
  assert.equal(tfValue('falso'), 'false')
  assert.equal(tfValue('talvez'), '')
  const old = { prompt: 'x', type: 'true_false', choices: ['Verdadeiro', 'Falso'], answer: 'Falso', points: 1 }
  assert.deepEqual(itemProblems(old), [])
  assert.deepEqual(cleanItem(old).choices, ['Verdadeiro', 'Falso'])
})

test('aceitar sugestão da IA move para as habilidades; descartar só tira (F1-17)', () => {
  const item = { skill_codes: ['EF05MA02'], suggested_skill_codes: ['EF05MA03', 'EF05MA04'] }
  assert.deepEqual(acceptSuggestion(item, 'EF05MA03'), { skill_codes: ['EF05MA02', 'EF05MA03'], suggested_skill_codes: ['EF05MA04'] })
  assert.deepEqual(dismissSuggestion(item, 'EF05MA04'), { skill_codes: ['EF05MA02'], suggested_skill_codes: ['EF05MA03'] })
  assert.deepEqual(acceptSuggestion({ skill_codes: ['X'], suggested_skill_codes: ['X'] }, 'X'), { skill_codes: ['X'], suggested_skill_codes: [] })
  assert.equal(item.suggested_skill_codes.length, 2, 'não muta o item original')
})

test('aceitar todas confirma as sugestões sem repetir código e esvazia a lista', () => {
  const item = { skill_codes: ['EF05MA03'], suggested_skill_codes: ['EF05MA03', 'EF05MA04'] }
  const out = acceptAllSuggestions(item)
  assert.deepEqual(out.skill_codes, ['EF05MA03', 'EF05MA04'])
  assert.deepEqual(out.suggested_skill_codes, [])
  assert.deepEqual(acceptAllSuggestions({ skill_codes: ['X'] }).skill_codes, ['X'])
})

test('conta as sugestões pendentes da prova inteira', () => {
  assert.equal(pendingSuggestionCount([{ suggested_skill_codes: ['A', 'B'] }, {}, { suggested_skill_codes: ['C'] }]), 3)
  assert.equal(pendingSuggestionCount(undefined), 0)
})
