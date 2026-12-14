import { ApiError, ErrorCode, apiURL, authFetch, identityHeaders, request, FETCH_CREDENTIALS } from './client.js'

// Folha de respostas com QR (SPEC-021).

const asm = (id) => `/assessments/${encodeURIComponent(id)}`
const batch = (id) => `/scan-batches/${encodeURIComponent(id)}`
const page = (id) => `/scan-pages/${encodeURIComponent(id)}`

/** Baixa o PDF com uma folha por aluno da turma (SC-01). */
export async function downloadSheets(assessmentId, classId) {
  const response = await request(`${asm(assessmentId)}/answer-sheets.pdf`, { raw: true, query: classId ? { class_id: classId } : {} })
  const blob = await response.blob()
  const filename = (response.headers.get('Content-Disposition') ?? '').match(/filename="([^"]+)"/)?.[1] ?? 'folhas-de-resposta.pdf'
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
}

export const createBatch = (assessmentId) => request(`${asm(assessmentId)}/scan-batches`, { method: 'POST' })
export const listBatches = (assessmentId, signal) => request(`${asm(assessmentId)}/scan-batches`, { signal })
export const getBatch = (id, signal) => request(batch(id), { signal })
export const review = (pageId, answers) => request(`${page(pageId)}/review`, { method: 'POST', body: { answers } })
export const reprocess = (pageId) => request(`${page(pageId)}/reprocess`, { method: 'POST' })
export const discard = (pageId) => request(page(pageId), { method: 'DELETE' })

/**
 * Envia um arquivo ao lote. Um por requisição (SC-10): o envio grande não
 * passa inteiro pelo proxy e a tela mostra o progresso por arquivo.
 */
export async function uploadFile(batchId, file, signal) {
  const form = new FormData()
  form.append('file', file, file.name)
  let response
  try {
    response = await authFetch(new URL(apiURL(`${batch(batchId)}/files`), window.location.origin), {
      method: 'POST',
      headers: { ...identityHeaders() },
      credentials: FETCH_CREDENTIALS,
      body: form,
      signal,
    })
  } catch (cause) {
    if (cause?.name === 'AbortError') throw cause
    throw new ApiError({ code: ErrorCode.offline, message: 'falha de rede', retryable: true, status: 0 })
  }
  let body = null
  try {
    body = await response.json()
  } catch {
    body = null
  }
  if (!response.ok) {
    const envelope = body?.error
    const message = envelope?.message ?? (response.status === 413 ? 'arquivo grande demais' : `HTTP ${response.status}`)
    throw new ApiError({
      code: envelope?.code ?? ErrorCode.internal,
      message,
      retryable: envelope?.retryable ?? response.status >= 500,
      details: envelope?.details ?? [],
      status: response.status,
      userMessage: message,
    })
  }
  return body?.pages ?? []
}

/**
 * Carrega a imagem da página como data: URL. Precisa dos cabeçalhos de
 * identidade, e a CSP do app aceita data: em img-src, não blob:.
 */
export async function pageImageURL(pageId, signal) {
  const response = await authFetch(apiURL(`${page(pageId)}/image`), {
    headers: identityHeaders(),
    credentials: FETCH_CREDENTIALS,
    signal,
  })
  if (!response.ok) throw new Error(`HTTP ${response.status}`)
  const blob = await response.blob()
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(reader.result)
    reader.onerror = () => reject(reader.error)
    reader.readAsDataURL(blob)
  })
}
