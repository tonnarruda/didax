import { request } from './client.js'

/** Observações pedagógicas sobre o aluno (F2-05). */
export function listObservations(classId, studentId, signal) {
  return request(`/classes/${encodeURIComponent(classId)}/students/${encodeURIComponent(studentId)}/observations`, { signal })
}

export function createObservation(classId, studentId, { text, skillCode }) {
  return request(`/classes/${encodeURIComponent(classId)}/students/${encodeURIComponent(studentId)}/observations`, {
    method: 'POST', body: { text, skill_code: skillCode || '' },
  })
}

export function updateObservation(id, { text, skillCode }) {
  return request(`/observations/${encodeURIComponent(id)}`, { method: 'PATCH', body: { text, skill_code: skillCode || '' } })
}

export function deleteObservation(id) {
  return request(`/observations/${encodeURIComponent(id)}`, { method: 'DELETE' })
}
