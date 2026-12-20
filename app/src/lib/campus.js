/** Regras de tela da estrutura da escola. */

export function canOrganize(role, support = false) {
  return support || role === 'administrador' || role === 'coordenador'
}

export function canManageStudents(role, support = false) {
  return support || role === 'administrador' || role === 'coordenador'
}

export function canConsultCampus(role, support = false) {
  return support || ['administrador', 'coordenador', 'diretor', 'professor'].includes(role)
}

export function canTakeAttendance(role, support = false) {
  return support || role === 'professor' || role === 'coordenador' || role === 'administrador'
}

export function canWriteObservation(role, support = false) {
  return support || role === 'professor' || role === 'coordenador'
}

export function classStatusLabel(status) {
  if (status === 'ended') return 'Encerrada'
  if (status === 'archived') return 'Arquivada'
  return 'Ativa'
}

export function inviteUrl(link) {
  if (!link) return ''
  if (link.startsWith('http')) return link
  return `${window.location.origin}${link}`
}

const CLASS_TABS = [
  { id: 'overview', label: 'Visão Geral' },
  { id: 'activities', label: 'Atividades' },
  { id: 'resources', label: 'Recursos', module: 'gestao' },
  { id: 'students', label: 'Alunos', staffOnly: true },
  { id: 'grades', label: 'Notas' },
  { id: 'boletim', label: 'Boletim', staffOnly: true, module: 'gestao' },
  { id: 'desempenho', label: 'Desempenho', staffOnly: true },
  { id: 'ai', label: 'Uso de IA', staffOnly: true },
  { id: 'attendance', label: 'Frequência', module: 'gestao' },
]

/** Abas da ficha da turma no padrão do legado. */
export function classDetailTabs(role, modules = []) {
  const enabled = new Set(modules)
  const student = role === 'aluno'
  return CLASS_TABS.filter((tab) => !(tab.staffOnly && student) && (!tab.module || enabled.has(tab.module)))
}
