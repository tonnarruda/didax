// Navegação por teclado sem DOM (SPEC-005 NF-15): o foco preso do modal e o
// foco que anda pelas setas em menus e abas.

/** Seletor dos elementos que recebem foco pelo Tab. */
export const FOCUSABLE =
  'a[href], button:not([disabled]), input:not([disabled]):not([type="hidden"]), select:not([disabled]), ' +
  'textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'

/**
 * Próximo índice do foco preso: Tab no último volta ao primeiro, Shift+Tab no
 * primeiro vai ao último. current -1 (foco fora da lista) entra pela ponta.
 * Devolve -1 com a lista vazia.
 */
export function trapIndex(count, current, backwards) {
  if (count <= 0) return -1
  if (current < 0) return backwards ? count - 1 : 0
  if (backwards) return current === 0 ? count - 1 : current - 1
  return current === count - 1 ? 0 : current + 1
}

/**
 * Índice depois de uma tecla em menus e abas (roving focus). Itens
 * desabilitados são pulados. Devolve null para tecla que não move.
 */
export function rovingIndex(key, current, disabled, orientation = 'vertical') {
  const count = disabled.length
  const enabled = disabled.map((d, i) => (d ? -1 : i)).filter((i) => i >= 0)
  if (enabled.length === 0) return null
  const next = orientation === 'vertical' ? 'ArrowDown' : 'ArrowRight'
  const prev = orientation === 'vertical' ? 'ArrowUp' : 'ArrowLeft'
  switch (key) {
    case 'Home':
      return enabled[0]
    case 'End':
      return enabled[enabled.length - 1]
    case next:
    case prev: {
      const step = key === next ? 1 : -1
      for (let i = 1; i <= count; i++) {
        const cand = (((current + step * i) % count) + count) % count
        if (!disabled[cand]) return cand
      }
      return null
    }
    default:
      return null
  }
}
