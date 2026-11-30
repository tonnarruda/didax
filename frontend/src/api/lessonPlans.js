/**
 * Módulo Plano de Aula — uma função por rota de
 * specs/002-plano-aula/api.md.
 *
 * Mantido separado do cliente HTTP para que a UI nunca monte caminho nem
 * método: renomear uma rota mexe só aqui.
 */

import { ApiError, ErrorCode, apiURL, authFetch, identityHeaders, request } from './client.js'

const base = '/lesson-plans'

/** FR-26 — estado de primeiro acesso do professor. */
export function getOnboarding(signal) {
  return request(`${base}/onboarding`, { signal })
}

/** FR-19..FR-21 — listagem com filtros, busca e paginação. */
export function listPlans(filters = {}, signal) {
  const {
    subject,
    grade,
    classId,
    year,
    status,
    origin,
    kind,
    favorite,
    shared,
    q,
    limit,
    cursor,
  } = filters

  return request(base, {
    signal,
    query: {
      subject,
      grade,
      class_id: classId,
      year,
      status,
      origin,
      kind,
      favorite: favorite ? 'true' : undefined,
      shared: shared ? 'true' : undefined,
      q,
      limit,
      cursor,
    },
  })
}

export function getPlan(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}`, { signal })
}

/** FR-01 — criação manual. */
export function createPlan({ info, content }, signal) {
  return request(base, { method: 'POST', body: { info, content }, signal })
}

/** P2.1: perguntas que a IA faria antes de gerar (de 0 a 3). */
export function clarifyPlan(wizard, signal) {
  return request(`${base}/clarify`, { method: 'POST', body: wizard, signal })
}

function apiErrorFrom(envelope, status) {
  return new ApiError({
    code: envelope?.code ?? ErrorCode.internal,
    message: envelope?.message ?? `HTTP ${status}`,
    retryable: envelope?.retryable ?? status >= 500,
    details: envelope?.details ?? [],
    status,
    userMessage: envelope?.message ?? `HTTP ${status}`,
  })
}

/** Lê o SSE do generate (P2.4): avisa cada seção e devolve o plano do fim. */
async function readPlanStream(response, onProgress) {
  const reader = response.body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''
  for (;;) {
    const { value, done } = await reader.read()
    if (done) break
    buffer += decoder.decode(value, { stream: true })
    let cut
    while ((cut = buffer.indexOf('\n\n')) >= 0) {
      const raw = buffer.slice(0, cut)
      buffer = buffer.slice(cut + 2)
      let name = 'message'
      let data = ''
      for (const line of raw.split('\n')) {
        if (line.startsWith('event: ')) name = line.slice(7)
        else if (line.startsWith('data: ')) data += line.slice(6)
      }
      const payload = data ? JSON.parse(data) : null
      if (name === 'progress') onProgress?.(payload?.section)
      else if (name === 'plan') return payload
      else if (name === 'error') throw apiErrorFrom(payload?.error, payload?.status ?? 500)
    }
  }
  throw new ApiError({ code: ErrorCode.offline, message: 'a conexão caiu antes do fim da geração', retryable: true, status: 0 })
}

/**
 * FR-02 — gera o plano pelo wizard.
 *
 * Sem arquivo, o corpo é JSON; com arquivo, multipart: o PDF do livro vai em
 * "book_file" (plano anual) e o material de referência em "reference_file"
 * (plano de aula, P2.3). `files` aceita o File do livro direto, por
 * compatibilidade, ou { book, reference }.
 *
 * Com `onProgress`, pede o stream (P2.4) e chama onProgress(seção) conforme
 * a IA escreve cada parte do plano.
 */
export async function generatePlan(wizard, signal, files = null, onProgress = null) {
  const { book = null, reference = null } = files instanceof File ? { book: files } : (files ?? {})
  if (!book && !reference && !onProgress) {
    return request(`${base}/generate`, { method: 'POST', body: wizard, signal })
  }

  let body
  const headers = { ...identityHeaders() }
  if (book || reference) {
    body = new FormData()
    body.append('payload', JSON.stringify(wizard))
    if (book) body.append('book_file', book, book.name)
    if (reference) body.append('reference_file', reference, reference.name)
  } else {
    body = JSON.stringify(wizard)
    headers['Content-Type'] = 'application/json'
  }
  const url = new URL(apiURL(`${base}/generate`), window.location.origin)
  if (onProgress) url.searchParams.set('stream', '1')

  let response
  try {
    response = await authFetch(url, { method: 'POST', headers, credentials: 'include', body, signal })
  } catch (cause) {
    if (cause?.name === 'AbortError') throw cause
    throw new ApiError({ code: ErrorCode.offline, message: 'falha de rede', retryable: true, status: 0 })
  }
  if ((response.headers.get('Content-Type') ?? '').startsWith('text/event-stream')) {
    return readPlanStream(response, onProgress)
  }
  let json = null
  try {
    json = await response.json()
  } catch {
    json = null
  }
  if (!response.ok) throw apiErrorFrom(json?.error, response.status)
  return json
}

/**
 * Busca habilidades BNCC por código/palavra-chave. stage (EI, EF, EM) fixa a
 * etapa: no Infantil vem toda a etapa; Fundamental e Médio seguem a série.
 */
export function searchBNCCSkills(q, { stage, subject, grade, limit = 20, signal } = {}) {
  return request('/bncc/skills', {
    signal,
    query: { q: q || undefined, stage: stage || undefined, subject, grade, limit },
  })
}

/** FR-13 — edição parcial. `expectedVersion` é obrigatório (FR-18). */
export function updatePlan(id, { expectedVersion, info, content, year }, signal) {
  return request(`${base}/${encodeURIComponent(id)}`, {
    method: 'PATCH',
    body: { expected_version: expectedVersion, info, content, year },
    signal,
  })
}

const action = (id, path, method = 'POST') => (signal) =>
  request(`${base}/${encodeURIComponent(id)}${path}`, { method, signal })

export const publishPlan = (id, signal) => action(id, '/publish')(signal)
export function approvePlan(id, review = {}, signal) {
  const body = {}
  if (review.comment) body.comment = review.comment
  if (review.dueAt) body.due_at = review.dueAt
  return request(`${base}/${encodeURIComponent(id)}/approve`, {
    method: 'POST',
    body: Object.keys(body).length ? body : undefined,
    signal,
  })
}
export function returnPlan(id, review = {}, signal) {
  return request(`${base}/${encodeURIComponent(id)}/return`, {
    method: 'POST',
    body: { comment: review.comment, due_at: review.dueAt },
    signal,
  })
}
export const submitPlanForReview = (id, signal) => action(id, '/submit-review')(signal)
export const duplicatePlan = (id, signal) => action(id, '/duplicate')(signal)
export const archivePlan = (id, signal) => action(id, '/archive')(signal)
export const unarchivePlan = (id, signal) => action(id, '/unarchive')(signal)
export const restorePlan = (id, signal) => action(id, '/restore')(signal)

/** FR-24 — envia para a lixeira; não apaga. */
export const trashPlan = (id, signal) => action(id, '', 'DELETE')(signal)

/**
 * FR-37 — exclui em definitivo um plano que está na lixeira.
 *
 * Irreversível: apaga o documento e todo o histórico de versões.
 */
export const purgePlan = (id, signal) => action(id, '/purge', 'DELETE')(signal)

/** FR-37 — esvazia a lixeira do ator. Devolve `{purged}`. */
export function emptyTrash(signal) {
  return request(`${base}/trash/empty`, { method: 'POST', signal })
}

/** FR-22 — favoritar / desfavoritar. */
export function setFavorite(id, favorite, signal) {
  return request(`${base}/${encodeURIComponent(id)}/favorite`, {
    method: favorite ? 'PUT' : 'DELETE',
    signal,
  })
}

/** FR-15 — histórico de versões. */
export function listVersions(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}/versions`, { signal })
}

