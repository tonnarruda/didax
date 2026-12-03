import { request } from './client.js'

export function getBNCCCoverage({ classId, year, bimester } = {}, signal) {
  return request('/reports/bncc-coverage', {
    signal,
    query: { class_id: classId, year, bimester },
  })
}
