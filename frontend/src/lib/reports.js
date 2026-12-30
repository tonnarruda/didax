/**
 * Relatórios do PRD §6.3 (F1-12). A tabela vem pronta da API (a mesma do
 * PDF); aqui ficam as abas, os filtros e o caminho até o registro de origem.
 */

export const REPORTS = [
  { id: 'turma', label: 'Por turma', hint: 'Média, alunos abaixo da média mínima e correções de cada turma.' },
  { id: 'disciplina', label: 'Por disciplina', hint: 'Desempenho de cada disciplina das turmas.' },
  { id: 'aluno', label: 'Por aluno', hint: 'Média de cada aluno. Clique num aluno para ver as notas dele por avaliação.' },
  { id: 'avaliacao', label: 'Por avaliação', hint: 'Cada avaliação que entrou na conta, com o ID.' },
  { id: 'professor', label: 'Por professor', hint: 'Desempenho das turmas e disciplinas de cada professor.' },
  { id: 'evolucao', label: 'Evolução', hint: 'Média por período, no ano letivo inteiro.' },
  { id: 'comparativo', label: 'Comparativo', hint: 'Dois períodos, ou dois anos, lado a lado.' },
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

/**
 * Filtros que valem para o relatório: a evolução ignora o período; só o
 * comparativo (F4-04) leva o segundo período.
 */
export function filtersFor(kind, f) {
  const out = { classId: f.classId, subject: f.subject, teacherId: f.teacherId, studentId: f.studentId }
  if (kind !== 'evolucao') out.period = f.period
  if (kind === 'comparativo') out.compare = f.compare
  return out
}

/**
 * Trocar o período A do comparativo pode deixar o B de outro tipo (período
 * contra ano) ou igual ao A: aí o B volta ao padrão do servidor.
 */
export function compareAfterPeriodChange(nextPeriod, compare) {
  if (!compare) return ''
  const isYear = (v) => /^\d{4}$/.test(v)
  return isYear(nextPeriod) === isYear(compare) && nextPeriod !== compare ? compare : ''
}
