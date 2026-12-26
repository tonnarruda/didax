import { ApiError, ErrorCode, apiURL, authFetch, identityHeaders, request } from './client.js'

// Letramento · Produção Textual (SPEC-023). Rotas sob /v1/literacy.
const base = '/literacy'
const enc = encodeURIComponent

// Rubricas versionadas (Entrega B).
export const listRubrics = (filters = {}, signal) => request(`${base}/rubrics`, { query: filters, signal })
export const getRubric = (id, signal) => request(`${base}/rubrics/${enc(id)}`, { signal })
export const createRubric = (body) => request(`${base}/rubrics`, { method: 'POST', body })
export const newRubricVersion = (id, body) => request(`${base}/rubrics/${enc(id)}/versions`, { method: 'POST', body })
export const duplicateRubric = (id) => request(`${base}/rubrics/${enc(id)}/duplicate`, { method: 'POST' })

// Propostas (Entrega C).
const prompts = `${base}/writing/prompts`
export const listPrompts = (filters = {}, signal) => request(prompts, { query: filters, signal })
export const getPrompt = (id, signal) => request(`${prompts}/${enc(id)}`, { signal })
export const createPrompt = (body) => request(prompts, { method: 'POST', body })
export const updatePrompt = (id, body) => request(`${prompts}/${enc(id)}`, { method: 'PUT', body })
export const approvePrompt = (id) => request(`${prompts}/${enc(id)}/approve`, { method: 'POST' })
export const copyPrompt = (id) => request(`${prompts}/${enc(id)}/copy`, { method: 'POST' })
export const archivePrompt = (id) => request(`${prompts}/${enc(id)}/archive`, { method: 'POST' })
export const generatePrompt = (body) => request(`${prompts}/generate`, { method: 'POST', body })

// Atividades (Entrega D).
const activities = `${base}/activities`
export const listActivities = (filters = {}, signal) => request(activities, { query: filters, signal })
export const getActivity = (id, signal) => request(`${activities}/${enc(id)}`, { signal })
export const createActivity = (body) => request(activities, { method: 'POST', body })
export const publishActivity = (id) => request(`${activities}/${enc(id)}/publish`, { method: 'POST' })
export const closeActivity = (id) => request(`${activities}/${enc(id)}/close`, { method: 'POST' })

// Produções (Entregas E, F, J).
const subs = `${base}/writing/submissions`
export const openSubmission = (activityId) => request(subs, { method: 'POST', body: { activity_id: activityId } })
export const listSubmissions = (filters = {}, signal) => request(subs, { query: filters, signal })
export const getSubmission = (id, signal) => request(`${subs}/${enc(id)}`, { signal })
export const saveDraft = (id, content, expectedVersion) =>
  request(`${subs}/${enc(id)}/draft`, { method: 'PUT', body: { content, expected_version: expectedVersion } })
export const submitSubmission = (id) => request(`${subs}/${enc(id)}/submit`, { method: 'POST' })
export const startRewrite = (id) => request(`${subs}/${enc(id)}/rewrite`, { method: 'POST' })
export const retrySubmission = (id) => request(`${subs}/${enc(id)}/retry`, { method: 'POST' })
// D-17: sair da página entrega a redação digitada; presença adia a entrega por inatividade.
export const leaveSubmission = (id, content, expectedVersion) =>
  request(`${subs}/${enc(id)}/leave`, { method: 'POST', body: { content, expected_version: expectedVersion } })
