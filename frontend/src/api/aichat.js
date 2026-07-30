import { request } from './client.js'

export function listMessages(signal) {
  return request('/ai/threads/current/messages', { signal })
}

export function postMessage(content, signal) {
  return request('/ai/threads/current/messages', {
    method: 'POST',
    body: { content },
    signal,
  })
}

export function getDailyTip(signal) {
  return request('/ai/tip', { signal })
}
