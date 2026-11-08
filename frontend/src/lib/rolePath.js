/** Rotas e prefixos por área (professor / coordenador / aluno) — puro, testável sem DOM. */

/** Indica se a URL atual é da área do coordenador. */
export function isCoordinatorPath(pathname = '') {
  return pathname === '/coordenador' || pathname.startsWith('/coordenador/')
}

/** Indica se a URL atual é da área do aluno. */
export function isStudentPath(pathname = '') {
  return pathname === '/aluno' || pathname.startsWith('/aluno/')
}

/**
 * Área derivada do pathname.
 * @param {string} pathname
 * @returns {'professor'|'coordenador'|'aluno'}
 */
export function areaFromPath(pathname = '') {
  if (isStudentPath(pathname)) return 'aluno'
  if (isCoordinatorPath(pathname)) return 'coordenador'
  return 'professor'
}

/**
 * Monta href absoluto da área atual.
 * @param {boolean|'professor'|'coordenador'|'aluno'} areaOrIsCoordinator
 * @param {string} path
 */
export function hrefForRole(areaOrIsCoordinator, path) {
  const clean = path.startsWith('/') ? path : `/${path}`
  let area = 'professor'
  if (areaOrIsCoordinator === true || areaOrIsCoordinator === 'coordenador') {
    area = 'coordenador'
  } else if (areaOrIsCoordinator === 'aluno') {
    area = 'aluno'
  }
  const prefix = area === 'coordenador' ? '/coordenador' : area === 'aluno' ? '/aluno' : ''
  if (!prefix) return clean
  if (clean === '/') return prefix
  return `${prefix}${clean}`
}

/**
 * Papel/área derivados do pathname (sem React).
 * @param {string} pathname
 */
export function roleFromPath(pathname = '') {
  const area = areaFromPath(pathname)
  const isCoordinator = area === 'coordenador'
  const isStudent = area === 'aluno'
  return {
    area,
    isCoordinator,
    isStudent,
    readOnly: isCoordinator || isStudent,
    basePath: isStudent ? '/aluno' : isCoordinator ? '/coordenador' : '',
    href: (path) => hrefForRole(area, path),
  }
}

/**
 * CTA "Aprovar" só na área coordenador, em rascunho que o professor enviou
 * (BACKLOG P0-4: a API recusa aprovar o que não foi enviado).
 */
export function showApproveAction(isCoordinator, status, submittedAt) {
  return Boolean(isCoordinator) && status === 'draft' && Boolean(submittedAt)
}
