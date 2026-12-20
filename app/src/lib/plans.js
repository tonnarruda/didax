/** Regras de tela dos planos de aula. */

export function canEditPlans(role, support = false) {
  return support || role === 'professor' || role === 'coordenador' || role === 'administrador'
}

export function canReviewPlans(role, support = false) {
  return support || role === 'coordenador' || role === 'administrador'
}

export function canReadPlans(role, support = false) {
  return canEditPlans(role, support) || role === 'diretor'
}

export function canExportPlans(role, support = false) {
  return canReadPlans(role, support)
}

export function canScheduleLesson(role, support = false) {
  return support || role === 'professor' || role === 'administrador'
}

/** Rótulo e tom do selo, iguais aos da lista e do editor legado. */
export function planStatus(plan) {
  if (plan?.status === 'draft') {
    return { label: plan.awaiting_review ? 'Em aprovação' : 'Rascunho', tone: 'warning' }
  }
  if (plan?.status === 'published') return { label: 'Publicado', tone: 'positive' }
  if (plan?.status === 'archived') return { label: 'Arquivado', tone: 'neutral' }
  if (plan?.status === 'trashed') return { label: 'Na lixeira', tone: 'neutral' }
  return { label: plan?.status ?? '', tone: 'neutral' }
}

export function planStatusLabel(status) {
  return planStatus({ status }).label
}

/** Códigos BNCC únicos do cartão, na ordem do plano. */
export function planSkillCodes(plan) {
  const seen = new Set()
  const codes = []
  for (const skill of plan?.content?.skills ?? []) {
    const code = String(skill?.code ?? '').trim()
    if (!code || seen.has(code)) continue
    seen.add(code)
    codes.push(code)
  }
  return codes
}

/** Linha do cartão: disciplina, série, duração e turmas. */
export function planCardMeta(plan, className = () => '') {
  const classes = (plan?.class_ids ?? []).map((id) => className(id)).filter(Boolean).join(', ')
  return [plan?.subject, plan?.grade, plan?.duration_minutes ? `${plan.duration_minutes} min` : '', classes].filter(Boolean)
}

/** Resumo da lista: total, criados neste mês e gerados com o Tuco. */
export function planSummary(items = [], now = new Date()) {
  const month = now.getMonth()
  const year = now.getFullYear()
  return {
    total: items.length,
    createdThisMonth: items.filter((plan) => {
      const date = new Date(plan.updated_at)
      return !Number.isNaN(date.getTime()) && date.getMonth() === month && date.getFullYear() === year
    }).length,
    byAI: items.filter((plan) => plan.origin === 'ai').length,
  }
}

export function emptyContent() {
  return {
    objectives: [],
    skills: [],
    syllabus: '',
    methodology: '',
    stages: [],
    resources: [],
    assessment: [],
    activities: [],
    homework: '',
    notes: '',
  }
}

export function linesOf(value) {
  return String(value ?? '')
    .split('\n')
    .map((item) => item.trim())
    .filter(Boolean)
}

const TEACHER_TABS = [
  { id: 'todos', label: 'Todos', status: '' },
  { id: 'rascunhos', label: 'Rascunhos', status: 'draft' },
  { id: 'publicados', label: 'Publicados', status: 'published' },
  { id: 'compartilhados', label: 'Compartilhados comigo', shared: true },
  { id: 'arquivados', label: 'Arquivados', status: 'archived' },
  { id: 'lixeira', label: 'Lixeira', status: 'trashed' },
]

/** Abas da lista de planos: coordenação e direção veem o recorte da escola. */
export function planListTabs(role, support = false) {
  if (!support && (role === 'coordenador' || role === 'diretor' || role === 'administrador')) {
    return [
      { id: 'todos', label: 'Todos', status: '' },
      { id: 'rascunhos', label: 'Em aprovação', status: 'draft' },
      { id: 'publicados', label: 'Publicados', status: 'published' },
    ]
  }
  return TEACHER_TABS
}

function contains(value, needle) {
  return !needle || String(value ?? '').toLocaleLowerCase('pt-BR').includes(String(needle).trim().toLocaleLowerCase('pt-BR'))
}

/** Filtra a lista de planos pela aba, busca, disciplina, série e favorito. */
export function filterPlans(items, filters = {}) {
  const tab = TEACHER_TABS.find((item) => item.id === filters.tab) ?? TEACHER_TABS[0]
  return (items ?? []).filter((plan) => {
    if (tab.shared && !plan.shared) return false
    if (tab.status && plan.status !== tab.status) return false
    if (!tab.status && !tab.shared && plan.status === 'trashed' && filters.tab !== 'lixeira') return false
    const skillText = (plan.content?.skills ?? []).map((skill) => `${skill.code ?? ''} ${skill.description ?? ''}`).join(' ')
    if (filters.q && !contains(plan.title, filters.q) && !contains(plan.subject, filters.q) && !contains(plan.grade, filters.q) && !contains(skillText, filters.q)) return false
    if (!matchesFilter(plan.subject, filters.subject)) return false
    if (!matchesFilter(plan.grade, filters.grade)) return false
    if (filters.favorite && !plan.favorite) return false
    if (filters.origin && plan.origin !== filters.origin) return false
    if (filters.kind && (plan.kind || 'aula') !== filters.kind) return false
    if (!matchesAny(plan.class_ids ?? [], filters.class_id)) return false
    return true
  })
}

function matchesFilter(value, filter) {
  if (!filter || (Array.isArray(filter) && filter.length === 0)) return true
  const list = Array.isArray(filter) ? filter : [filter]
  return list.includes(value)
}

function matchesAny(values, filter) {
  if (!filter || (Array.isArray(filter) && filter.length === 0)) return true
  const list = Array.isArray(filter) ? filter : [filter]
  return values.some((value) => list.includes(value))
}
