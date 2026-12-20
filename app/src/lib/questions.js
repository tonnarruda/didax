/** Regras de tela do banco de questões. */

export function canManageQuestions(role, support = false) {
  return support || role === 'professor' || role === 'coordenador' || role === 'administrador'
}

export function questionTypeLabel(type) {
  if (type === 'mcq') return 'Múltipla escolha'
  if (type === 'true_false') return 'Verdadeiro ou falso'
  return 'Discursiva'
}

export function difficultyLabel(value) {
  if (value === 'easy') return 'Fácil'
  if (value === 'hard') return 'Difícil'
  return 'Média'
}

export function linesOf(value) {
  return String(value ?? '')
    .split('\n')
    .map((item) => item.trim())
    .filter(Boolean)
}

/** Abas do banco no mesmo recorte do legado. */
export function questionListTabs() {
  return [
    { id: 'todas', label: 'Todas' },
    { id: 'sem-bncc', label: 'Sem habilidade BNCC' },
  ]
}

function contains(value, needle) {
  return !needle || String(value ?? '').toLocaleLowerCase('pt-BR').includes(String(needle).trim().toLocaleLowerCase('pt-BR'))
}

/** Filtra o banco por aba, tipo, dificuldade e busca. */
export function filterQuestions(items, filters = {}) {
  return (items ?? []).filter((item) => {
    if (filters.tab === 'sem-bncc' && (item.skill_codes ?? []).length > 0) return false
    if (filters.type && item.type !== filters.type) return false
    if (filters.difficulty && item.difficulty !== filters.difficulty) return false
    if (filters.q && !contains(item.prompt, filters.q) && !contains(item.subject, filters.q)) return false
    if (filters.subject && item.subject !== filters.subject) return false
    if (filters.grade && item.grade !== filters.grade) return false
    return true
  })
}
