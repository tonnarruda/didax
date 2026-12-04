import { request } from './client.js'

/**
 * Diagnóstico por habilidade (F2-02). period vazio é o ano letivo inteiro.
 * As evidências (avaliações e questões) só vêm com skill.
 */
export function getDiagnosis({ period, classId, subject, studentId, skill } = {}, signal) {
  return request('/diagnosis', {
    signal,
    query: {
      period: period || undefined, class_id: classId || undefined, subject: subject || undefined,
      student_id: studentId || undefined, skill: skill || undefined,
    },
  })
}
