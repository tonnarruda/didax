import { request } from './client.js'

/** Ano letivo da escola (padrão: 4 bimestres). `year` vazio = ano atual. */
export function getTerm(year, signal) {
  return request('/terms', { query: { year }, signal })
}

/** Só coordenação. */
export function putTerm(year, { periods, min_grade, min_attendance }) {
  return request(`/terms/${encodeURIComponent(year)}`, {
    method: 'PUT',
    body: { periods, min_grade, min_attendance },
  })
}
