/**
 * Slides de material: funções puras usadas pelo editor e pela apresentação.
 * Formato igual ao da API: { layout, kicker, title, bullets: string[],
 * items: {label, text}[], quote, source, answer, notes }. Slide sem layout é
 * de tópicos (formato anterior aos layouts).
 */

export const MAX_SLIDES = 60
export const MAX_SLIDE_ITEMS = 6

/** Layouts na ordem do seletor do editor. */
export const LAYOUTS = [
  { value: 'bullets', label: 'Tópicos' },
  { value: 'cover', label: 'Capa' },
  { value: 'cards', label: 'Blocos numerados' },
  { value: 'compare', label: 'Comparação' },
  { value: 'quote', label: 'Citação' },
  { value: 'quiz', label: 'Pergunta para a turma' },
]

/** Temas na ordem do seletor. As cores ficam em Slides.css e no export do backend. */
export const THEMES = [
  { value: 'classico', label: 'Clássico' },
  { value: 'escuro', label: 'Escuro' },
  { value: 'ceu', label: 'Céu' },
  { value: 'natureza', label: 'Natureza' },
]

export const layoutOf = (slide) => slide?.layout || 'bullets'

export const blankSlide = (layout = 'bullets') => ({
  layout, kicker: '', title: '', bullets: [], items: [], quote: '', source: '', answer: 0, notes: '',
})

const blankItem = () => ({ label: '', text: '' })

/**
 * Troca o layout sem perder texto: tópicos viram blocos (e vice-versa) e
 * comparação começa com dois lados. O que o layout novo não usa fica guardado
 * no objeto e o backend descarta ao salvar.
 */
export function changeLayout(slide, layout) {
  const next = { ...blankSlide(layout), ...slide, layout }
  const bullets = (slide.bullets ?? []).filter((b) => String(b).trim())
  const items = (slide.items ?? []).filter((i) => String(i.label).trim() || String(i.text).trim())
  if ((layout === 'cards' || layout === 'compare') && items.length === 0) {
    next.items = bullets.length ? bullets.map((b) => ({ label: '', text: b })) : [blankItem(), blankItem()]
    if (layout === 'compare') next.items = [...next.items, blankItem(), blankItem()].slice(0, 2)
  }
  if ((layout === 'bullets' || layout === 'quiz' || layout === 'cover') && bullets.length === 0 && items.length) {
    next.bullets = items.map((i) => [i.label, i.text].filter((t) => String(t).trim()).join(': '))
  }
  if (layout !== 'quiz') next.answer = 0
  return next
}

/** Tópicos a partir do texto da caixa: um por linha, sem marcador nem linha vazia. */
export function bulletsFromText(text) {
  return String(text ?? '')
    .split('\n')
    .map((line) => line.replace(/^\s*(?:[-•*]|\d+[.)])\s+/, '').trim())
    .filter(Boolean)
}

/**
 * Converte o texto de um material antigo em slides (MAT-S7): cada bloco
 * separado por linha em branco vira um slide, a primeira linha é o título e
 * as demais são os tópicos.
 */
export function bodyToSlides(body) {
  return String(body ?? '')
    .split(/\n\s*\n/)
    .map((block) => block.split('\n').map((line) => line.trim()).filter(Boolean))
    .filter((lines) => lines.length > 0)
    .slice(0, MAX_SLIDES)
    .map(([first, ...rest]) => ({
      title: first.replace(/^#+\s*/, '').replace(/^\s*(?:[-•*]|\d+[.)])\s+/, ''),
      bullets: bulletsFromText(rest.join('\n')),
      notes: '',
    }))
}

/** Move o slide `index` uma posição para cima (-1) ou para baixo (+1). */
export function moveSlide(slides, index, step) {
  const target = index + step
  if (target < 0 || target >= slides.length) return slides
  const next = [...slides]
  ;[next[index], next[target]] = [next[target], next[index]]
  return next
}

const filled = (value) => Boolean(String(value ?? '').trim())

/** Slide sem nenhum texto: o backend descarta ao salvar. */
export const isEmptySlide = (slide) =>
  !filled(slide?.title) &&
  !(slide?.bullets ?? []).some(filled) &&
  !(slide?.items ?? []).some((item) => filled(item?.label) || filled(item?.text)) &&
  !filled(slide?.quote) &&
  !filled(slide?.notes)

/** Linhas preenchidas, sem espaços nas pontas. */
export const filledLines = (lines) => (lines ?? []).map((line) => String(line).trim()).filter(Boolean)