export function getVersion(id, number, signal) {
  return request(`${base}/${encodeURIComponent(id)}/versions/${number}`, { signal })
}

/** FR-16 — restaurar uma versão gera uma versão nova. */
export function restoreVersion(id, number, signal) {
  return request(`${base}/${encodeURIComponent(id)}/versions/${number}/restore`, {
    method: 'POST',
    signal,
  })
}

/** FR-17 — comparar duas versões. */
export function diffVersions(id, from, to, signal) {
  return request(`${base}/${encodeURIComponent(id)}/versions/diff`, {
    query: { from, to },
    signal,
  })
}

/** FR-27 — compartilhar com professor, turma ou escola. */
export function sharePlan(id, { target, targetId, access }, signal) {
  return request(`${base}/${encodeURIComponent(id)}/shares`, {
    method: 'POST',
    body: { target, target_id: targetId, access },
    signal,
  })
}

/** FR-28 — revogar compartilhamento. */
export function unsharePlan(id, shareId, signal) {
  return request(
    `${base}/${encodeURIComponent(id)}/shares/${encodeURIComponent(shareId)}`,
    { method: 'DELETE', signal }
  )
}

/**
 * FR-31..FR-33 — ação de IA.
 *
 * Ações que alteram o plano devolvem `{plan, summary}`. `generate_slides` e
 * `generate_assessment` devolvem `{handoff}` e não tocam no plano.
 */
