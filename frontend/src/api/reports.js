import { request } from './client.js'

export function getSummary({ classId } = {}, signal) {
  const qs = new URLSearchParams()
  if (classId) qs.set('class_id', classId)
  const q = qs.toString()
  return request(`/reports/summary${q ? `?${q}` : ''}`, { signal })
}
