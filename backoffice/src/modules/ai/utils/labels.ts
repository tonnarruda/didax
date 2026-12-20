// Rótulos das funcionalidades de IA (usage.Feature no backend,
// domain/usage/call.go). Chave desconhecida aparece crua, nunca some.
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

export const featureLabel = (key: string | null | undefined) => (key ? (AI_FEATURE_LABEL[key] ?? key) : '—')

/**
 * Provedor de um modelo pelo prefixo: o uso real não grava o provedor, e o
 * prefixo "claude-" identifica os modelos da Anthropic.
 */
export function providerOf(model: string): string {
  return /^(anthropic\.)?claude-/.test(model) ? 'Anthropic' : 'Não identificado'
}

// Nome de exibição dos provedores pelo id que o backend usa. Id
// desconhecido aparece cru: um provedor novo funciona sem mexer aqui.
const PROVIDER_LABEL: Record<string, string> = {
  anthropic: 'Anthropic',
  openai: 'OpenAI',
  google: 'Google',
  gemini: 'Google Gemini',
  mistral: 'Mistral',
  bedrock: 'AWS Bedrock',
}

export const providerLabel = (id: string | null | undefined) => (id ? (PROVIDER_LABEL[id] ?? id) : '—')
