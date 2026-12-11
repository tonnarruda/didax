import { request } from './client.js'

/* Letramento por professor (licença do contrato): acesso próprio e escolha pela escola. */
export function getLetramentoAccess(signal) {
  return request('/fluency/access', { signal })
}

export function getLetramentoTeachers(signal) {
  return request('/fluency/teachers', { signal })
}

export function setLetramentoTeachers(teacherIds, signal) {
  return request('/fluency/teachers', { method: 'PUT', body: { teacher_ids: teacherIds }, signal })
}
