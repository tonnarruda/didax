import { useEffect, useState } from 'react'

import { DEFAULT_PAGE_SIZE, normalizePageSize, paginate } from '../lib/pagination.js'

const STORAGE_KEY = 'didax.pageSize'

/** Itens por página escolhidos pela pessoa: vale para todas as listas deste navegador. */
export function readPageSize() {
  try {
    return normalizePageSize(window.localStorage.getItem(STORAGE_KEY))
  } catch {
    return DEFAULT_PAGE_SIZE
  }
}

function savePageSize(size) {
  try {
    window.localStorage.setItem(STORAGE_KEY, String(size))
  } catch {
    // Armazenamento bloqueado: a escolha vale só até recarregar.
  }
}

/** Tamanho de página compartilhado, para listas que paginam no servidor. */
export function usePageSize() {
  const [size, setSize] = useState(readPageSize)
  const change = (next) => {
    const s = normalizePageSize(next)
    savePageSize(s)
    setSize(s)
  }
  return [size, change]
}

/**
 * Paginação no navegador de uma lista já carregada. `resetKey` muda quando os
 * filtros mudam, e aí a lista volta para a página 1.
 */
export function usePagination(items, resetKey = '') {
  const [size, setSize] = usePageSize()
  const [page, setPage] = useState(1)

  useEffect(() => {
    setPage(1)
  }, [resetKey])

  const view = paginate(items, page, size)
  return {
    ...view,
    setPage,
    setSize: (next) => {
      setSize(next)
      setPage(1)
    },
  }
}
