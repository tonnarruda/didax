import { apiURL, authFetch, identityHeaders, request } from './client.js'
import { postWithProgress } from './stream.js'

const base = '/assessments'

export function list(filters = {}, signal) {
  return request(base, { query: filters, signal })
}

export function get(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}`, { signal })
}

export function create(assessment, signal) {
  return request(base, { method: 'POST', body: assessment, signal })
}

export function update(id, patch, signal) {
  return request(`${base}/${encodeURIComponent(id)}`, { method: 'PATCH', body: patch, signal })
}

export function remove(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}`, { method: 'DELETE', signal })
}

/**
 * Com `onProgress`, pede o stream e chama onProgress({ done, total, retry })
 * a cada questão que a IA termina de escrever.
 */
export function generate(input, signal, onProgress = null) {
  if (onProgress) return postWithProgress(`${base}/generate`, input, { signal, onProgress })
  return request(`${base}/generate`, { method: 'POST', body: input, signal })
}

export function fromHandoff(seed, signal) {
  return request(`${base}/from-handoff`, { method: 'POST', body: seed, signal })
}

export function publish(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}/publish`, { method: 'POST', signal })
}

function exportQuery(format, options = {}) {
  const params = new URLSearchParams({
    format,
    include_header: String(Boolean(options.include_header)),
    header_variant: String(options.header_variant ?? 0),
    layout: options.layout || 'one_column',
    include_points: String(Boolean(options.include_points)),
    include_source: String(Boolean(options.include_source)),
    include_answer_key: String(Boolean(options.include_answer_key)),
  })
  return params.toString()
}

/** Baixa a prova (html ou docx/.doc). */
export async function exportAssessment(id, format, options = {}) {
  const response = await authFetch(
    `${apiURL(`${base}/${encodeURIComponent(id)}/export`)}?${exportQuery(format, options)}`,
    { headers: identityHeaders(), credentials: 'include' },
  )
  if (!response.ok) {
    const payload = await response.json().catch(() => null)
    throw new Error(payload?.error?.message ?? `HTTP ${response.status}`)
  }

  const disposition = response.headers.get('Content-Disposition') ?? ''
  const match = /filename="([^"]+)"/.exec(disposition)
  const filename = match?.[1] ?? `prova.${format === 'docx' ? 'doc' : 'html'}`

  const blob = await response.blob()
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
}

/**
 * Abre a prova em HTML e dispara a impressão do navegador (Salvar como PDF).
 */
export async function printAssessmentPDF(id, options = {}) {
  const response = await authFetch(
    `${apiURL(`${base}/${encodeURIComponent(id)}/export`)}?${exportQuery('html', options)}`,
    { headers: identityHeaders(), credentials: 'include' },
  )
  if (!response.ok) {
    const payload = await response.json().catch(() => null)
    throw new Error(payload?.error?.message ?? `HTTP ${response.status}`)
  }

  const html = await response.text()
  const win = window.open('', '_blank')
  if (!win) {
    throw new Error('Permita pop-ups neste site para imprimir a prova em PDF.')
  }

  win.document.open()
  win.document.write(html)
  win.document.close()
  win.focus()

  const trigger = () => {
    try {
      win.print()
    } catch {
      /* janela fechada pelo usuário */
    }
  }

  if (win.document.readyState === 'complete') {
    setTimeout(trigger, 200)
  } else {
    win.addEventListener('load', () => setTimeout(trigger, 200), { once: true })
  }
}
