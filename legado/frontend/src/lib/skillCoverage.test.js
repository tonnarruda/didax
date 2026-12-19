import assert from 'node:assert/strict'
import { test } from 'node:test'

import { missingSkillPositions, missingSkillsNotice } from './skillCoverage.js'

test('lista as posições das questões sem habilidade, ignorando códigos em branco', () => {
  const items = [
    { skill_codes: ['EF05MA03'] },
    { skill_codes: [] },
    {},
    { skill_codes: ['  '] },
  ]
  assert.deepEqual(missingSkillPositions(items), [2, 3, 4])
})

test('aviso no singular, no plural e vazio', () => {
  assert.equal(missingSkillsNotice([{ skill_codes: ['EF05MA03'] }]), '')
  assert.equal(
    missingSkillsNotice([{ skill_codes: ['EF05MA03'] }, { skill_codes: [] }]),
    'A questão 2 não tem habilidade BNCC e fica fora do resultado por habilidade.',
  )
  assert.equal(
    missingSkillsNotice([{}, { skill_codes: [] }]),
    'As questões 1, 2 não têm habilidade BNCC e ficam fora do resultado por habilidade.',
  )
})
