/** Portal dos responsáveis e privacidade do aluno. */

export function canManageGuardians(role, support) {
  return Boolean(support) || role === 'administrador' || role === 'coordenador'
}

export function canSeePrivacy(role, support) {
  return Boolean(support) || role === 'administrador'
}

export function portalEmpty(students) {
  return !students || students.length === 0
}

export function isAnonymized(name = '') {
  return String(name).startsWith('Aluno removido ')
}
