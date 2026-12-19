/** Grupo de falhas 5xx por causa (boErrorGroupJSON em ops.go). */
export interface ErrorGroup {
  fingerprint: string
  method: string
  route: string
  status: number
  code: string
  message: string
  count: number
  schools: number
  first_at: string
  last_at: string
  last_request_id: string
}

/** Pedidos recusados (4xx), contados por rota e motivo. */
export interface ClientErrorGroup {
  method: string
  route: string
  status: number
  code: string
  count: number
  schools: number
  last_at: string
}

/** GET /ops/summary?hours= */
export interface OpsSummary {
  now: string
  started_at: string
  uptime_seconds: number
  version: string
  database: { ok: boolean; latency_ms: number; error?: string }
  window_hours: number
  errors_total: number
  groups: ErrorGroup[]
  dropped_events: number
  /** null quando o repositório não conta 4xx (diferente de "nenhum"). */
  client_errors: ClientErrorGroup[] | null
  client_errors_total: number
}

/**
 * Ocorrência de uma causa (GET /ops/events). Só os campos que a tela pode
 * mostrar: o backend já não grava corpo nem parâmetros, e a tela ignora
 * qualquer outro campo que venha (§3.8).
 */
export interface ErrorEvent {
  at: string
  request_id: string
  status: number
  code: string
  message: string
  cause_type: string
  cause_detail: string
  school_id: string
  school_name: string
  role: string
  stack: string
}

/** Linha do painel de qualidade da IA (AIQualityRow em app/backoffice/aiquality.go). */
export interface AIQualityRow {
  feature: string
  calls_only: boolean
  calls: number
  errors: number
  failure_rate: number | null
  avg_cost_micro_usd: number | null
}

export interface AIQuality {
  days: number
  since: string
  rows: AIQualityRow[]
  total: AIQualityRow
}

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

export const FAILURE_LABELS: Record<string, string> = {
  internal: 'Erro interno',
  panic: 'Pânico (falha não tratada)',
  ai_unavailable: 'IA indisponível',
  ai_invalid_output: 'Resposta inválida da IA',
  ai_timeout: 'IA demorou demais',
}

export const REFUSAL_LABELS: Record<string, string> = {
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

/** Papéis de quem fez a requisição no app das escolas. */
export const APP_ROLE_LABELS: Record<string, string> = {
  administrador: 'Administrador da escola',
  diretor: 'Diretor',
  coordenador: 'Coordenador',
  professor: 'Professor',
  aluno: 'Aluno',
}

export const AI_FEATURE_LABELS: Record<string, string> = {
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

/** Códigos de falha que indicam o provedor de IA fora ou instável. */
export const AI_FAILURE_CODES = ['ai_unavailable', 'ai_timeout', 'ai_invalid_output']