export const touchSubmission = (id) => request(`${subs}/${enc(id)}/presence`, { method: 'POST' })
/** Entrega ao fechar a aba: fetch keepalive (a página pode morrer antes da resposta). */
export function leaveSubmissionOnUnload(id, content, expectedVersion) {
  const url = new URL(apiURL(`${subs}/${enc(id)}/leave`), window.location.origin)
  try {
    fetch(url, {
      method: 'POST',
      keepalive: true,
      credentials: 'include',
      headers: { 'Content-Type': 'application/json', ...identityHeaders() },
      body: JSON.stringify({ content, expected_version: expectedVersion }),
    })
  } catch {
    // Sem rede: a entrega por inatividade (10 min) fecha a redação no servidor.
  }
}
// D-18: a correção por IA é ação do professor.
export const correctWithAI = (ids) => request(`${subs}/correct`, { method: 'POST', body: { ids } })
/** Redações que esperam uma ação do professor (pedir correção, conferir leitura, tentar de novo). */
export const waitingForTeacher = (signal) => request(`${subs}/waiting`, { signal })
// D-19: correção pelo professor, sem IA.
export const getManualForm = (id, signal) => request(`${subs}/${enc(id)}/manual`, { signal })
export const saveManualAssessment = (id, body) => request(`${subs}/${enc(id)}/manual`, { method: 'POST', body })

// Correções (Entregas H, I).
const results = `${base}/assessments`
export const pendingReviews = (signal) => request(`${results}/pending`, { signal })
export const getResult = (id, signal) => request(`${results}/${enc(id)}`, { signal })
export const reviewResult = (id, body) => request(`${results}/${enc(id)}/review`, { method: 'POST', body })
export const publishResult = (id) => request(`${results}/${enc(id)}/publish`, { method: 'POST' })
export const reviseResult = (id, body) => request(`${results}/${enc(id)}/revise`, { method: 'POST', body })
export const publishBatch = (ids) => request(`${results}/publish`, { method: 'POST', body: { ids } })

// Manuscrito (Entrega F).
async function errorFrom(response) {
  let body = null
  try {
    body = await response.json()
  } catch {
    body = null
  }
  const e = body?.error
  return new ApiError({
    code: e?.code ?? ErrorCode.internal,
    message: e?.message ?? `HTTP ${response.status}`,
    retryable: e?.retryable ?? response.status >= 500,
    details: e?.details ?? [],
    status: response.status,
  })
}

/** Envia as fotos (ou o PDF) da redação manuscrita. */
export async function uploadHandwriting(id, files) {
  const form = new FormData()
  for (const f of files) form.append('files', f, f.name)
  const url = new URL(apiURL(`${subs}/${enc(id)}/upload`), window.location.origin)
  let response
  try {
    response = await authFetch(url, { method: 'POST', headers: { ...identityHeaders() }, credentials: 'include', body: form })
  } catch {
    throw new ApiError({ code: ErrorCode.offline, message: 'falha de rede', retryable: true, status: 0 })
  }
  if (!response.ok) throw await errorFrom(response)
  return response.json()
}

/** URL local (blob:) de uma página do manuscrito, para mostrar na tela. */
export async function handwritingPageURL(id, n) {
  const url = new URL(apiURL(`${subs}/${enc(id)}/files/${n}`), window.location.origin)
  const response = await authFetch(url, { headers: { ...identityHeaders() }, credentials: 'include' })
  if (!response.ok) throw await errorFrom(response)
  return URL.createObjectURL(await response.blob())
}

export const validateTranscription = (id, content) =>
  request(`${subs}/${enc(id)}/validate-transcription`, { method: 'POST', body: { content } })
export const teacherOpenSubmission = (activityId, studentId) =>
  request(`${activities}/${enc(activityId)}/students/${enc(studentId)}/submission`, { method: 'POST' })

// Redação ENEM (Fase 2).
const enem = `${base}/enem`
export const listTopics = (filters = {}, signal) => request(`${enem}/topics`, { query: filters, signal })
export const createTopic = (body) => request(`${enem}/topics`, { method: 'POST', body })
/** Rascunho de tema pela IA ({ grades, idea, area, difficulty }); não salva. */
export const generateTopic = (body) => request(`${enem}/topics/generate`, { method: 'POST', body })
export const useTopic = (id, grade) => request(`${enem}/topics/${enc(id)}/use`, { method: 'POST', body: { grade } })
export const enemProgress = (studentId = 'me', signal) => request(`${enem}/students/${enc(studentId)}/progress`, { signal })
export const enemTrack = (signal) => request(`${enem}/track`, { signal })
export const classEnemProgress = (classId, signal) => request(`${enem}/classes/${enc(classId)}/progress`, { signal })

