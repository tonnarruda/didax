import { request } from './client.js'

/**
 * Saldo de créditos de IA da escola no mês (SPEC-018 CR-11). Coordenação e
 * administração recebem o detalhe; professor recebe só `{blocked, available}`.
 */
export function getCredits(signal) {
  return request('/ai/credits', { signal })
}

/**
 * Libera os créditos mensais de um ou mais professores (CR-18): items é
 * [{ user_id, credits }]; vale todo mês até mudar. Tudo ou nada: a soma
 * liberada não passa da franquia mais pacotes. Só coordenação e administração.
 */
export function setAllocations(items, signal) {
  return request('/ai/credits/allocations', { method: 'PUT', body: { items }, signal })
}

/**
 * Transfere créditos de um professor para outro, só no mês corrente (CR-19).
 * Sai do que `from` ainda não gastou; a liberação mensal não muda.
 */
export function transferTeacherCredits({ from, to, credits }, signal) {
  return request('/ai/credits/transfers', { method: 'POST', body: { from, to, credits }, signal })
}

/** Histórico de transferências da escola, a mais recente primeiro (CR-19). */
export function getTeacherTransfers(signal) {
  return request('/ai/credits/transfers', { signal })
}
