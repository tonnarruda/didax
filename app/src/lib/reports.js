/** Abas e visões das telas de relatórios e diagnóstico no padrão do legado. */

export const REPORT_TABS = [
  { id: 'turma', label: 'Por turma', hint: 'Média, alunos em atenção e correções de cada turma.' },
  { id: 'disciplina', label: 'Por disciplina', hint: 'Desempenho de cada disciplina das turmas.' },
  { id: 'aluno', label: 'Por aluno', hint: 'Média de cada aluno. Clique num aluno para ver as notas dele por avaliação.' },
  { id: 'avaliacao', label: 'Por avaliação', hint: 'Cada avaliação que entrou na conta, com o ID.' },
  { id: 'professor', label: 'Por professor', hint: 'Desempenho das turmas e disciplinas de cada professor.' },
  { id: 'evolucao', label: 'Evolução', hint: 'Média por período, no ano letivo inteiro.' },
  { id: 'comparativo', label: 'Comparativo', hint: 'Dois períodos, ou dois anos, lado a lado.' },
  { id: 'bncc', label: 'Cobertura BNCC', hint: 'Habilidades da BNCC que já apareceram em planos publicados no bimestre.' },
]

/** Aba de relatório pedida na URL; valor desconhecido volta para turma. */
export function reportTab(id) {
  return REPORT_TABS.find((tab) => tab.id === id) ?? REPORT_TABS[0]
}

/** Visões do diagnóstico. O professor vê o recorte das próprias turmas. */
export function diagnosisViews(role) {
  const school = role === 'professor' ? 'Minhas turmas' : 'Escola'
  return [
    { id: 'escola', label: school },
    { id: 'atencao', label: 'Alunos em atenção' },
    { id: 'turma', label: 'Turma' },
    { id: 'aluno', label: 'Aluno' },
  ]
}

/** Nota no formato brasileiro, com uma casa. */
export function formatScore(value) {
  if (value == null || Number.isNaN(Number(value))) return '—'
  return Number(value).toLocaleString('pt-BR', { minimumFractionDigits: 1, maximumFractionDigits: 1 })
}

/** Linhas da tabela do relatório a partir do resumo da API. */
export function summaryRows(tab, summary) {
  const source = {
    turma: summary?.classes ?? [],
    disciplina: summary?.subjects ?? [],
    aluno: summary?.students ?? [],
    avaliacao: summary?.assessments ?? [],
    professor: summary?.teachers ?? [],
    evolucao: summary?.classes ?? [],
    comparativo: summary?.classes ?? [],
  }[tab] ?? []
  return source.map((row) => ({
    id: row.class_id ?? row.id,
    name: row.name,
    average: row.average ?? 0,
    graded: row.graded ?? 0,
    attention: (row.attention ?? 0) > 0 || (row.average ?? 0) < 6,
  }))
}

/** Linhas do boletim: nota só aparece com o período fechado. */
export function reportCardRows(card) {
  return (card?.subjects ?? []).map((row) => ({
    subject: row.subject,
    className: row.class,
    status: row.status,
    grade: row.status === 'fechado' && row.grade != null ? formatScore(row.grade) : 'em andamento',
  }))
}
