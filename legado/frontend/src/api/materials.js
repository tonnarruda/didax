import { request } from './client.js'

const base = '/materials'

export function list(filters = {}, signal) {
  return request(base, { query: filters, signal })
}

export function get(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}`, { signal })
}

export function create(material, signal) {
  return request(base, { method: 'POST', body: material, signal })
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

export function publish(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}/publish`, { method: 'POST', signal })
}

export function fromHandoff(seed, signal) {
  return request(`${base}/from-handoff`, { method: 'POST', body: seed, signal })
}

async function download(id, format, fallback) {
  const response = await request(`${base}/${encodeURIComponent(id)}/export`, { query: { format }, raw: true })
  const blob = await response.blob()
  const disposition = response.headers.get('Content-Disposition') ?? ''
  const filename = disposition.match(/filename="([^"]+)"/)?.[1] ?? fallback
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
}

export function exportHTML(id) {
  return download(id, 'html', 'material.html')
}

/** Baixa o material em PDF, gerado no servidor (sem abrir a impressão). */
export function downloadPDF(id) {
  return download(id, 'pdf', 'material.pdf')
}
