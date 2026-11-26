import { request } from './client.js'

export function listMessages(signal) {
  return request('/ai/threads/current/messages', { signal })
}

/** Com planId, o Tuco responde sabendo do plano aberto (P3.4). */
export function postMessage(content, signal, planId = null) {
  return request('/ai/threads/current/messages', {
    method: 'POST',
    body: { content, plan_id: planId || undefined },
    signal,
  })
}

export function getDailyTip(signal) {
  return request('/ai/tip', { signal })
}
