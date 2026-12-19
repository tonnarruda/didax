// Paginação das listas (grades) do app: 10 itens por padrão, com 20 e 50 como opção.

export const PAGE_SIZES = [10, 20, 50]
export const DEFAULT_PAGE_SIZE = PAGE_SIZES[0]

/** Tamanho válido ou o padrão (valor salvo antigo/corrompido cai no padrão). */
export function normalizePageSize(value) {
  const n = Number(value)
  return PAGE_SIZES.includes(n) ? n : DEFAULT_PAGE_SIZE
}

export function pageCount(total, size) {
  return Math.max(1, Math.ceil(Math.max(0, total) / normalizePageSize(size)))
}

/** Página dentro de [1, pageCount]: a lista pode encolher depois de um filtro ou exclusão. */
export function clampPage(page, total, size) {
  const n = Math.floor(Number(page)) || 1
  return Math.min(Math.max(1, n), pageCount(total, size))
}

/** Fatia da página atual e o intervalo "de–até" (1-based) para o rodapé. */
export function paginate(items, page, size) {
  const list = items ?? []
  const s = normalizePageSize(size)
  const p = clampPage(page, list.length, s)
  const start = (p - 1) * s
  const pageItems = list.slice(start, start + s)
  return {
    page: p,
    size: s,
    total: list.length,
    pages: pageCount(list.length, s),
    offset: start,
    from: pageItems.length ? start + 1 : 0,
    to: start + pageItems.length,
    items: pageItems,
  }
}

/**
 * Botões de página com reticências: sempre a primeira, a última e as vizinhas
 * da atual. Ex.: (6, 12) → [1, '…', 5, 6, 7, '…', 12].
 */
export function pageButtons(page, pages) {
  if (pages <= 7) return Array.from({ length: pages }, (_, i) => i + 1)
  const out = [1]
  const lo = Math.max(2, Math.min(page - 1, pages - 4))
  const hi = Math.min(pages - 1, Math.max(page + 1, 5))
  if (lo > 2) out.push('…')
  for (let i = lo; i <= hi; i++) out.push(i)
  if (hi < pages - 1) out.push('…')
  out.push(pages)
  return out
}
