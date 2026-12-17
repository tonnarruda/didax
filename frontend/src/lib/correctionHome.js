/**
 * Lista de avaliações para corrigir (PRD correcao-unificada, RN-U01): para
 * cada avaliação publicada, cada turma com quantos alunos receberam, quantos
 * entregaram e quantos já estão corrigidos. Regras puras, sem DOM.
 */

/** Alunos da turma que recebem a avaliação (atividade direcionada: só os escolhidos). */
function recipients(assessment, cls) {
  const ids = (cls?.students ?? []).map((s) => s.id)
  const only = assessment?.student_ids ?? []
  return only.length ? ids.filter((id) => only.includes(id)) : ids
}

/**
 * Linhas da lista: uma por avaliação, com as turmas. A ordem põe primeiro o
 * que tem trabalho (entregas sem correção), depois o resto, do mais novo
 * para o mais antigo.
 */
export function correctionOverview(assessments = [], classes = [], submissions = []) {
  const classById = Object.fromEntries(classes.map((c) => [c.id, c]))
  const out = []
  for (const a of assessments) {
    const turmas = (a.class_ids ?? []).map((cid) => {
      const subs = submissions.filter((s) => s.assessment_id === a.id && s.class_id === cid)
      const graded = subs.filter((s) => s.status === 'graded').length
      return {
        classId: cid,
        className: classById[cid]?.name || 'Turma',
        students: recipients(a, classById[cid]).length,
        received: subs.length,
        graded,
        toCorrect: subs.length - graded,
      }
    })
    const toCorrect = turmas.reduce((n, t) => n + t.toCorrect, 0)
    out.push({ id: a.id, title: a.title, subject: a.subject, grade: a.grade, updatedAt: a.updated_at ?? '', turmas, toCorrect })
  }
  out.sort((x, y) => (y.toCorrect > 0) - (x.toCorrect > 0) || String(y.updatedAt).localeCompare(String(x.updatedAt)))
  return out
}

/** "12 de 35 entregues · 8 corrigidas". */
export function turmaProgress(t) {
  if (!t.students && !t.received) return 'Nenhum aluno na turma'
  const parts = [`${t.received} de ${t.students} ${t.students === 1 ? 'entregue' : 'entregues'}`]
  if (t.received) parts.push(`${t.graded} ${t.graded === 1 ? 'corrigida' : 'corrigidas'}`)
  return parts.join(' · ')
}
