import { request } from './client.js'

/** O próximo passo de cada turma e disciplina do professor (F-03). */
export function getNextSteps(signal) {
  return request('/next-steps', { signal })
}

/** Adia um passo por sete dias, só para quem pede (F03-5). */
export function snoozeNextStep({ classId, subject, step }) {
  return request('/next-steps/snooze', { method: 'POST', body: { class_id: classId, subject, step } })
}

/** Desfaz o adiamento. */
export function resumeNextStep({ classId, subject, step }) {
  return request('/next-steps/snooze', { method: 'DELETE', query: { class_id: classId, subject, step } })
}
