/**
 * Alunos com dificuldade sem intervenção (F-02): textos e agrupamento da
 * tela. A conta é do servidor; aqui nada é somado de novo.
 */

const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`

export const PENDING_TITLE = 'Alunos com dificuldade sem intervenção'

/** A explicação do número, com o critério da escola. */
export function pendingHelp(c) {
  const cut = c ? ` (acerto abaixo de ${c.difficulty_below}%, com evidência suficiente)` : ''
  return `Alunos com dificuldade identificada em alguma habilidade${cut} e nenhuma intervenção em andamento para ela. Cada aluno conta uma vez. Hipótese de dificuldade não entra.`
}

/** "8 de 10 alunos têm evidência suficiente para o diagnóstico". */
export function baseText(d) {
  const has = d.students_conclusive === 1 ? 'tem' : 'têm'
  return `${d.students_conclusive} de ${plural(d.students_enrolled, 'aluno', 'alunos')} ${has} evidência suficiente para o diagnóstico`
}

/** "2 alunos aguardam nova avaliação"; '' quando ninguém aguarda. */
export function waitingText(d) {
  const n = d.students_waiting ?? 0
  return n ? `${plural(n, 'aluno aguarda', 'alunos aguardam')} nova avaliação` : ''
}

/**
 * A frase de quando não há número a mostrar; '' com pendência. Só diz que
 * todos têm acompanhamento quando é verdade: falta de dado e intervenção
 * concluída sem medir não são boa notícia (F02-13, F02-5).
 */
export function calmMessage(d) {
  switch (d?.state) {
    case 'pending':
      return ''
    case 'insufficient_data':
      return 'Ainda não há dados suficientes para dizer quem está com dificuldade. O número aparece quando houver avaliações corrigidas com habilidades BNCC.'
    case 'awaiting_evaluation':
      return 'Nenhum aluno com dificuldade está sem intervenção. Falta avaliar de novo quem já teve uma concluída.'
    default:
      if (d?.students_in_difficulty === 0) return 'Nenhum aluno com dificuldade identificada até agora.'
      return d?.students_in_difficulty > 0
        ? 'Todos os alunos com dificuldade identificada têm acompanhamento.'
        : 'Nenhum aluno com dificuldade identificada está sem intervenção.'
  }
}

/** As três maiores, na ordem do servidor, e quantas ficaram fora. */
export function topThree(list) {
  const items = list ?? []
  return { shown: items.slice(0, 3), more: Math.max(0, items.length - 3) }
}

/**
 * Os alunos de uma habilidade por turma e disciplina: a intervenção é de uma
 * turma e de uma disciplina, então cada grupo tem o próprio botão.
 */
export function byClass(skill) {
  const groups = new Map()
  for (const st of skill?.students ?? []) {
    const key = `${st.class_id}|${st.subject}`
    if (!groups.has(key)) groups.set(key, { key, classId: st.class_id, className: st.class_name, subject: st.subject, students: [] })
    groups.get(key).students.push(st)
  }
  return [...groups.values()].sort((a, b) => a.className.localeCompare(b.className, 'pt-BR', { numeric: true }) || a.subject.localeCompare(b.subject, 'pt-BR'))
}

/** "Já teve intervenção, concluída em 29/12/2026"; '' para quem nunca teve. */
export function historyText(st) {
  if (!st?.had_intervention) return ''
  const day = st.intervention_closed_at ? new Date(st.intervention_closed_at) : null
  return day && !Number.isNaN(day.getTime()) ? `Já teve intervenção, concluída em ${day.toLocaleDateString('pt-BR')}` : 'Já teve intervenção'
}

/** O número de alunos de uma habilidade: "4 alunos". */
export function studentsCount(n) {
  return plural(n, 'aluno', 'alunos')
}
