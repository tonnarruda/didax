import assert from 'node:assert/strict'
import { describe, it } from 'node:test'

import { byName, percentLabel, situation } from './gradebook.js'

describe('situation', () => {
  it('prioriza os alertas e separa a falta de dado', () => {
    assert.equal(situation({ average: 5, attendance: 60, below_grade: true, low_attendance: true }).label, 'Abaixo da média e da frequência')
    assert.equal(situation({ average: 5, attendance: 90, below_grade: true }).tone, 'negative')
    assert.equal(situation({ average: 8, attendance: 70, low_attendance: true }).label, 'Frequência baixa')
    assert.equal(situation({ average: null, attendance: null }).label, 'Sem notas nem chamada')
    assert.equal(situation({ average: null, attendance: 100 }).label, 'Sem notas')
    assert.equal(situation({ average: 7, attendance: null }).tone, 'positive')
  })
})

describe('percentLabel e byName', () => {
  it('formata em pt-BR e ordena com acento', () => {
    assert.equal(percentLabel(87.5), '87,5%')
    assert.equal(percentLabel(100), '100%')
    assert.equal(percentLabel(null), '—')
    const nomes = [{ name: 'Óscar' }, { name: 'Bia' }, { name: 'Ana' }].sort(byName).map((n) => n.name)
    assert.deepEqual(nomes, ['Ana', 'Bia', 'Óscar'])
  })
})

describe('annualLabel', () => {
  it('só dá resultado com o ano fechado', async () => {
    const { annualLabel } = await import('./gradebook.js')
    assert.equal(annualLabel({ complete: false, situation: 'aprovado' }).label, 'Em andamento')
    assert.equal(annualLabel({ complete: true, situation: 'aprovado' }).tone, 'positive')
    assert.equal(annualLabel({ complete: true, situation: 'frequencia_insuficiente' }).label, 'Frequência insuficiente')
    assert.equal(annualLabel(null).label, 'Em andamento')
  })
})
