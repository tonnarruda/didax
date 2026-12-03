/**
 * Relatórios do PRD §6.3 (F1-12). A tabela vem pronta da API (a mesma do
 * PDF); aqui ficam as abas, os filtros e o caminho até o registro de origem.
 */

export const REPORTS = [
  { id: 'turma', label: 'Por turma', hint: 'Média, alunos em atenção e correções de cada turma.' },
  { id: 'disciplina', label: 'Por disciplina', hint: 'Desempenho de cada disciplina das turmas.' },
  { id: 'aluno', label: 'Por aluno', hint: 'Média de cada aluno. Clique num aluno para ver as notas dele por avaliação.' },
  { id: 'avaliacao', label: 'Por avaliação', hint: 'Cada avaliação que entrou na conta, com o ID.' },
  { id: 'professor', label: 'Por professor', hint: 'Desempenho das turmas e disciplinas de cada professor.' },
  { id: 'evolucao', label: 'Evolução', hint: 'Média por período, no ano letivo inteiro.' },
]

export function isReport(id) {
  return REPORTS.some((r) => r.id === id)
}

/**
 * Para onde leva a linha. Aluno não tem página própria para a escola: a linha
 * filtra o relatório por avaliação por ele.
 */
export function refTarget(ref) {
  if (!ref) return null
  if (ref.type === 'class') return { path: `/turmas/${ref.id}` }
  if (ref.type === 'assessment') return { path: `/avaliacoes/${ref.id}` }
  if (ref.type === 'student') return { report: 'avaliacao', studentId: ref.id }
  return null
}

/** Filtros que valem para o relatório (a evolução ignora o período). */
export function filtersFor(kind, f) {
  const out = { classId: f.classId, subject: f.subject, teacherId: f.teacherId, studentId: f.studentId }
  if (kind !== 'evolucao') out.period = f.period
  return out
}
