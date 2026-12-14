import { keepRefresh, request } from './client.js'

/** Mostra nome, login e escola do convite (SPEC-015 IV-06). Token no corpo, nunca na URL. */
export async function inspectInvite(token, signal) {
  return request('/auth/invites/inspect', {
    method: 'POST',
    body: { token },
    auth: false,
    skipRefresh: true,
    signal,
  })
}

/** Define a senha e ativa a conta (IV-07). */
export async function acceptInvite(token, password) {
  const data = await request('/auth/invites/accept', {
    method: 'POST',
    body: { token, password },
    auth: false,
    skipRefresh: true,
  })
  await keepRefresh(data)
  return data
}
