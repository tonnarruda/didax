/** Rotas e prefixos por área (professor / coordenador / aluno) — puro, testável sem DOM. */

/** Indica se a URL atual é da área do coordenador. */
export function isCoordinatorPath(pathname = '') {
  return pathname === '/coordenador' || pathname.startsWith('/coordenador/')
}

/** Indica se a URL atual é da área da direção (F1-01). */
export function isDirectorPath(pathname = '') {
  return pathname === '/diretor' || pathname.startsWith('/diretor/')
}

/** Indica se a URL atual é da área do aluno. */
export function isStudentPath(pathname = '') {
  return pathname === '/aluno' || pathname.startsWith('/aluno/')
}

/** Indica se a URL atual é do portal dos responsáveis (F4-02). */
export function isGuardianPath(pathname = '') {
  return pathname === '/responsavel' || pathname.startsWith('/responsavel/')
}

/**
 * Área derivada do pathname.
 * @param {string} pathname
 * @returns {'professor'|'coordenador'|'aluno'}
 */
export function areaFromPath(pathname = '') {
  if (isStudentPath(pathname)) return 'aluno'
  if (isGuardianPath(pathname)) return 'responsavel'
  if (isCoordinatorPath(pathname)) return 'coordenador'
  if (isDirectorPath(pathname)) return 'diretor'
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
  } else if (areaOrIsCoordinator === 'diretor') {
    area = 'diretor'
  }
  const prefix = { coordenador: '/coordenador', aluno: '/aluno', diretor: '/diretor' }[area] ?? ''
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
  const isDirector = area === 'diretor'
  return {
    area,
    isCoordinator,
    isStudent,
    isDirector,
    readOnly: isCoordinator || isStudent || isDirector,
    basePath: { coordenador: '/coordenador', aluno: '/aluno', diretor: '/diretor' }[area] ?? '',
    href: (path) => hrefForRole(area, path),
  }
}

/** CTA "Aprovar" só na área coordenador e plano em rascunho. */
export function showApproveAction(isCoordinator, status) {
  return Boolean(isCoordinator) && status === 'draft'
}
