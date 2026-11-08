import { request } from './client.js'
import { clearSession, setSession } from '../lib/session.js'

/** Login no IdP interno com e-mail ou usuário (SPEC-015 LG-01). O refresh fica em cookie HttpOnly. */
export async function login(identifier, password) {
  const data = await request('/auth/login', {
    method: 'POST',
    body: { login: identifier, password },
    auth: false,
  })
  setSession(data.access_token, data.user)
  return data
}

/** Rotaciona o refresh (cookie). */
export async function refreshSession() {
  const data = await request('/auth/refresh', {
    method: 'POST',
    auth: false,
    skipRefresh: true,
  })
  setSession(data.access_token, data.user)
  return data
}

/** Encerra a sessão no servidor e no cliente. */
export async function logout() {
  try {
    await request('/auth/logout', { method: 'POST', auth: false, skipRefresh: true })
  } finally {
    clearSession()
  }
}

/** Perfil do access token. */
export async function fetchMe(signal) {
  return request('/auth/me', { signal })
}

/**
 * Troca a senha do usuário logado (BACKLOG P0-7). Senha atual errada volta 422.
 * O servidor encerra as outras sessões e devolve uma nova para este aparelho.
 */
export async function changePassword(currentPassword, newPassword) {
  const data = await request('/auth/password', {
    method: 'POST',
    body: { current_password: currentPassword, new_password: newPassword },
  })
  if (data?.access_token) setSession(data.access_token, data.user)
  return data
}
