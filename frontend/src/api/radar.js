import { request } from './client.js'

const id = encodeURIComponent

const scope = ({ period, classId, subject } = {}) => ({ period: period || undefined, class_id: classId || undefined, subject: subject || undefined })

/** A Visão geral numa resposta só. period vazio é o período atual. */
export function getOverview(filters, signal) {
  return request('/radar/overview', { signal, query: scope(filters) })
}

/** A média de cada turma em cada período do ano letivo. */
export function getHistory(filters, signal) {
  return request('/radar/history', { signal, query: scope(filters) })
}

/** Sugestão de plano com IA: só vale se o professor salvar. */
export function suggestPlan({ classId, subject, period, skillCodes, studentIds }) {
  return request('/radar/interventions/suggestion', {
    method: 'POST',
    body: { class_id: classId, subject, period: period || undefined, skill_codes: skillCodes, student_ids: studentIds },
  })
}

export function discardSuggestion(suggestionId) {
  return request(`/radar/suggestions/${id(suggestionId)}/discard`, { method: 'POST' })
}

// ---- Conjuntos de questões ----

export function listKits({ skill } = {}, signal) {
  return request('/radar/kits', { signal, query: { skill: skill || undefined } })
}

export function createKit({ skillCode, subject, grade }) {
  return request('/radar/kits', { method: 'POST', body: { skill_code: skillCode, subject, grade } })
}

export function getKit(kitId, signal) {
  return request(`/radar/kits/${id(kitId)}`, { signal })
}

/** patch: { add, remove, reviewed, unreviewed } (ids) ou { edit } (a questão). */
export function updateKit(kitId, patch) {
  return request(`/radar/kits/${id(kitId)}`, { method: 'PATCH', body: patch })
}

export function getKitBank(kitId, signal) {
  return request(`/radar/kits/${id(kitId)}/bank`, { signal })
}

/** action: generate (IA cria o que falta), release ou reopen. */
export function kitAction(kitId, action) {
  return request(`/radar/kits/${id(kitId)}/${action}`, { method: 'POST' })
}

// ---- Investigações ----

export function listInvestigations({ classId, studentId, skill, interventionId, status } = {}, signal) {
  return request('/radar/investigations', {
    signal,
    query: {
      class_id: classId || undefined, student_id: studentId || undefined, skill: skill || undefined,
      intervention_id: interventionId || undefined, status: status || undefined,
    },
  })
}

export function startInvestigations({ kitId, classId, studentIds, interventionId }) {
  return request('/radar/investigations', {
    method: 'POST',
    body: { kit_id: kitId, class_id: classId, student_ids: studentIds, intervention_id: interventionId || undefined },
  })
}

export function getInvestigation(investigationId, signal) {
  return request(`/radar/investigations/${id(investigationId)}`, { signal })
}

export function closeInvestigation(investigationId) {
  return request(`/radar/investigations/${id(investigationId)}/close`, { method: 'POST' })
}

// ---- Aluno ----

export function listMyActivities(signal) {
  return request('/my-activities', { signal })
}

export function getMyActivity(activityId, signal) {
  return request(`/my-activities/${id(activityId)}`, { signal })
}

export function answerMyActivity(activityId, questionId, choice) {
  return request(`/my-activities/${id(activityId)}/answers`, { method: 'POST', body: { question_id: questionId, choice } })
}
