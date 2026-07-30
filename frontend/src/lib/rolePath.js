/** Rotas e prefixos da área do coordenador (puro — testável sem DOM). */

/** Indica se a URL atual é da área do coordenador. */
export function isCoordinatorPath(pathname = '') {
  return pathname === '/coordenador' || pathname.startsWith('/coordenador/')
}

/**
 * Monta href absoluto da área atual.
 * @param {boolean} isCoordinator
 * @param {string} path
 */
export function hrefForRole(isCoordinator, path) {
  const clean = path.startsWith('/') ? path : `/${path}`
  if (!isCoordinator) return clean
  if (clean === '/') return '/coordenador'
  return `/coordenador${clean}`
}

/**
 * Papel/área derivados do pathname (sem React).
 * @param {string} pathname
 */
export function roleFromPath(pathname = '') {
  const isCoordinator = isCoordinatorPath(pathname)
  return {
    isCoordinator,
    readOnly: isCoordinator,
    basePath: isCoordinator ? '/coordenador' : '',
    href: (path) => hrefForRole(isCoordinator, path),
  }
}

/** CTA "Aprovar" só na área coordenador e plano em rascunho. */
export function showApproveAction(readOnly, status) {
  return Boolean(readOnly) && status === 'draft'
}
