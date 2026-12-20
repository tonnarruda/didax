/** Regras de visibilidade dos créditos de IA. */

export function canSeeCredits(role, support) {
  return Boolean(support) || role === 'coordenador' || role === 'administrador' || role === 'diretor'
}

export function canManageCredits(role, support) {
  return Boolean(support) || role === 'coordenador' || role === 'administrador'
}

export function creditModeLabel(mode) {
  return mode === 'active' ? 'ativo' : 'sombra'
}
