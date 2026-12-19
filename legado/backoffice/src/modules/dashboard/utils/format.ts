/**
 * Formatação própria do Dashboard. Fica no módulo porque o utils/format.ts
 * compartilhado não tem micro-dólar.
 */

/** Micro-dólar (1e-6 US$) → "US$ 12,34"; abaixo de 1 centavo, "< US$ 0,01". */
export function formatMicroUSD(micro: number | null | undefined): string {
  if (micro == null) return '—'
  if (micro > 0 && micro < 10_000) return '< US$ 0,01'
  return (micro / 1e6).toLocaleString('pt-BR', { style: 'currency', currency: 'USD' })
}

/** Nome da funcionalidade que originou a chamada de IA (mesma tabela do backoffice antigo). */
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

export const featureLabel = (key: string) => AI_FEATURE_LABEL[key] ?? key

/** Tipos de item "Precisa de atenção" (backend app/backoffice/attention.go). */
export const ATTENTION_LABEL: Record<string, string> = {
  cobranca_vencida: 'Cobrança vencida',
  margem_negativa: 'Margem negativa',
  franquia_acabando: 'Franquia de IA acabando',
  contrato_vencido: 'Contrato vencido',
  contrato_vencendo: 'Contrato vencendo',
  onboarding_parado: 'Onboarding parado',
}

/** Itens de atenção com dado financeiro só aparecem para quem tem a permissão. */
export const ATTENTION_PERMISSION: Record<string, 'financeiro' | 'comercial' | undefined> = {
  cobranca_vencida: 'financeiro',
  margem_negativa: 'financeiro',
  contrato_vencido: 'comercial',
  contrato_vencendo: 'comercial',
}

/** "3 dias, 4 h" a partir de segundos. */
export function formatUptime(seconds: number | null | undefined): string {
  if (seconds == null) return '—'
  const d = Math.floor(seconds / 86400)
  const h = Math.floor((seconds % 86400) / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  if (d > 0) return `${d} d, ${h} h`
  if (h > 0) return `${h} h, ${m} min`
  return `${m} min`
}
