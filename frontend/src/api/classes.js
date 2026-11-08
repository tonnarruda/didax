/**
 * API de Turmas. Turma é cadastro da escola: só a coordenação cria, edita,
 * exclui e matricula (SPEC-017). O professor lê e registra frequência.
 */

import { request } from './client.js'

const base = '/classes'

export function listClasses(signal) {
  return request(base, { signal })
}

export function getClass(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}`, { signal })
}

export function createClass({ name, grade, subject, ownerId }, signal) {
  return request(base, {
    method: 'POST',
    body: { name, grade, subject, owner_id: ownerId },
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

/**
 * Matricula aluno já cadastrado ({ userId }) ou cria aluno novo com login
 * ({ name, email?, username? }). A resposta do aluno novo traz `invite`.
 */
export function addStudent(classId, { userId, name, email, username }, signal) {
  const body = userId ? { user_id: userId } : { name, email, username }
  return request(`${base}/${encodeURIComponent(classId)}/students`, {
    method: 'POST',
    body,
    signal,
  })
}

/** Professores ou alunos da escola, para os seletores da coordenação. */
export function listPeople(role, signal) {
  return request('/school/people', { query: { role }, signal }).then((d) => d.items)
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
