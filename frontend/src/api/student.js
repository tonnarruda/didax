import { request } from './client.js'

/** Home agregada da visão aluno. */
export function getStudentHome(signal) {
  return request('/aluno/home', { signal })
}
