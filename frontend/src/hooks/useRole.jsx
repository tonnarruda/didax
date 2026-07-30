import { useMemo } from 'react'
import { useLocation } from 'react-router-dom'

import { isCoordinatorPath } from '../api/client.js'

function roleFromPath(pathname) {
  const isCoordinator = isCoordinatorPath(pathname)
  const basePath = isCoordinator ? '/coordenador' : ''
  return {
    isCoordinator,
    readOnly: isCoordinator,
    basePath,
    href: (path) => {
      const clean = path.startsWith('/') ? path : `/${path}`
      if (!isCoordinator) return clean
      if (clean === '/') return '/coordenador'
      return `/coordenador${clean}`
    },
  }
}

/**
 * Papel/área atual (professor vs coordenador), sempre derivado da URL.
 * Não depende de Provider — seguro em qualquer rota sob o Router.
 */
export function useRole() {
  const { pathname } = useLocation()
  return useMemo(() => roleFromPath(pathname), [pathname])
}

/** Mantido por compatibilidade; o papel vem da URL via useRole. */
export function RoleProvider({ children }) {
  return children
}

/** Atalho: área do coordenador é somente leitura para mutações. */
export function useReadOnly() {
  return useRole().readOnly
}
