import { request } from './client.js'
import { clearOperator, getOperator, operatorIsStale, saveOperator } from '../lib/adminSession.js'

/** Chamadas do operador Didax (admin.didaxedu.app). Usam o token dele, nunca o da escola. */
function send(path, token, options = {}) {
  return request(`/backoffice${path}`, {
    ...options,
    auth: false,
    headers: token ? { Authorization: `Bearer ${token}` } : {},
  })
}

export async function operatorLogin(email, password) {
  return saveOperator(await send('/auth/login', null, { method: 'POST', body: { email, password } }))
}

let refreshing = null

/** Token do operador, renovado se já tem 5 min. Vencido ou recusado: 401. */
async function operatorToken() {
  const s = getOperator()
  if (!s) return ''
  if (!operatorIsStale(s)) return s.token
  refreshing ??= send('/auth/refresh', s.token, { method: 'POST' })
    .then((data) => saveOperator(data).token)
    .finally(() => {
      refreshing = null
    })
  try {
    return await refreshing
  } catch (err) {
    if (err?.status === 401) throw err
    return s.token // instabilidade: o token atual ainda vale
  }
}

async function asOperator(path, options) {
  try {
    return await send(path, await operatorToken(), options)
  } catch (err) {
    if (err?.status === 401) clearOperator()
    throw err
  }
}

export async function operatorLogout() {
  const token = getOperator()?.token
  clearOperator()
  if (token) await send('/auth/logout', token, { method: 'POST' }).catch(() => {})
}

export const listSchools = (signal) => asOperator('/schools', { signal }).then((d) => d.items ?? [])

export const listSchoolUsers = (schoolId, signal) =>
  asOperator(`/schools/${encodeURIComponent(schoolId)}/users`, { signal }).then((d) => d.items ?? [])

/** Sessão do app como a pessoa: { access_token, user }. */
export const viewAs = (userId) => asOperator(`/users/${encodeURIComponent(userId)}/view-as`, { method: 'POST' })
