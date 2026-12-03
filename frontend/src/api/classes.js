/**
 * API de Turmas — cadastro manual de turmas e alunos.
 */

import { request } from './client.js'

const base = '/classes'

/** Turmas visíveis. Arquivadas só com { archived: true } (F1-03). */
export function listClasses(signal, { archived = false } = {}) {
  return request(base, { signal, query: archived ? { archived: 1 } : undefined })
}

/** Encerra, arquiva ou reabre a turma: status active | ended | archived (F1-03). */
export function setClassStatus(id, status) {
  return request(`${base}/${encodeURIComponent(id)}/status`, { method: 'PUT', body: { status } })
}

export function getClass(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}`, { signal })
}

export function createClass({ name, grade, subject, teacherId }, signal) {
  return request(base, {
    method: 'POST',
    body: { name, grade, subject, teacher_id: teacherId },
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

export function upsertAttendance(classId, { date, marks, subject }, signal) {
  return request(`${base}/${encodeURIComponent(classId)}/attendance`, {
    method: 'PUT',
    body: { date, marks, subject },
    signal,
  })
}

export function listAttendance(classId, signal) {
  return request(`${base}/${encodeURIComponent(classId)}/attendance`, { signal })
}

/** Boletim de uma disciplina da turma no período (vazio = período atual). Professor e coordenação. */
export function getGradebook(id, periodId, subject, signal) {
  return request(`${base}/${encodeURIComponent(id)}/gradebook`, { query: { period_id: periodId, subject }, signal })
}

/** Fecha o período de uma disciplina da turma (professor dela). */
export function closeGradebook(id, periodId, subject) {
  return request(`${base}/${encodeURIComponent(id)}/gradebook/close`, { method: 'POST', body: { period_id: periodId, subject } })
}

/** Reabre o período de uma disciplina (coordenação), com motivo. */
export function reopenGradebook(id, periodId, subject, reason) {
  return request(`${base}/${encodeURIComponent(id)}/gradebook/reopen`, { method: 'POST', body: { period_id: periodId, subject, reason } })
}

/** Professores ativos da escola (administração e coordenação), para vincular à turma (F1-02). */
export function listSchoolTeachers(signal) {
  return request('/school/teachers', { signal })
}

/** Vincula um professor a uma disciplina da turma (administração). */
export function assignTeacher(classId, { teacherId, subject }) {
  return request(`${base}/${encodeURIComponent(classId)}/teachers`, { method: 'POST', body: { teacher_id: teacherId, subject } })
}

/** Troca o professor (e, opcional, o nome) de uma disciplina da turma (administração). */
export function replaceTeacher(classId, { teacherId, subject, newSubject }) {
  return request(`${base}/${encodeURIComponent(classId)}/teachers`, {
    method: 'PUT', body: { teacher_id: teacherId, subject, new_subject: newSubject },
  })
}

/** Tira a disciplina da turma (administração). */
export function unassignTeacher(classId, subject) {
  return request(`${base}/${encodeURIComponent(classId)}/teachers`, { method: 'DELETE', query: { subject } })
}

/** Coordenadores e as turmas de cada um (administração, F1-01b). */
export function listSchoolCoordinators(signal) {
  return request('/school/coordinators', { signal })
}

/** Define as turmas de um coordenador, em lote (administração). */
export function setCoordinatorClasses(coordinatorId, classIds) {
  return request(`/school/coordinators/${encodeURIComponent(coordinatorId)}/classes`, { method: 'PUT', body: { class_ids: classIds } })
}
