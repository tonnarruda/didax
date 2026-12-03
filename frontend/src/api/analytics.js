import { request } from './client.js'

/**
 * Indicadores (F1-08). period vazio é o período atual; "2026-2" um período;
 * "2026" o ano todo. Os outros filtros são opcionais.
 */
export function getAnalytics({ period, classId, subject, grade, teacherId, studentId, assessmentId } = {}, signal) {
  return request('/analytics', {
    signal,
    query: {
      period: period || undefined, class_id: classId || undefined, subject: subject || undefined, grade: grade || undefined,
      teacher_id: teacherId || undefined, student_id: studentId || undefined, assessment_id: assessmentId || undefined,
    },
  })
}
