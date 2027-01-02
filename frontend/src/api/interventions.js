import { request } from './client.js'

/** Intervenções pedagógicas (F2-08). status: active, done ou canceled. */
export function listInterventions({ classId, status } = {}, signal) {
  return request('/interventions', { signal, query: { class_id: classId || undefined, status: status || undefined } })
}

export function getIntervention(id, signal) {
  return request(`/interventions/${encodeURIComponent(id)}`, { signal })
}

/**
 * Registra a intervenção a partir do diagnóstico. O servidor recalcula quem
 * está em atenção; studentIds vazio são todos os sinalizados.
 */
export function createIntervention({ classId, subject, period, skillCodes, studentIds, title, notes, responsibleId, plan, suggestionId }) {
  return request('/interventions', {
    method: 'POST',
    body: {
      class_id: classId, subject: subject || undefined, period: period || undefined, skill_codes: skillCodes,
      student_ids: studentIds, title, notes, responsible_id: responsibleId || undefined,
      plan: plan ?? undefined, suggestion_id: suggestionId || undefined,
    },
  })
}

/** Muda título, anotações, plano ou situação (só os campos enviados). */
export function updateIntervention(id, patch) {
  return request(`/interventions/${encodeURIComponent(id)}`, { method: 'PATCH', body: patch })
}

export function linkActivity(id, assessmentId) {
  return request(`/interventions/${encodeURIComponent(id)}/activities`, { method: 'POST', body: { assessment_id: assessmentId } })
}

export function unlinkActivity(id, assessmentId) {
  return request(`/interventions/${encodeURIComponent(id)}/activities/${encodeURIComponent(assessmentId)}`, { method: 'DELETE' })
}

/**
 * Alunos com dificuldade sem intervenção (F-02), no recorte de quem pede:
 * total, habilidades, turmas e quem aguarda nova avaliação.
 */
export function getPendingInterventions({ classId, period, subject } = {}, signal) {
  return request('/interventions/pending', { signal, query: { class_id: classId || undefined, period: period || undefined, subject: subject || undefined } })
}

/** Só o total, para a escola sem o recurso de intervenções (F02-9). */
export function getPendingInterventionsTotal(signal) {
  return request('/interventions/pending/total', { signal })
}
