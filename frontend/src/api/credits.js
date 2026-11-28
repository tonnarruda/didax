import { request } from './client.js'

/**
 * Saldo de créditos de IA da escola no mês (SPEC-018 CR-11). Coordenação e
 * administração recebem o detalhe; professor recebe só `{blocked, available}`.
 */
export function getCredits(signal) {
  return request('/ai/credits', { signal })
}

/** Teto padrão por professor (CR-18); null remove. Só coordenação e administração. */
export function setDefaultCap(cap, signal) {
  return request('/ai/credits/default-cap', { method: 'PUT', body: { cap }, signal })
}

/** Teto de um professor: mode 'padrao' | 'sem_limite' | 'valor' (com cap). */
export function setTeacherCap(userId, { mode, cap = 0 }, signal) {
  return request(`/ai/credits/teachers/${encodeURIComponent(userId)}/cap`, { method: 'PUT', body: { mode, cap }, signal })
}
