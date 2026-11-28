import { request } from './client.js'

/**
 * Saldo de créditos de IA da escola no mês (SPEC-018 CR-11). Coordenação e
 * administração recebem o detalhe; professor recebe só `{blocked, available}`.
 */
export function getCredits(signal) {
  return request('/ai/credits', { signal })
}
