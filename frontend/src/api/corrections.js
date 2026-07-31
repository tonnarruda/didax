import { request } from './client.js'

const base = '/corrections'

export function list(filters = {}, signal) {
  return request(base, { query: filters, signal })
}

export function get(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}`, { signal })
}

export function create(submission, signal) {
  return request(base, { method: 'POST', body: submission, signal })
}

export function grade(id, input, signal) {
  return request(`${base}/${encodeURIComponent(id)}/grade`, {
    method: 'POST',
    body: input,
    signal,
  })
}

/** Corrige pelo gabarito (nota 0–10 conforme pesos das questões). */
export function autoGrade(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}/auto-grade`, {
    method: 'POST',
    signal,
  })
}

export function suggestFeedback(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}/ai/feedback`, {
    method: 'POST',
    signal,
  })
}
