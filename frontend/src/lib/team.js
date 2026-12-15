// Regras da equipe sem DOM (SPEC-005 FR-85; SPEC-002 FR-21..FR-27, SPEC-003 FR-52..FR-55).
// O menu só oferece o que o backend aceitaria; a palavra final é sempre dele.

export const memberStatusLabel = { ACTIVE: 'Ativo', INVITED: 'Convite pendente', SUSPENDED: 'Suspenso' }
export const memberStatusTone = { ACTIVE: 'success', INVITED: 'info', SUSPENDED: 'warning' }

/**
 * Ações do ator sobre um membro (FR-26): só a direção altera; nunca o próprio
 * vínculo nem outro SCHOOL_ADMIN; troca só entre coordenação e professor;
 * suspende quem está ativo, reativa quem está suspenso. Convite pendente não
 * tem ação aqui (é revogado na lista de convites).
 */
export function memberActions(member, actorRole, actorUserId) {
  if (actorRole !== 'SCHOOL_ADMIN') return []
  if (member.userId === actorUserId || member.role === 'SCHOOL_ADMIN') return []
  const out = []
  if (member.status === 'ACTIVE') {
    out.push(member.role === 'TEACHER' ? 'toCoordinator' : 'toTeacher')
    out.push('suspend')
  } else if (member.status === 'SUSPENDED') {
    out.push('reactivate')
  }
  return out
}

/** Corpo do PATCH de cada ação. */
export const actionPatch = {
  toCoordinator: { role: 'COORDINATOR' },
  toTeacher: { role: 'TEACHER' },
  suspend: { status: 'SUSPENDED' },
  reactivate: { status: 'ACTIVE' },
}

export const actionLabel = {
  toCoordinator: 'Passar para a coordenação',
  toTeacher: 'Passar para professor',
  suspend: 'Suspender acesso',
  reactivate: 'Reativar acesso',
}

/** Aviso depois da ação dar certo. */
export function actionDone(action, name) {
  switch (action) {
    case 'toCoordinator':
      return `${name} agora faz parte da coordenação.`
    case 'toTeacher':
      return `${name} agora é professor.`
    case 'suspend':
      return `Acesso de ${name} suspenso.`
    case 'reactivate':
      return `Acesso de ${name} reativado.`
    default:
      return 'Feito.'
  }
}

/** Ação que ocupa vaga de professor (FR-52): pode voltar 402 sem vagas. */
export function usesSeat(action, member) {
  return action === 'toTeacher' || (action === 'reactivate' && member.role === 'TEACHER')
}

/** "3 de 10 vagas de professor usadas". */
export function seatsText(seats) {
  if (!seats) return ''
  const one = seats.teacherSeats === 1
  return `${seats.used} de ${seats.teacherSeats} ${one ? 'vaga' : 'vagas'} de professor ${one ? 'usada' : 'usadas'}`
}

/** Ordena para a tela: ativos, convites, suspensos; dentro, por nome. */
export function sortMembers(members) {
  const rank = { ACTIVE: 0, INVITED: 1, SUSPENDED: 2 }
  return [...(members ?? [])].sort(
    (a, b) => (rank[a.status] ?? 9) - (rank[b.status] ?? 9) || (a.name ?? '').localeCompare(b.name ?? '', 'pt-BR'),
  )
}
