import assert from 'node:assert/strict'
import { test } from 'node:test'

import { MAX_SLIDES, bodyToSlides, bulletsFromText, changeLayout, isEmptySlide, layoutOf, moveSlide } from './slides.js'

test('MAT-S7: cada bloco do texto vira um slide, primeira linha é o título', () => {
  const body = '# Frações\n- O que é\n- Para que serve\n\nExemplos\n1. Pizza\n2) Chocolate\n\n\n'
  assert.deepEqual(bodyToSlides(body), [
    { title: 'Frações', bullets: ['O que é', 'Para que serve'], notes: '' },
    { title: 'Exemplos', bullets: ['Pizza', 'Chocolate'], notes: '' },
  ])
})

test('MAT-S7: texto vazio não gera slide e o limite é respeitado', () => {
  assert.deepEqual(bodyToSlides('   \n\n '), [])
  const many = Array.from({ length: MAX_SLIDES + 5 }, (_, i) => `Slide ${i}`).join('\n\n')
  assert.equal(bodyToSlides(many).length, MAX_SLIDES)
})

test('MAT-S2: tópicos são um por linha, sem marcador e sem linha vazia', () => {
  assert.deepEqual(bulletsFromText('• Um\n\n- Dois\n  3. Três  \n'), ['Um', 'Dois', 'Três'])
})

test('MAT-S2: mover slide troca com o vizinho e não sai da lista', () => {
  const list = ['a', 'b', 'c']
  assert.deepEqual(moveSlide(list, 1, -1), ['b', 'a', 'c'])
  assert.deepEqual(moveSlide(list, 1, 1), ['a', 'c', 'b'])
  assert.equal(moveSlide(list, 0, -1), list)
  assert.equal(moveSlide(list, 2, 1), list)
})

test('MAT-S3: slide vazio é reconhecido', () => {
  assert.equal(isEmptySlide({ title: ' ', bullets: [' '], notes: '' }), true)
  assert.equal(isEmptySlide({ title: '', bullets: [], notes: 'fala' }), false)
})

test('layouts: trocar para blocos aproveita os tópicos e comparação tem dois lados', () => {
  const slide = { title: 'Causas', bullets: ['Crise', ' ', 'Corte'], notes: 'fala' }
  const cards = changeLayout(slide, 'cards')
  assert.equal(cards.layout, 'cards')
  assert.deepEqual(cards.items, [{ label: '', text: 'Crise' }, { label: '', text: 'Corte' }])
  assert.equal(cards.notes, 'fala')
  assert.equal(changeLayout({ title: 'x', bullets: ['a', 'b', 'c'] }, 'compare').items.length, 2)
  assert.equal(changeLayout({ title: 'x', bullets: [] }, 'compare').items.length, 2)
})

test('layouts: voltar de blocos para tópicos junta rótulo e texto; só quiz guarda gabarito', () => {
  const back = changeLayout({ layout: 'cards', items: [{ label: '1808', text: 'Corte' }, { label: '', text: 'Só texto' }], answer: 2 }, 'bullets')
  assert.deepEqual(back.bullets, ['1808: Corte', 'Só texto'])
  assert.equal(back.answer, 0)
  assert.equal(changeLayout({ layout: 'quiz', bullets: ['a', 'b'], answer: 2 }, 'quiz').answer, 2)
})

test('layouts: slide só com blocos ou citação não é vazio', () => {
  assert.equal(isEmptySlide({ layout: 'cards', items: [{ label: '', text: ' ' }] }), true)
  assert.equal(isEmptySlide({ layout: 'cards', items: [{ label: '1808', text: '' }] }), false)
  assert.equal(isEmptySlide({ layout: 'quote', quote: 'Fico' }), false)
  assert.equal(layoutOf({}), 'bullets')
})