export function applyAI(id, { action: aiAction, section, instruction, expectedVersion }, signal) {
  return request(`${base}/${encodeURIComponent(id)}/ai/${aiAction}`, {
    method: 'POST',
    body: {
      expected_version: expectedVersion,
      section,
      instruction,
    },
    signal,
  })
}

/** Semente persistida do plano para prova ou material. */
export function getHandoff(module, signal) {
  return request(`/handoffs/${encodeURIComponent(module)}`, { signal })
}

/**
 * FR-30 — exportação.
 *
 * Dispara o download no navegador. Passa pelo fetch em vez de abrir a URL numa
 * aba porque os cabeçalhos de identidade precisam ir na requisição — uma
 * navegação direta não os carregaria.
 */
export async function exportPlan(id, format) {
  const response = await authFetch(
    `${apiURL(`${base}/${encodeURIComponent(id)}/export`)}?format=${format}`,
    { headers: identityHeaders(), credentials: 'include' }
  )
  if (!response.ok) {
    const payload = await response.json().catch(() => null)
    throw new Error(payload?.error?.message ?? `HTTP ${response.status}`)
  }

  const disposition = response.headers.get('Content-Disposition') ?? ''
  const match = /filename="([^"]+)"/.exec(disposition)
  const filename = match?.[1] ?? `plano-de-aula.${format}`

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
 * Abre o plano em HTML e dispara a impressão do navegador (Salvar como PDF).
 *
 * Não gera PDF no servidor — o HTML exportado já tem CSS de impressão
 * (@media print). O professor escolhe "Salvar como PDF" no diálogo do sistema.
 */
export async function printPlanPDF(id) {
  const response = await authFetch(
    `${apiURL(`${base}/${encodeURIComponent(id)}/export`)}?format=html`,
    { headers: identityHeaders(), credentials: 'include' }
  )
  if (!response.ok) {
    const payload = await response.json().catch(() => null)
    throw new Error(payload?.error?.message ?? `HTTP ${response.status}`)
  }

  const html = await response.text()
  const win = window.open('', '_blank')
  if (!win) {
    throw new Error('Permita pop-ups neste site para imprimir o plano em PDF.')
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

/* ---------------------------------------------------- aulas (P1.1, P1.2) --- */

/** Aulas agendadas do plano: eventos do calendário ligados a ele. */
export function listLessons(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}/lessons`, { signal })
}

/** Agenda uma aula do plano numa turma e data (AAAA-MM-DD). */
export function scheduleLesson(id, { classId, date, startTime }, signal) {
  return request(`${base}/${encodeURIComponent(id)}/lessons`, {
    method: 'POST',
    body: { class_id: classId, date, start_time: startTime || undefined },
    signal,
  })
}

export function unscheduleLesson(id, lessonId, signal) {
  return request(`${base}/${encodeURIComponent(id)}/lessons/${encodeURIComponent(lessonId)}`, {
    method: 'DELETE',
    signal,
  })
}

/** Gera os rascunhos das aulas de uma unidade do plano anual. */
export function generateSequence(annualId, { periodIndex, unitIndex, classId, dates, durationMinutes }, signal) {
  return request(`${base}/${encodeURIComponent(annualId)}/sequence`, {
    method: 'POST',
    body: {
      period_index: periodIndex,
      unit_index: unitIndex,
      class_id: classId,
      dates,
      duration_minutes: durationMinutes || undefined,
    },
    signal,
  })
}

/** Gera o plano completo sobre um rascunho da sequência. */
export function completeLesson(id, { expectedVersion }, signal) {
  return request(`${base}/${encodeURIComponent(id)}/complete`, {
    method: 'POST',
    body: { expected_version: expectedVersion },
    signal,
  })
}

/* ------------------------------------------------- P3: registro e versões --- */

/** Registra como foi a aula (P3.1): outcome = completa | parcial | nao_dada. */
export function recordLesson(id, lessonId, { outcome, carryover, notes }, signal) {
  return request(`${base}/${encodeURIComponent(id)}/lessons/${encodeURIComponent(lessonId)}/record`, {
    method: 'PUT',
    body: { outcome, carryover, notes },
    signal,
  })
}

/** Versões adaptadas do plano (P3.3). */
export function listAdaptations(id, signal) {
  return request(`${base}/${encodeURIComponent(id)}/adaptations`, { signal })
}

/** Cria (ou devolve, se já existe) a versão adaptada: adapt_asd | adapt_adhd | adapt_low_literacy. */
export function createAdaptation(id, action, signal) {
  return request(`${base}/${encodeURIComponent(id)}/adaptations`, { method: 'POST', body: { action }, signal })
}
