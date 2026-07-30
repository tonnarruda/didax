import { request } from './client.js'

export function searchLibrary({ q, type, subject, grade, limit } = {}, signal) {
  const qs = new URLSearchParams()
  if (q) qs.set('q', q)
  if (type) qs.set('type', type)
  if (subject) qs.set('subject', subject)
  if (grade) qs.set('grade', grade)
  if (limit) qs.set('limit', String(limit))
  const query = qs.toString()
  return request(`/library${query ? `?${query}` : ''}`, { signal })
}
