// Menu lateral pelo papel na escola ativa (SPEC-005 BR-56, D-39). O menu só
// esconde o que o papel não usa; quem decide a permissão é sempre o backend.

const ITEMS = [
  { id: 'inicio', label: 'Início', to: '/', icon: 'home', roles: ['TEACHER', 'COORDINATOR', 'SCHOOL_ADMIN'] },
  { id: 'planos', label: 'Planos de aula', to: '/planos', icon: 'file', roles: ['TEACHER', 'COORDINATOR', 'SCHOOL_ADMIN'] },
  { id: 'turmas', label: 'Turmas', to: '/turmas', icon: 'grid', roles: ['TEACHER', 'COORDINATOR', 'SCHOOL_ADMIN'] },
  { id: 'equipe', label: 'Equipe', to: '/equipe', icon: 'users', roles: ['COORDINATOR', 'SCHOOL_ADMIN'] },
  { id: 'creditos', label: 'Créditos de IA', to: '/creditos', icon: 'coins', roles: ['COORDINATOR', 'SCHOOL_ADMIN'] },
  { id: 'escola', label: 'Escola', to: '/escola', icon: 'building', roles: ['SCHOOL_ADMIN'] },
]

/** Itens do menu para o papel (vazio para papel desconhecido). */
export function navItems(role) {
  return ITEMS.filter((i) => i.roles.includes(role)).map(({ roles: _roles, ...item }) => item)
}

/** O item está ativo na rota? Início só na raiz; os outros também nas sub-rotas. */
export function isActive(item, pathname) {
  if (item.to === '/') return pathname === '/'
  return pathname === item.to || pathname.startsWith(`${item.to}/`)
}

/** Quem vê a carteira completa e o extrato (SPEC-004 FR-59). */
export function seesFullWallet(role) {
  return role === 'COORDINATOR' || role === 'SCHOOL_ADMIN'
}