// Fluência Leitora (Fase 3).
const reading = `${base}/reading`
export const listReadingTexts = (filters = {}, signal) => request(`${reading}/texts`, { query: filters, signal })
export const createReadingText = (body) => request(`${reading}/texts`, { method: 'POST', body })
export const updateReadingText = (id, body) => request(`${reading}/texts/${enc(id)}`, { method: 'PUT', body })
export const archiveReadingText = (id) => request(`${reading}/texts/${enc(id)}/archive`, { method: 'POST' })
export const restoreReadingText = (id) => request(`${reading}/texts/${enc(id)}/restore`, { method: 'POST' })
export const createReadingActivity = (body) => request(`${reading}/activities`, { method: 'POST', body })
export const listReadingActivities = (signal) => request(`${reading}/activities`, { signal })
export const getReadingActivity = (id, signal) => request(`${reading}/activities/${enc(id)}`, { signal })
export const listReadingAttempts = (id, signal) => request(`${reading}/activities/${enc(id)}/attempts`, { signal })
export const openReadingAttempt = (activityId) => request(`${reading}/attempts`, { method: 'POST', body: { activity_id: activityId } })
export const getReadingAttempt = (id, signal) => request(`${reading}/attempts/${enc(id)}`, { signal })
export const answerReading = (id, answers) => request(`${reading}/attempts/${enc(id)}/answers`, { method: 'POST', body: { answers } })
export const submitReading = (id) => request(`${reading}/attempts/${enc(id)}/submit`, { method: 'POST' })
export const adjustReading = (id, body) => request(`${reading}/attempts/${enc(id)}/adjust`, { method: 'POST', body })
export const confirmReadingProfile = (id, profile) => request(`${reading}/attempts/${enc(id)}/profile`, { method: 'POST', body: { profile } })
export const reviewReadingWords = (id, body) => request(`${reading}/attempts/${enc(id)}/words`, { method: 'POST', body })
export const adjustReadingProsody = (id, prosody_label, reason) => request(`${reading}/attempts/${enc(id)}/prosody`, { method: 'POST', body: { prosody_label, reason } })
export const rejectReading = (id, reason) => request(`${reading}/attempts/${enc(id)}/reject`, { method: 'POST', body: { reason } })
export const reopenReading = (id) => request(`${reading}/attempts/${enc(id)}/reopen`, { method: 'POST' })
/** Analisa de novo a mesma gravação; a versão atual fica guardada. */
export const reanalyzeReading = (id, reason) => request(`${reading}/attempts/${enc(id)}/reanalyze`, { method: 'POST', body: { reason } })
/** Libera outra gravação para o aluno de uma leitura rejeitada. */
export const rerecordReading = (id) => request(`${reading}/attempts/${enc(id)}/rerecord`, { method: 'POST' })
export const getReadingVersion = (id, number, signal) => request(`${reading}/attempts/${enc(id)}/versions/${number}`, { signal })
/** Leituras medidas à espera da decisão do professor. */
export const readingQueue = (signal) => request(`${reading}/queue`, { signal })
/** Conferência por amostragem das leituras aprovadas (coordenação). */
export const readingSample = (signal) => request(`${reading}/sample`, { signal })
export const drawReadingSample = () => request(`${reading}/sample/draws`, { method: 'POST' })
export const checkReadingSample = (id, ok, note = '') => request(`${reading}/attempts/${enc(id)}/check`, { method: 'POST', body: { ok, note } })
/** Relatório por turma e série; com class_id, também por aluno. */
export const readingReport = (filters = {}, signal) => request(`${reading}/report`, { query: filters, signal })
/** Baixa o relatório em 'csv' ou 'xlsx'. */
export async function downloadReadingReport(filters, format) {
  const response = await request(`${reading}/report/export`, { query: { ...filters, format }, raw: true })
  const url = URL.createObjectURL(await response.blob())
  const link = document.createElement('a')
  link.href = url
  link.download = (response.headers.get('Content-Disposition') ?? '').match(/filename="([^"]+)"/)?.[1] ?? `fluencia.${format}`
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
}
export const diagnoseReading = (id) => request(`${reading}/attempts/${enc(id)}/diagnosis`, { method: 'POST' })
export const setReadingLevel = (id, level, reason) => request(`${reading}/attempts/${enc(id)}/diagnosis`, { method: 'PUT', body: { level, reason } })
export const publishReading = (id) => request(`${reading}/attempts/${enc(id)}/publish`, { method: 'POST' })
export const readingHistory = (studentId = 'me', signal) => request(`${reading}/students/${enc(studentId)}/history`, { signal })

