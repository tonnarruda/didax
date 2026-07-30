import { request } from './client.js'

const base = '/questions'

export function list(filters = {}, signal) {
  return request(base, { query: filters, signal })
}

export function get(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}`, { signal })
}

export function create(question, signal) {
  return request(base, { method: 'POST', body: question, signal })
}

export function update(id, patch, signal) {
  return request(`${base}/${encodeURIComponent(id)}`, { method: 'PATCH', body: patch, signal })
}

export function remove(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}`, { method: 'DELETE', signal })
}

export function generate(input, signal) {
  return request(`${base}/generate`, { method: 'POST', body: input, signal })
}
