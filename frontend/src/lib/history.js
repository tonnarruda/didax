/** Textos do histórico de alterações da escola (F0-06). */

export const HISTORY_ACTION = {
  'nota.lancar': 'Lançou nota',
  'nota.alterar': 'Alterou nota',
  'nota.sugerir': 'IA sugeriu nota',
  'letramento.publicar': 'Correção de produção publicada',
  'letramento.revisar': 'Correção de produção revisada',
  'avaliacao.publicar': 'Publicou avaliação',
  'periodo.fechar': 'Fechou período',
  'periodo.reabrir': 'Reabriu período',
  'calendario.alterar': 'Alterou o calendário',
  'turma.situacao': 'Mudou a situação da turma',
  'coordenacao.turmas': 'Mudou as turmas de um coordenador',
  'letramento.professores': 'Escolheu os professores com Letramento',
  'turma.virada': 'Passou a turma para o ano seguinte',
  'aluno.cadastrar': 'Cadastrou um aluno',
  'aluno.alterar': 'Alterou o cadastro de um aluno',
  'aluno.situacao': 'Mudou a situação de um aluno',
  'aluno.acesso': 'Deu acesso a um aluno',
  'matricula.criar': 'Matriculou um aluno',
  'matricula.encerrar': 'Encerrou a matrícula de um aluno',
  'matricula.transferir': 'Transferiu um aluno de turma',
  'professor.convidar': 'Convidou um professor',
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
  'investigacao.iniciar': 'Iniciou uma investigação',
  'investigacao.encerrar': 'Encerrou uma investigação',
  'investigacao.questoes': 'Mudou as questões de uma investigação',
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
  { value: 'turma', label: 'Turmas, coordenação e Letramento' },
  { value: 'observacao', label: 'Observações pedagógicas' },
  { value: 'intervencao', label: 'Intervenções' },
  { value: 'investigacao', label: 'Investigações' },
  { value: 'lgpd', label: 'Dados de alunos (LGPD)' },
  { value: 'responsavel', label: 'Responsáveis' },
  { value: 'gestao', label: 'Relatório executivo' },
]

/** O servidor devolve no máximo isto; acima, a tela avisa. */
export const HISTORY_LIMIT = 300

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
  folha: 'Folha de respostas',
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

const norm = (v) => String(v ?? '').normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLocaleLowerCase('pt-BR')

/** Pessoas que aparecem nas entradas, em ordem alfabética: o filtro "Quem". */
export function historyActors(items) {
  const names = new Set((items ?? []).map((e) => e.actor_name).filter(Boolean))
  return [...names].sort((a, b) => a.localeCompare(b, 'pt-BR'))
}

/**
 * A entrada bate com a busca (aluno, avaliação, turma ou o que mudou, sem
 * diferenciar acento) e com a pessoa escolhida? classNames: id → nome.
 */
export function matchesHistory(entry, { q = '', actor = '' } = {}, classNames = {}) {
  if (actor && entry.actor_name !== actor) return false
  const needle = norm(q.trim())
  if (!needle) return true
  const hay = [
    entry.target_label,
    entry.actor_name,
    entry.reason,
    HISTORY_ACTION[entry.action],
    ...(entry.class_ids ?? []).map((id) => classNames[id]),
    ...(entry.changes ?? []).flatMap((c) => [c.field, c.before, c.after]),
  ].map(norm).join(' ')
  return hay.includes(needle)
}
