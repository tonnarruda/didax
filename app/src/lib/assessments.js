/** Regras de tela das avaliações. */

import { pointsLabel, questionCountLabel, totalPoints } from './questionLabels.js'

export function canManageAssessments(role, support = false) {
  return support || role === 'professor' || role === 'coordenador' || role === 'administrador'
}

export function canReadAssessments(role, support = false) {
  return canManageAssessments(role, support) || role === 'diretor'
}

export function canTakeAssessment(role) {
  return role === 'aluno'
}

export function assessmentStatusLabel(status) {
  if (status === 'published') return 'Publicada'
  return 'Rascunho'
}

export function applicationLabel(value) {
  if (value === 'print') return 'Impressa'
  if (value === 'hybrid') return 'Híbrida'
  return 'Digital'
}

const TABS = [
  { id: 'todas', label: 'Todas', status: '' },
  { id: 'rascunhos', label: 'Rascunhos', status: 'draft' },
  { id: 'publicadas', label: 'Publicadas', status: 'published' },
  { id: 'arquivadas', label: 'Arquivadas', status: 'archived' },
]

/** Aluno só vê prova publicada: as abas de situação não entram. */
export function assessmentListTabs(role) {
  return role === 'aluno' ? [] : TABS
}

function contains(value, needle) {
  return !needle || String(value ?? '').toLocaleLowerCase('pt-BR').includes(String(needle).trim().toLocaleLowerCase('pt-BR'))
}

/** Filtra a lista de avaliações por busca, disciplina, série e aba. */
export function filterAssessments(items, filters = {}) {
  const tab = TABS.find((item) => item.id === filters.tab) ?? TABS[0]
  return (items ?? []).filter((item) => {
    if (tab.status && item.status !== tab.status) return false
    if (filters.q && !contains(item.title, filters.q) && !contains(item.subject, filters.q)) return false
    if (filters.subject && item.subject !== filters.subject) return false
    if (filters.grade && item.grade !== filters.grade) return false
    return true
  })
}

/** Linha da lista: Prova · disciplina · série · turma, como o legado. */
export function assessmentListMeta(item, classNames = []) {
  return ['Prova', item?.subject, item?.grade, ...(classNames ?? [])].filter(Boolean).join(' · ')
}

/** Cabeçalho do editor: tipo, turma, quantidade e pontos. */
export function assessmentEditorMeta(item, classNames = []) {
  const questions = item?.items ?? []
  const n = questions.length
  const turma = (classNames ?? []).length ? `Turma ${(classNames ?? []).join(', ')}` : ''
  return [
    'Prova',
    item?.subject,
    item?.grade,
    turma,
    n ? questionCountLabel(n) : '',
    n ? pointsLabel(totalPoints(questions)) : '',
  ].filter(Boolean).join(' · ')
}
