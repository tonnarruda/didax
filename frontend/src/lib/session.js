// Regras da sessão sem DOM (SPEC-005 BR-54, BR-55).

/** Chave do localStorage com a escola escolhida (só o ID, nunca token). */
export const SCHOOL_KEY = 'didax.activeSchool'

/**
 * Qual escola fica ativa depois do login: a salva, se ainda for um vínculo;
 * a única, se houver uma só; senão, o usuário escolhe.
 * Devolve { schoolId, needsChoice }.
 */
export function pickSchool(memberships, savedId) {
  const ids = (memberships ?? []).map((m) => m.schoolId)
  if (savedId && ids.includes(savedId)) return { schoolId: savedId, needsChoice: false }
  if (ids.length === 1) return { schoolId: ids[0], needsChoice: false }
  return { schoolId: null, needsChoice: ids.length > 1 }
}

/** Papel do usuário na escola (ou null). */
export function roleIn(memberships, schoolId) {
  return (memberships ?? []).find((m) => m.schoolId === schoolId)?.role ?? null
}

/** Rótulo do papel na interface. */
export const roleLabel = {
  SCHOOL_ADMIN: 'Direção',
  COORDINATOR: 'Coordenação',
  TEACHER: 'Professor',
  PLATFORM_ADMIN: 'Equipe Didax',
}

/** "Você foi convidado para o Didax …": a frase muda com o papel. */
export const roleInvitePhrase = {
  SCHOOL_ADMIN: 'para a direção da escola',
  COORDINATOR: 'para a coordenação da escola',
  TEACHER: 'como professor',
}

/** Rota de volta depois do login: só caminhos internos (nada de //host ou URL absoluta). */
export function safeReturnTo(value, fallback = '/') {
  if (typeof value !== 'string' || !value.startsWith('/') || value.startsWith('//') || value.startsWith('/\\')) return fallback
  return value
}
