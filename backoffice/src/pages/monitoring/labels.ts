/** Códigos de erro da API em português. Código desconhecido aparece cru. */
const CODE_LABELS: Record<string, string> = {
  internal: 'Erro interno',
  panic: 'Falha não tratada',
  unavailable: 'Serviço indisponível',
  ai_unavailable: 'IA indisponível',
  ai_invalid_output: 'Resposta inválida da IA',
  ai_timeout: 'IA demorou demais',
  unauthenticated: 'Sem sessão ou sessão vencida',
  forbidden: 'Sem permissão',
  not_found: 'Não encontrado',
  validation_failed: 'Dados inválidos',
  conflict: 'Conflito',
  version_conflict: 'Editado por outra pessoa',
  rate_limited: 'Muitas tentativas',
  ai_quota_exhausted: 'Cota de IA da escola esgotada',
  ai_teacher_limit_reached: 'Limite de IA do professor',
  ai_credits_insufficient: 'Créditos de IA insuficientes',
  account_disabled: 'Conta desativada',
  school_suspended: 'Escola desativada',
}

export const codeLabel = (code: string | null | undefined) => (code ? (CODE_LABELS[code] ?? code) : '—')

export const WINDOWS = [
  { value: '1', label: 'Última hora' },
  { value: '24', label: 'Últimas 24 horas' },
  { value: '168', label: 'Últimos 7 dias' },
]

export const AI_PERIODS = [
  { value: '7', label: 'Últimos 7 dias' },
  { value: '30', label: 'Últimos 30 dias' },
  { value: '90', label: 'Últimos 90 dias' },
]
