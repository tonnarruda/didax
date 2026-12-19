import { request } from './client.js'

export function listNotifications(signal) {
  return request('/notifications', { signal })
}

export function markNotificationRead(id, signal) {
  return request(`/notifications/${encodeURIComponent(id)}/read`, { method: 'PATCH', signal })
}
