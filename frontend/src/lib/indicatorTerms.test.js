import assert from 'node:assert/strict'
import { readFileSync, readdirSync } from 'node:fs'
import { test } from 'node:test'

import { VARIANTS, kpis } from './indicators.js'
import { belowCut, explain, isSmallSample } from './indicatorTerms.js'

test('a coluna mostra o corte da escola', () => {
  assert.equal(belowCut(6), 'Abaixo de 6,0')
  assert.equal(belowCut(7.5), 'Abaixo de 7,5')
  assert.equal(belowCut(undefined), 'Abaixo de 6,0')
})

// F04-2: fora do Letramento, "em atenção" não volta para a tela.
test('nenhum texto de indicador diz só "em atenção"', () => {
  const src = new URL('../', import.meta.url)
  const skip = /(^|\/)(literacy\/|Literacy|Writing|Fluency|studentWork|fluency)|\.test\.js$/
  const files = readdirSync(src, { recursive: true }).map(String).filter((f) => /\.jsx?$/.test(f) && !skip.test(f))
  assert.ok(files.includes('pages/RadarOverviewPage.jsx') && files.length > 100)
  const bad = []
  for (const f of files) {
    const code = readFileSync(new URL(f, src), 'utf8').replace(/\/\*[\s\S]*?\*\//g, '').replace(/(^|\s)\/\/.*$/gm, '')
    for (const line of code.split('\n')) {
      if (/(em|pede|pedem|precisam? de) atenção/i.test(line)) bad.push(`${f}: ${line.trim()}`)
    }
  }
  assert.deepEqual(bad, [])
})

test('todo cartão do painel tem explicação e a de nota diz o corte', () => {
  for (const v of VARIANTS) for (const k of kpis(v, { overview: {} })) assert.ok(explain(k.id), `${v}: ${k.id} sem explicação`)
  assert.match(explain('attention', { minGrade: 7 }), /abaixo de 7,0/)
  assert.match(explain('difficulty', { criteria: { difficulty_below: 40, min_questions: 4, min_assessments: 3 } }), /40%.*4 questões em 3/)
  assert.equal(explain('xpto'), '')
})

test('amostra pequena: usa o corte da API; zero alunos não é amostra', () => {
  assert.equal(isSmallSample(4, 5), true)
  assert.equal(isSmallSample(5, 5), false)
  assert.equal(isSmallSample(0, 5), false)
  assert.equal(isSmallSample(2, undefined), false)
  const small = (n) => kpis('director', { small_sample: 5, overview: { students: n } }).filter((k) => k.small).map((k) => k.id)
  assert.deepEqual(small(4), ['average', 'attention'])
  assert.deepEqual(small(5), [])
})
