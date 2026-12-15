// Equipe, convites e vagas da escola ativa (SPEC-002 FR-21..FR-27, SPEC-003 FR-55).

export const listMembers = (api, query, opts) => api.get('/schools/current/members', { query, ...opts })

/** {role?, status?} (só a direção). 402 se ocupar vaga sem vaga livre ou com a assinatura suspensa. */
export const changeMember = (api, userId, patch) => api.patch(`/schools/current/members/${encodeURIComponent(userId)}`, patch)

export const listInvites = (api, opts) => api.get('/schools/current/invites', opts)

/** Convida professor: {inviteId, link, expiresAt, membership}. Convidar de novo quem tem convite pendente gera outro link. */
export const inviteTeacher = (api, name, email) =>
  api.post('/schools/current/invites', { name: name.trim(), email: email.trim(), role: 'TEACHER' })

export const revokeInvite = (api, inviteId) => api.del(`/schools/current/invites/${encodeURIComponent(inviteId)}`)

export const seats = (api, opts) => api.get('/schools/current/seats', opts)
