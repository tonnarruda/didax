import { test } from 'node:test'
import assert from 'node:assert/strict'

import { cnpjDigits, formatCNPJ, validCNPJ } from './cnpj.js'

test('formata e limpa', () => {
  assert.equal(formatCNPJ('11222333000181'), '11.222.333/0001-81')
  assert.equal(formatCNPJ('11.222.333/0001-81'), '11.222.333/0001-81')
  assert.equal(formatCNPJ('1122'), '11.22')
  assert.equal(formatCNPJ(''), '')
  assert.equal(cnpjDigits('11.222.333/0001-8199'), '11222333000181')
})

// Os mesmos casos do e2e da SPEC-003 (AC-43).
test('verificadores', () => {
  assert.ok(validCNPJ('11.222.333/0001-81'))
  assert.ok(!validCNPJ('11.222.333/0001-80'))
  assert.ok(!validCNPJ('11111111111111'))
  assert.ok(!validCNPJ('1122233300018'))
  // 0000…0 passa nos verificadores; só a regra dos dígitos repetidos o recusa
  assert.ok(!validCNPJ('00000000000000'))
  // verificador 0 (resto da divisão menor que 2)
  assert.ok(validCNPJ('11.222.333/0005-05'))
  assert.ok(!validCNPJ('11.222.333/0005-15'))
})
