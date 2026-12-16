import { test } from 'node:test'
import assert from 'node:assert/strict'
import { bnccNotice } from './bnccNotice.js'

const ctx = { subject: 'Ciências', grade: '6º ano', theme: 'Ciclo da água' }

test('todas com habilidade: sem aviso', () => {
  assert.equal(bnccNotice([{ skill_codes: ['EF06MA07'] }], ctx), null)
})

test('todas sem habilidade: diz quantas e por quê', () => {
  const msg = bnccNotice([{ skill_codes: [] }, { skill_codes: null }, {}], ctx)
  assert.match(msg, /As 3 questões ficaram sem habilidade BNCC/)
  assert.match(msg, /a BNCC de Ciências do 6º ano não tem habilidade sobre "Ciclo da água"/)
  assert.match(msg, /Sem habilidade BNCC/)
})

test('parte sem habilidade: conta sobre o total', () => {
  assert.match(bnccNotice([{ skill_codes: ['EF06CI01'] }, { skill_codes: [] }], ctx), /1 de 2 questões ficaram/)
})

test('sem habilidade mas com sugestão: pede para conferir', () => {
  const msg = bnccNotice([{ skill_codes: [], suggested_skill_codes: ['EF06CI01'] }, { skill_codes: [] }], ctx)
  assert.match(msg, /As 2 questões ficaram sem habilidade BNCC/)
  assert.match(msg, /sugeriu uma habilidade próxima em 1 delas: confira antes de aceitar/)
})
