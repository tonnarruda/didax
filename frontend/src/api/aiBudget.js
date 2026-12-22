import { request } from './client.js'

/** Franquia mensal de IA da escola, em percentual (só a gestão; DIDAX-COM-003 §6). */
export function getAIBudget(signal) {
  return request('/ai-budget', { signal })
}
