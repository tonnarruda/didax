import { ONBOARDING_LABELS, type School } from '@/api/schools'
import { Badge, type Tone } from '@/ui'
import { formatNumber } from '@/utils/format'

const ONBOARDING_TONES: Record<string, Tone> = { aguardando_direcao: 'warn', estrutura: 'warn', aguardando_ia: 'info', em_uso: 'ok' }

export function OnboardingBadge({ value, stalledDays }: { value: string; stalledDays?: number }) {
  const label = ONBOARDING_LABELS[value] ?? (value || '—')
  const stalled = value !== 'em_uso' && (stalledDays ?? 0) > 0
  return (
    <Badge tone={ONBOARDING_TONES[value] ?? 'neutral'} title={stalled ? `Parada há ${stalledDays} dia(s)` : undefined}>
      {label}
      {stalled ? ` · ${stalledDays}d` : ''}
    </Badge>
  )
}

/** "12 / 20" (ativos / limite); sem limite: "12 / sem limite". */
export function teachersText(s: Pick<School, 'teachers_active' | 'teacher_limit'>): string {
  return `${formatNumber(s.teachers_active)} / ${s.teacher_limit ? formatNumber(s.teacher_limit) : 'sem limite'}`
}

export const CONTRACT_STATUS_LABELS: Record<string, string> = {
  vigente: 'Vigente',
  substituido: 'Substituído',
  encerrado: 'Encerrado',
  renovado: 'Renovado',
}

export const HISTORY_ACTIONS: Record<string, string> = {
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

export const HISTORY_ROLES: Record<string, string> = {
  professor: 'Professor(a)',
  coordenador: 'Coordenação',
  administrador: 'Administração',
  diretor: 'Direção',
}
