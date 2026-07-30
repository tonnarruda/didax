import { createContext, useContext, useMemo } from 'react'
import { useLocation } from 'react-router-dom'

import { isCoordinatorPath } from '../api/client.js'

const RoleContext = createContext({
  isCoordinator: false,
  readOnly: false,
  basePath: '',
  href: (path) => path,
})

/** Provedor de papel/área (professor vs coordenador) baseado na URL. */
export function RoleProvider({ children }) {
  const { pathname } = useLocation()
  const value = useMemo(() => {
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
  }, [pathname])
  return <RoleContext.Provider value={value}>{children}</RoleContext.Provider>
}

/** Acesso ao papel/área atual. */
export function useRole() {
  return useContext(RoleContext)
}

/** Atalho: área do coordenador é somente leitura para mutações. */
export function useReadOnly() {
  return useRole().readOnly
}
