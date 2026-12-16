/**
 * Cadastro de alunos, matrícula e convite de professor (SPEC-025). O aluno é
 * um registro único da escola; a turma lê os alunos pela matrícula.
 */

import { request } from './client.js'

const one = (id) => `/school/students/${encodeURIComponent(id)}`

/**
 * Alunos da escola. Filtros: q (nome, código ou e-mail), status (active,
 * inactive), classId, noClass (sem turma no ano) e year.
 */
export function listStudents({ q, status, classId, noClass, year } = {}, signal) {
  const query = {}
  if (q) query.q = q
  if (status) query.status = status
  if (classId) query.class_id = classId
  if (noClass) query.no_class = 1
  if (year) query.year = year
  return request('/school/students', { signal, query: Object.keys(query).length ? query : undefined })
}

/**
 * Cadastra o aluno. Homônimo sem confirmDuplicate volta ApiError com code
 * possible_duplicate e err.candidates.
 */
export function createStudent({ name, registrationCode, email, confirmDuplicate = false }) {
  return request('/school/students', {
    method: 'POST',
    body: { name, registration_code: registrationCode, email, confirm_duplicate: confirmDuplicate },
  })
}

/** Aluno com o histórico de matrículas (history). */
export function getStudent(id, signal) {
  return request(one(id), { signal })
}

/** Altera nome, código, e-mail ou situação (status: active | inactive). */
export function updateStudent(id, patch) {
  return request(one(id), { method: 'PATCH', body: patch })
}

/** Cria a conta do aluno ou gera um link novo: { name, login, link, expires_at }. */
export function studentAccessById(id) {
  return request(`${one(id)}/access`, { method: 'POST' })
}

/** Alunos com matrícula ativa na turma, com enrollment_id (MT-06). */
export function classRoster(classId, signal) {
  return request(`/classes/${encodeURIComponent(classId)}/students`, { signal })
}

/**
 * Matricula em lote: { items: [{ student_id, name, outcome, enrollment }] },
 * outcome enrolled | already_enrolled | inactive | not_found.
 */
export function enrollStudents(classId, studentIds) {
  return request(`/classes/${encodeURIComponent(classId)}/enrollments`, { method: 'POST', body: { student_ids: studentIds } })
}

/** Encerra a matrícula: reason left_school | correction | transferred. */
export function endEnrollment(enrollmentId, reason) {
  return request(`/enrollments/${encodeURIComponent(enrollmentId)}/end`, { method: 'POST', body: { reason } })
}

/** Transfere para outra turma do mesmo ano: a matrícula antiga fecha e abre outra. */
export function transferEnrollment(enrollmentId, toClassId) {
  return request(`/enrollments/${encodeURIComponent(enrollmentId)}/transfer`, { method: 'POST', body: { to_class_id: toClassId } })
}

/** Convida professor (administração e coordenação): { name, login, link, expires_at }. */
export function inviteTeacher({ name, email }) {
  return request('/school/teachers/invites', { method: 'POST', body: { name, email } })
}

/** Convite novo para o professor que ainda não entrou. */
export function reissueTeacherInvite(id) {
  return request(`/school/teachers/${encodeURIComponent(id)}/invite`, { method: 'POST' })
}
