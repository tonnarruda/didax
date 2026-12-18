import type { Tone } from '@/components'

/** Rótulos do módulo Escolas (mesmos termos do backoffice antigo). */

export const SCHOOL_STATUS: Record<string, { label: string; tone: Tone }> = {
  active: { label: 'Ativa', tone: 'ok' },
  suspended: { label: 'Desativada', tone: 'danger' },
}

export const USER_STATUS: Record<string, { label: string; tone: Tone }> = {
  pending: { label: 'Aguardando senha', tone: 'warn' },
  active: { label: 'Ativo', tone: 'ok' },
  disabled: { label: 'Desativado', tone: 'neutral' },
}

export const ROLE_LABEL: Record<string, string> = {
  administrador: 'Administrador',
  diretor: 'Diretor',
  coordenador: 'Coordenador',
  professor: 'Professor',
  aluno: 'Aluno',
}

/** O backoffice cadastra só a gestão da escola (SPEC-025 BO-02). */
export const STAFF_ROLES = ['administrador', 'diretor', 'coordenador']

export const ONBOARDING: Record<string, { label: string; tone: Tone }> = {
  aguardando_direcao: { label: 'Aguardando a direção', tone: 'warn' },
  estrutura: { label: 'Montando turmas', tone: 'warn' },
  aguardando_ia: { label: 'Sem plano com IA', tone: 'info' },
  em_uso: { label: 'Em uso', tone: 'ok' },
}

export const FINANCE: Record<string, { label: string; tone: Tone }> = {
  em_dia: { label: 'Em dia', tone: 'ok' },
  em_atraso: { label: 'Em atraso', tone: 'danger' },
  sem_contrato: { label: 'Sem contrato', tone: 'neutral' },
}

export const CHARGE_STATUS: Record<string, { label: string; tone: Tone }> = {
  a_vencer: { label: 'A vencer', tone: 'info' },
  vencida: { label: 'Vencida', tone: 'danger' },
  paga: { label: 'Paga', tone: 'ok' },
  isenta: { label: 'Isenta', tone: 'neutral' },
  cancelada: { label: 'Cancelada', tone: 'neutral' },
}

export const ENTRY_KIND: Record<string, string> = { pagamento: 'Pagamento', ajuste: 'Ajuste', estorno: 'Estorno' }

export const CONTRACT_STATUS: Record<string, string> = {
  vigente: 'Vigente',
  substituido: 'Substituído',
  encerrado: 'Encerrado',
  renovado: 'Renovado',
}

export const DIVERGENCE_LABEL: Record<string, string> = {
  vagas: 'Vagas de professor',
  franquia: 'Franquia de IA por mês',
  creditos_por_professor: 'Créditos por professor',
  modulos: 'Módulos',
}

export const MODULE_LABEL: Record<string, string> = { gestao: 'Gestão', fluencia: 'Letramento' }

export const CREDITS_MODE: Record<string, string> = { sombra: 'Sombra (registra, não bloqueia)', ativo: 'Ativo (bloqueia sem saldo)' }

export const GRANT_REASON: Record<string, string> = {
  pacote_vendido: 'Pacote vendido',
  cortesia: 'Cortesia',
  piloto: 'Piloto',
  compensacao: 'Compensação',
}

export const AI_FEATURE_LABEL: Record<string, string> = {
  plano_gerar: 'Gerar plano de aula',
  plano_revisar: 'Revisar plano com IA',
  plano_anual: 'Gerar plano anual',
  plano_sequencia: 'Gerar aulas da unidade',
  plano_perguntas: 'Perguntas antes de gerar o plano',
  questoes: 'Banco de questões',
  prova: 'Gerar prova',
  material: 'Material didático',
  recuperacao: 'Recuperação pelo diagnóstico',
  correcao_scan: 'Correção por scan',
  correcao_aberta: 'Correção de discursivas',
  correcao_aberta_lote: 'Correção de discursivas por questão',
  correcao_transcricao: 'Leitura das discursivas no papel',
  feedback: 'Feedback de correção',
  chat: 'Chat do Tuco',
  quiz: 'Gerar quiz',
  quiz_editar: 'Editar quiz com IA',
  letramento_proposta: 'Letramento: gerar proposta',
  letramento_transcricao: 'Letramento: transcrever manuscrito',
  letramento_correcao: 'Letramento: corrigir produção',
  letramento_enem: 'Letramento: corrigir redação ENEM',
  desconhecida: 'Origem desconhecida',
}

export const HISTORY_ACTION: Record<string, string> = {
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
}

export const HISTORY_GROUPS = [
  { value: 'nota', label: 'Notas' },
  { value: 'avaliacao', label: 'Publicação de avaliação' },
  { value: 'periodo', label: 'Fechamento de período' },
  { value: 'calendario', label: 'Calendário' },
  { value: 'turma', label: 'Turmas, coordenação e Letramento' },
  { value: 'observacao', label: 'Observações pedagógicas' },
  { value: 'intervencao', label: 'Intervenções' },
  { value: 'lgpd', label: 'Dados de alunos (LGPD)' },
  { value: 'responsavel', label: 'Responsáveis' },
  { value: 'gestao', label: 'Relatório executivo' },
]

export const HISTORY_WINDOWS = [
  { value: '7', label: 'Últimos 7 dias' },
  { value: '30', label: 'Últimos 30 dias' },
  { value: '90', label: 'Últimos 90 dias' },
  { value: '365', label: 'Último ano' },
]

export const HISTORY_ROLE: Record<string, string> = {
  professor: 'Professor(a)',
  coordenador: 'Coordenação',
  administrador: 'Administração',
  diretor: 'Direção',
}

export const HISTORY_ORIGIN: Record<string, string> = {
  app: 'Na tela',
  gabarito: 'Correção pelo gabarito',
  ia: 'Sugestão da IA',
  folha: 'Folha de respostas',
}

/** Rótulo e tom de um código da API; código desconhecido aparece como veio. */
export function lookup(map: Record<string, { label: string; tone: Tone }>, key: string | undefined): { label: string; tone: Tone } {
  return (key && map[key]) || { label: key || '—', tone: 'neutral' }
}

/** Micro-dólar (1e-6 US$) → "US$ 12,34". */
export function formatMicroUSD(micro: number | null | undefined): string {
  if (micro == null) return '—'
  if (micro > 0 && micro < 10_000) return '< US$ 0,01'
  return (micro / 1e6).toLocaleString('pt-BR', { style: 'currency', currency: 'USD' })
}

/** "2026-03" → "mar/2026". */
export function monthLabel(period = ''): string {
  const [y, m] = period.split('-')
  const names = ['jan', 'fev', 'mar', 'abr', 'mai', 'jun', 'jul', 'ago', 'set', 'out', 'nov', 'dez']
  const n = names[Number(m) - 1]
  return n ? `${n}/${y}` : period
}
