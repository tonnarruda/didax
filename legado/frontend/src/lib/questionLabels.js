/**
 * Rótulos de questão e de prova usados no editor, no banco, na lista de
 * avaliações e na prova do aluno. Funções puras: testadas em
 * questionLabels.test.js.
 */

const TYPE_LABEL = {
  mcq: 'Múltipla escolha',
  true_false: 'Verdadeiro ou falso',
  open: 'Discursiva',
}

/** Nome do tipo de questão no vocabulário da escola. */
export function questionTypeLabel(type) {
  return TYPE_LABEL[type] ?? 'Discursiva'
}

/** Número com vírgula decimal, sem zeros sobrando: 1 → "1", 1.5 → "1,5". */
export function decimalLabel(value) {
  const n = Number(value)
  if (!Number.isFinite(n)) return '0'
  return String(Math.round(n * 100) / 100).replace('.', ',')
}

/** "1 ponto", "1,5 pontos", "2 pontos": singular só no 1, como a escola escreve. */
export function pointsLabel(value) {
  const n = Number(value)
  return `${decimalLabel(n)} ${n === 1 ? 'ponto' : 'pontos'}`
}

/** Alternativas curtas cabem em duas colunas (até 32 caracteres cada). */
export function shortChoices(choices = []) {
  return choices.length >= 2 && choices.every((c) => String(c).trim().length <= 32)
}

/** "1 questão" / "8 questões". */
export function questionCountLabel(n) {
  return `${n} ${n === 1 ? 'questão' : 'questões'}`
}

/**
 * Composição da prova por tipo, na ordem fixa objetiva → discursiva, sem os
 * tipos ausentes: "5 múltipla escolha · 2 V ou F · 1 discursiva".
 */
export function compositionLabel(items = []) {
  const count = { mcq: 0, true_false: 0, open: 0 }
  for (const item of items) {
    const t = item?.type in count ? item.type : 'open'
    count[t] += 1
  }
  const parts = []
  if (count.mcq) parts.push(`${count.mcq} múltipla escolha`)
  if (count.true_false) parts.push(`${count.true_false} V ou F`)
  if (count.open) parts.push(`${count.open} ${count.open === 1 ? 'discursiva' : 'discursivas'}`)
  return parts.join(' · ')
}

/** Soma dos pontos, ignorando valor inválido. */
export function totalPoints(items = []) {
  return items.reduce((sum, item) => sum + (Number(item?.points) || 0), 0)
}

/**
 * Questões na ordem que o aluno vê (prova embaralhada): devolve
 * [{ item, index, number }], onde index é a posição original (a resposta é
 * gravada por ela) e number é o número mostrado ao aluno. Sem ordem válida,
 * ou com ordem que não é permutação das questões, cai na ordem da prova:
 * melhor a ordem original do que esconder ou repetir uma questão.
 */
export function studentOrder(items = [], order) {
  const original = items.map((item, index) => ({ item, index, number: index + 1 }))
  if (!Array.isArray(order) || order.length !== items.length) return original
  const seen = new Set()
  for (const i of order) {
    if (!Number.isInteger(i) || i < 0 || i >= items.length || seen.has(i)) return original
    seen.add(i)
  }
  return order.map((i, pos) => ({ item: items[i], index: i, number: pos + 1 }))
}
