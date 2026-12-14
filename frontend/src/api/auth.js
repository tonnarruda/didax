import { keepRefresh, request } from './client.js'
import { clearSession, setSession } from '../lib/session.js'
import { isNativeApp } from '../lib/native/platform.js'
import { clearRefresh, loadRefresh } from '../lib/native/refreshStore.js'

/**
 * Login no IdP interno com e-mail ou usuário (SPEC-015 LG-01). No navegador o
 * refresh fica em cookie HttpOnly; no app, no armazenamento seguro.
 */
export async function login(identifier, password) {
  const data = await request('/auth/login', {
    method: 'POST',
    body: { login: identifier, password },
    auth: false,
  })
  await keepRefresh(data)
  setSession(data.access_token, data.user)
  return data
}

/** Rotaciona o refresh (cookie no navegador, corpo no app). */
export async function refreshSession() {
  const stored = isNativeApp() ? await loadRefresh() : null
  const data = await request('/auth/refresh', {
    method: 'POST',
    auth: false,
    skipRefresh: true,
    ...(stored && { body: { refresh_token: stored } }),
  })
  await keepRefresh(data)
  setSession(data.access_token, data.user)
  return data
}

/** Encerra a sessão no servidor e no cliente. */
export async function logout() {
  try {
    // Manda o access token: é por ele (jti) que o servidor o revoga na hora.
    // Sem isso ele seguia válido por até 15 min depois de "Sair" (B1).
    // No app o refresh vai no corpo, para o servidor revogar a família.
    const stored = isNativeApp() ? await loadRefresh() : null
    await request('/auth/logout', { method: 'POST', skipRefresh: true, ...(stored && { body: { refresh_token: stored } }) })
  } finally {
    clearSession()
    await clearRefresh()
  }
}

/** Perfil do access token. */
export async function fetchMe(signal) {
  return request('/auth/me', { signal })
}
