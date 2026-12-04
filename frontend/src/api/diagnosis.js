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

/**
 * Alunos em atenção por habilidade (F2-04). onlyDifficulty deixa as hipóteses
 * de fora. As evidências de um aluno vêm de getDiagnosis com studentId e skill.
 */
export function getAttention({ period, classId, subject, skill, onlyDifficulty } = {}, signal) {
  return request('/diagnosis/attention', {
    signal,
    query: {
      period: period || undefined, class_id: classId || undefined, subject: subject || undefined,
      skill: skill || undefined, status: onlyDifficulty ? 'difficulty' : undefined,
    },
  })
}
