/** Regras de tela das correções e das notas do aluno. */

export function canGradeCorrections(role, support = false) {
  return support || role === 'professor' || role === 'administrador'
}

export function canSeeCorrectionQueue(role, support = false) {
  return canGradeCorrections(role, support) || role === 'coordenador'
}

export function canSeeOwnGrades(role) {
  return role === 'aluno'
}

export function correctionStatusLabel(status) {
  if (status === 'graded') return 'Corrigida'
  return 'Pendente'
}

export function scanReasonLabel(reason) {
  if (reason === 'illegible') return 'Página ilegível'
  if (reason === 'unidentified') return 'Aluno não identificado'
  if (reason === 'duplicate') return 'Folha duplicada'
  return ''
}

export function scanStatusLabel(status) {
  if (status === 'committed') return 'Lida'
  if (status === 'duplicate') return 'Folha duplicada'
  if (status === 'discarded') return 'Descartada'
  return 'Revisar'
}

/** Abas da correção da turma no padrão do legado. */
export function correctionDetailTabs(canGrade) {
  const tabs = [
    { id: 'alunos', label: 'Alunos' },
    { id: 'discursivas', label: 'Discursivas' },
  ]
  if (canGrade) tabs.push({ id: 'folhas', label: 'Folhas com problema' })
  return tabs
}
