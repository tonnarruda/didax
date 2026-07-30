import { request } from './client.js'

export function listNotifications(signal) {
  return request('/notifications', { signal })
}
