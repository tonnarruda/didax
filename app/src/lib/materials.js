/** Regras de tela dos materiais. */

export function canManageMaterials(role, support = false) {
  return support || role === 'professor' || role === 'coordenador' || role === 'administrador'
}

export function canOpenMaterials(role, support = false) {
  return canManageMaterials(role, support) || role === 'aluno'
}

export function materialStatusLabel(status) {
  if (status === 'published') return 'Publicado'
  return 'Rascunho'
}

export function materialTypeLabel(value) {
  if (value === 'slides') return 'Slides'
  if (value === 'other') return 'Outro'
  return 'Folha de atividades'
}

const contains = (value, needle) => !needle || String(value ?? '').toLocaleLowerCase('pt-BR').includes(String(needle).trim().toLocaleLowerCase('pt-BR'))

/** Filtra a lista de materiais pelos mesmos campos da tela do legado. */
export function filterMaterials(items, filters = {}) {
  return (items ?? []).filter((item) => (
    contains(item.title, filters.q)
    && contains(item.subject, filters.subject)
    && contains(item.grade, filters.grade)
    && (!filters.type || item.type === filters.type)
    && (!filters.status || item.status === filters.status)
  ))
}
