/**
 * API de Turmas — cadastro manual de turmas e alunos.
 */

import { request } from './client.js'

const base = '/classes'

export function listClasses(signal) {
  return request(base, { signal })
}

export function getClass(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}`, { signal })
}

export function createClass({ name, grade, subject }, signal) {
  return request(base, {
    method: 'POST',
    body: { name, grade, subject },
    signal,
  })
}

export function updateClass(id, patch, signal) {
  return request(`${base}/${encodeURIComponent(id)}`, {
    method: 'PATCH',
    body: patch,
    signal,
  })
}

export function deleteClass(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}`, {
    method: 'DELETE',
    signal,
  })
}

export function addStudent(classId, { name, email }, signal) {
  return request(`${base}/${encodeURIComponent(classId)}/students`, {
    method: 'POST',
    body: { name, email },
    signal,
  })
}

/**
 * Cria a conta do aluno que só tem matrícula, ou gera um link novo (também
 * serve para redefinir a senha). Devolve o convite: { name, login, link, expires_at }.
 */
export function studentAccess(classId, studentId, signal) {
  return request(
    `${base}/${encodeURIComponent(classId)}/students/${encodeURIComponent(studentId)}/access`,
    { method: 'POST', signal },
  )
}

/** Cria a conta de todos os alunos da turma sem acesso: { invites, failures }. */
export function studentsAccessAll(classId, signal) {
  return request(`${base}/${encodeURIComponent(classId)}/students/access`, { method: 'POST', signal })
}

export function removeStudent(classId, studentId, signal) {
  return request(
    `${base}/${encodeURIComponent(classId)}/students/${encodeURIComponent(studentId)}`,
    { method: 'DELETE', signal },
  )
}

export function upsertAttendance(classId, { date, marks }, signal) {
  return request(`${base}/${encodeURIComponent(classId)}/attendance`, {
    method: 'PUT',
    body: { date, marks },
    signal,
  })
}

export function listAttendance(classId, signal) {
  return request(`${base}/${encodeURIComponent(classId)}/attendance`, { signal })
}

/** Boletim da turma no período (vazio = período atual). Professor e coordenação. */
export function getGradebook(id, periodId, signal) {
  return request(`${base}/${encodeURIComponent(id)}/gradebook`, { query: { period_id: periodId }, signal })
}

/** Fecha o período da turma (professor). */
export function closeGradebook(id, periodId) {
  return request(`${base}/${encodeURIComponent(id)}/gradebook/close`, { method: 'POST', body: { period_id: periodId } })
}

/** Reabre o período da turma (coordenação), com motivo. */
export function reopenGradebook(id, periodId, reason) {
  return request(`${base}/${encodeURIComponent(id)}/gradebook/reopen`, { method: 'POST', body: { period_id: periodId, reason } })
}
