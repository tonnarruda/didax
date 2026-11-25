/**
 * Slides de material: funções puras usadas pelo editor e pela apresentação.
 * Formato igual ao da API: { title, bullets: string[], notes }.
 */

export const MAX_SLIDES = 60

export const blankSlide = () => ({ title: '', bullets: [], notes: '' })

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

/** Slide sem título, sem tópicos e sem notas: o backend descarta ao salvar. */
export const isEmptySlide = (slide) =>
  !String(slide?.title ?? '').trim() && !(slide?.bullets ?? []).some((b) => String(b).trim()) && !String(slide?.notes ?? '').trim()
