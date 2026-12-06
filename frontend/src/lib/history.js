/** Textos do histórico de alterações da escola (F0-06). */

export const HISTORY_ACTION = {
  'nota.lancar': 'Lançou nota',
  'nota.alterar': 'Alterou nota',
  'nota.sugerir': 'IA sugeriu nota',
  'avaliacao.publicar': 'Publicou avaliação',
  'periodo.fechar': 'Fechou período',
  'periodo.reabrir': 'Reabriu período',
  'calendario.alterar': 'Alterou o calendário',
  'turma.situacao': 'Mudou a situação da turma',
  'coordenacao.turmas': 'Mudou as turmas de um coordenador',
  'turma.virada': 'Passou a turma para o ano seguinte',
  'lgpd.exportar': 'Exportou os dados de um aluno (LGPD)',
  'lgpd.anonimizar': 'Anonimizou um aluno (LGPD)',
  'lgpd.excluir': 'Excluiu um aluno sem histórico (LGPD)',
  'observacao.ler': 'Leu as observações pedagógicas de um aluno',
  'observacao.registrar': 'Registrou uma observação pedagógica',
  'observacao.alterar': 'Alterou uma observação pedagógica',
  'observacao.excluir': 'Apagou uma observação pedagógica',
  'intervencao.registrar': 'Registrou uma intervenção pedagógica',
  'intervencao.alterar': 'Alterou uma intervenção pedagógica',
  'intervencao.situacao': 'Mudou a situação de uma intervenção',
  'intervencao.atividade': 'Mudou as atividades de uma intervenção',
  'gestao.relatorio_executivo': 'Gerou o relatório executivo',
  'responsavel.portal': 'Mudou o que o portal dos responsáveis mostra',
  'responsavel.vincular': 'Vinculou um responsável a um aluno',
  'responsavel.revogar': 'Revogou o vínculo de um responsável',
}

export const HISTORY_GROUPS = [
  { value: '', label: 'Todas as alterações' },
  { value: 'nota', label: 'Notas' },
  { value: 'avaliacao', label: 'Publicação de avaliação' },
  { value: 'periodo', label: 'Fechamento de período' },
  { value: 'calendario', label: 'Calendário' },
  { value: 'turma', label: 'Situação da turma' },
]

export const HISTORY_WINDOWS = [
  { value: 7, label: 'Últimos 7 dias' },
  { value: 30, label: 'Últimos 30 dias' },
  { value: 90, label: 'Últimos 90 dias' },
  { value: 365, label: 'Último ano' },
]

export const HISTORY_ORIGIN = {
  app: 'Na tela',
  gabarito: 'Correção pelo gabarito',
  ia: 'Sugestão da IA',
}

export const HISTORY_ROLE = {
  professor: 'Professor(a)',
  coordenador: 'Coordenação',
  administrador: 'Administração',
  diretor: 'Direção',
}

/** "8 → 9"; sem valor antes, só o novo; sem valor depois, "removido". */
export function changeText({ before, after }) {
  if (!before) return after
  if (!after) return `${before} → removido`
  return `${before} → ${after}`
}
