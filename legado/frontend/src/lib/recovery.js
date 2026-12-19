/**
 * Recuperação gerada a partir do diagnóstico (F2-07). O servidor recalcula
 * quem está em dificuldade ou hipótese; aqui só o que a tela escolhe e mostra.
 */
import { pct, statusInfo } from './diagnosis.js'

/** Quantidade de questões oferecida (o servidor aceita de 1 a 20). */
export const RECOVERY_COUNTS = [3, 5, 8, 10]
export const RECOVERY_DEFAULT_COUNT = 5

/** Nível das questões. A recuperação começa mais fácil por padrão. */
export const RECOVERY_LEVELS = [
  { id: 'gradual', label: 'Começar mais fácil', hint: 'Questões fáceis e médias.', difficulties: ['easy', 'medium'] },
  { id: 'easy', label: 'Só fáceis', hint: 'Só questões fáceis, para retomar a base.', difficulties: ['easy'] },
  { id: 'mixed', label: 'Fáceis, médias e difíceis', hint: 'Todos os níveis, para quem está perto do critério.', difficulties: ['easy', 'medium', 'hard'] },
]

export function levelOf(id) {
  return RECOVERY_LEVELS.find((l) => l.id === id) ?? RECOVERY_LEVELS[0]
}

/** Os alunos da habilidade que são da turma escolhida (a lista pode juntar turmas). */
export function recoveryCandidates(group, classId) {
  return (group?.students ?? []).filter((st) => st.class_id === classId)
}

/** "Bruno Carvalho · Dificuldade, 0%". */
export function candidateLabel(st) {
  return `${st.student_name || 'Aluno sem nome'} · ${statusInfo(st.status).short}, ${pct(st.percent)}`
}

/**
 * Resumo da origem para o editor da atividade: as habilidades e, por aluno,
 * a situação no diagnóstico. nameOf(id) dá o nome (o servidor guarda só o id).
 */
export function recoveryOrigin(recovery, nameOf = (id) => id) {
  if (!recovery) return null
  const students = (recovery.students ?? []).map((st) => ({
    id: `${st.student_id}|${st.skill_code}`,
    text: `${nameOf(st.student_id) || 'Aluno removido'} · ${statusInfo(st.status).short.toLowerCase()} em ${st.skill_code}, ${pct(st.percent)}`,
  }))
  const day = recovery.diagnosed_at ? new Date(recovery.diagnosed_at) : null
  return {
    skills: (recovery.skill_codes ?? []).join(', '),
    when: day && !Number.isNaN(day.getTime()) ? day.toLocaleDateString('pt-BR') : '',
    students,
  }
}
