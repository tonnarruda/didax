import { request } from './client.js'

/** Nome da escola dona do endereço. Público: roda antes do login. */
export async function fetchSchoolBySlug(slug, signal) {
  return request(`/schools/by-slug/${encodeURIComponent(slug)}`, { signal, auth: false, skipRefresh: true })
}
