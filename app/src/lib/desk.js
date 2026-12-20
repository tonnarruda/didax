/** Regras de tela da home, da busca e da dica do dia. */

export function canSearch(role, support = false) {
  return support || role === 'professor' || role === 'coordenador' || role === 'administrador'
}

export function canSeeTip(role, support = false) {
  return support || role === 'professor' || role === 'coordenador' || role === 'administrador'
}

export function searchPlaceholder(role, support = false) {
  if (!canSearch(role, support)) return ''
  return 'Buscar planos, avaliações, materiais…'
}

/** A busca do topo cai na Biblioteca, como no legado. */
export function searchHref(query) {
  const text = String(query ?? '').trim()
  return text ? `/biblioteca?q=${encodeURIComponent(text)}` : '/biblioteca'
}

export function kindLabel(kind) {
  if (kind === 'assessment') return 'Avaliação'
  if (kind === 'material') return 'Material'
  return 'Plano de aula'
}

/** Layout da home no mesmo recorte do legado. */
export function homeLayout(role, support = false) {
  if (support) {
    if (role === 'diretor') return 'director'
    if (role === 'coordenador') return 'coordinator'
    return 'teacher'
  }
  if (role === 'professor') return 'teacher'
  if (role === 'coordenador' || role === 'administrador') return 'coordinator'
  if (role === 'diretor') return 'director'
  if (role === 'aluno') return 'student'
  return 'teacher'
}
