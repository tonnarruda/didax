import { request } from './client.js'

export function getSettings(signal) {
  return request('/me/settings', { signal })
}

export function updateSettings(patch, signal) {
  return request('/me/settings', { method: 'PATCH', body: patch, signal })
}
