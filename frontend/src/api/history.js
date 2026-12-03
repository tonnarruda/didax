import { request } from './client.js'

/** Histórico de alterações da escola (F0-06): direção e coordenação. */
export function listSchoolHistory({ group, classId, days } = {}, signal) {
  return request('/school-history', { query: { group, class_id: classId, days }, signal })
}
