import { request } from './client.js'

/** Portal dos responsáveis (F4-02): configuração e vínculos (administração). */
export function getGuardiansAdmin(signal) {
  return request('/school/guardians', { signal })
}

export function saveGuardianSettings(settings) {
  return request('/school/guardians/settings', { method: 'PUT', body: settings })
}

export function createGuardianLink(input) {
  return request('/school/guardians/links', { method: 'POST', body: input })
}

export function revokeGuardianLink(id) {
  return request(`/school/guardians/links/${encodeURIComponent(id)}/revoke`, { method: 'POST' })
}

export function reissueGuardianInvite(id) {
  return request(`/school/guardians/links/${encodeURIComponent(id)}/invite`, { method: 'POST' })
}

/** Portal do responsável. */
export function getGuardianPortal(signal) {
  return request('/guardian/portal', { signal })
}

export function getGuardianReportCard(studentId, year, signal) {
  return request(`/guardian/students/${encodeURIComponent(studentId)}/report-card`, { signal, query: { year: year || undefined } })
}

export function getGuardianActivities(studentId, signal) {
  return request(`/guardian/students/${encodeURIComponent(studentId)}/activities`, { signal })
}

export function getGuardianGrades(studentId, signal) {
  return request(`/guardian/students/${encodeURIComponent(studentId)}/grades`, { signal })
}
