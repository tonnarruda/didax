import { request } from './client.js'

const base = '/calendar/events'

export function listEvents({ from, to }, signal) {
  return request(base, { query: { from, to }, signal })
}

export function createEvent(event, signal) {
  return request(base, { method: 'POST', body: event, signal })
}

export function updateEvent(id, patch, signal) {
  return request(`${base}/${encodeURIComponent(id)}`, { method: 'PATCH', body: patch, signal })
}

export function deleteEvent(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}`, { method: 'DELETE', signal })
}
