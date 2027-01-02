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
 * de fora; roster traz também os alunos sem dificuldade. As evidências de um aluno vêm de getDiagnosis com studentId e skill.
 */
export function getAttention({ period, classId, subject, skill, onlyDifficulty, roster } = {}, signal) {
  return request('/diagnosis/attention', {
    signal,
    query: {
      period: period || undefined, class_id: classId || undefined, subject: subject || undefined,
      skill: skill || undefined, status: onlyDifficulty ? 'difficulty' : undefined,
      roster: roster ? '1' : undefined,
    },
  })
}

/**
 * Gera a atividade de recuperação a partir do diagnóstico (F2-07): rascunho,
 * direcionado aos alunos sinalizados. O servidor recalcula o diagnóstico;
 * studentIds vazio são todos os sinalizados nas habilidades.
 */
export function generateRecovery({ interventionId, classId, subject, period, skillCodes, studentIds, count, difficulties }, signal) {
  return request('/diagnosis/recovery', {
    method: 'POST',
    signal,
    body: {
      // F2-08: com intervention_id, a atividade entra numa intervenção em
      // andamento; sem, abre uma nova.
      intervention_id: interventionId || undefined,
      class_id: classId || undefined, subject: subject || undefined, period: period || undefined,
      skill_codes: skillCodes, student_ids: studentIds, count, difficulties,
    },
  })
}
