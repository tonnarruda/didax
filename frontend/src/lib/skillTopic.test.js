import assert from 'node:assert/strict'
import test from 'node:test'

import { skillTopic } from './skillTopic.js'

test('assunto: um recorte do texto oficial, sem os verbos', () => {
  const cases = {
    'Resolver e elaborar problemas de multiplicação e divisão com números naturais e com números racionais cuja representação decimal é finita, utilizando estratégias diversas.': 'Multiplicação e divisão com números naturais e com números racionais',
    'Resolver e elaborar problemas que envolvam porcentagens, como os que lidam com acréscimos e decréscimos simples.': 'Porcentagens',
    'Resolver e elaborar problemas que envolvam cálculos (mentais ou escritos, exatos ou aproximados) com números naturais, por meio de estratégias variadas.': 'Cálculos com números naturais',
    'Ler e compreender, com autonomia, cartas pessoais e diários, com expressão de sentimentos.': 'Cartas pessoais e diários',
    'Escrever palavras, frases, textos curtos nas formas imprensa e cursiva.': 'Palavras, frases, textos curtos nas formas imprensa e cursiva',
    'Identificar as relações entre os indivíduos e a natureza e discutir o significado do nomadismo.': 'Relações entre os indivíduos e a natureza',
  }
  for (const [text, want] of Object.entries(cases)) assert.equal(skillTopic(text), want)
})

test('assunto: sem recorte claro, o começo da descrição', () => {
  assert.equal(skillTopic('Atuar de forma fundamentada, ética e crítica.'), 'Atuar de forma fundamentada, ética e crítica')
  assert.equal(skillTopic(''), '')
  assert.equal(skillTopic(undefined), '')
})
