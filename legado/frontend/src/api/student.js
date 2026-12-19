import { request } from './client.js'

/** Home agregada da visão aluno. */
export function getStudentHome(signal) {
  return request('/aluno/home', { signal })
}

/** Boletim do próprio aluno (SPEC-017 BL-09). O aluno vem da sessão. */
export function getReportCard(year, signal) {
  return request('/aluno/boletim', { query: { year }, signal })
}