/** Envia a gravação de uma parte da leitura. */
export async function uploadReadingAudio(id, part, blob, seconds) {
  const form = new FormData()
  form.append('audio', blob, `leitura-${part}.webm`)
  form.append('part', part)
  form.append('duration', String(seconds))
  const url = new URL(apiURL(`${reading}/attempts/${enc(id)}/audio`), window.location.origin)
  let response
  try {
    response = await authFetch(url, { method: 'POST', headers: { ...identityHeaders() }, credentials: 'include', body: form })
  } catch {
    throw new ApiError({ code: ErrorCode.offline, message: 'falha de rede', retryable: true, status: 0 })
  }
  if (!response.ok) throw await errorFrom(response)
  return response.json()
}

/** URL local (blob:) da gravação de uma parte; version abre a de uma versão anterior. */
export async function readingAudioURL(id, part, version) {
  const url = new URL(apiURL(`${reading}/attempts/${enc(id)}/audio/${enc(part)}`), window.location.origin)
  if (version) url.searchParams.set('version', version)
  const response = await authFetch(url, { headers: { ...identityHeaders() }, credentials: 'include' })
  if (!response.ok) throw await errorFrom(response)
  return URL.createObjectURL(await response.blob())
}

// Evolução e intervenções (SPEC-023 Fase 4, PRD §15.6).
export const studentProgress = (studentId = 'me', signal) => request(`${base}/students/${enc(studentId)}/progress`, { signal })
export const classProgress = (classId, signal) => request(`${base}/classes/${enc(classId)}/progress`, { signal })
export const classInterventions = (classId, signal) => request(`${base}/classes/${enc(classId)}/interventions`, { signal })
export const literacyOverview = (signal) => request(`${base}/overview`, { signal })
/** Painel da coordenação e da direção (PRD §3.3, §12.3). */
export const literacyManagement = (signal) => request(`${base}/management`, { signal })
/** Intervenções do Letramento que a pessoa acompanha (todas as turmas dela). status opcional. */
export const literacyInterventions = (status, signal) => request(`${base}/interventions`, { signal, query: status ? { status } : undefined })
export const getLiteracyIntervention = (id, signal) => request(`${base}/interventions/${enc(id)}`, { signal })
/** Conclui a intervenção para os alunos que avançaram (D-23); os outros seguem. */
export const concludeIntervention = (id, studentIds) => request(`${base}/interventions/${enc(id)}/conclude`, { method: 'POST', body: { student_ids: studentIds } })
/** body: { student_ids, origin, recommendation } (um aluno ou um grupo da mesma turma). */
export const createIntervention = (body) => request(`${base}/interventions`, { method: 'POST', body })
export const updateIntervention = (id, body) => request(`${base}/interventions/${enc(id)}`, { method: 'PATCH', body })

// Pacote de correções do Letramento: saldo da escola, só para a gestão
// (coordenação, direção e administração; o professor recebe 403).
export const getPacks = (signal) => request(`${base}/packs`, { signal })
