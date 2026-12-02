import { request } from './client.js'

/**
 * Saldo de créditos de IA da escola no mês (SPEC-018 CR-11). Coordenação e
 * administração recebem o detalhe; professor recebe só `{blocked, available}`.
 */
export function getCredits(signal) {
  return request('/ai/credits', { signal })
}

/**
 * Teto de um professor (CR-18): mode 'automatico' (cota = franquia ÷ professores
 * na divisão), 'valor' (limite menor que a cota, em cap) ou 'aguardando' (fora
 * da divisão, só crédito extra). automatico e valor liberam o professor novo.
 * Só coordenação e administração.
 */
export function setTeacherCap(userId, { mode, cap = 0 }, signal) {
  return request(`/ai/credits/teachers/${encodeURIComponent(userId)}/cap`, { method: 'PUT', body: { mode, cap }, signal })
}

/** Crédito extra do mês para um professor, gasto só dos pacotes; 0 remove. */
export function setTeacherExtra(userId, credits, signal) {
  return request(`/ai/credits/teachers/${encodeURIComponent(userId)}/extra`, { method: 'PUT', body: { credits }, signal })
}

/**
 * Transfere créditos da cota de um professor para outro, só no mês corrente
 * (CR-19). Sai do que `from` ainda não gastou; a franquia da escola não muda.
 */
export function transferTeacherCredits({ from, to, credits }, signal) {
  return request('/ai/credits/transfers', { method: 'POST', body: { from, to, credits }, signal })
}

/** Histórico de transferências da escola, a mais recente primeiro (CR-19). */
export function getTeacherTransfers(signal) {
  return request('/ai/credits/transfers', { signal })
}
