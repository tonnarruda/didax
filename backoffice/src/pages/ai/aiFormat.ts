/**
 * Rótulos e formatos das telas de IA, provedores e monitoramento. Chave
 * desconhecida aparece crua: funcionalidade nova nunca some da tela.
 */

/** Funcionalidades (usage.Feature), com os nomes de backoffice.FeatureLabel. */
export const FEATURE_LABELS: Record<string, string> = {
  plano_gerar: 'Plano de aula',
  plano_revisar: 'Revisão de plano',
  plano_anual: 'Plano anual',
  plano_sequencia: 'Sequência didática',
  plano_perguntas: 'Perguntas do plano',
  questoes: 'Geração de questões',
  prova: 'Criação de avaliações',
  material: 'Materiais e adaptação',
  recuperacao: 'Recuperação',
  correcao_scan: 'Correção objetiva',
  correcao_aberta: 'Correção discursiva',
  correcao_aberta_lote: 'Correção discursiva em lote',
  correcao_transcricao: 'Transcrição de respostas',
  feedback: 'Análise de desempenho',
  chat: 'Assistente',
  quiz: 'Quiz',
  quiz_editar: 'Edição de quiz',
  letramento_proposta: 'Letramento: proposta',
  letramento_transcricao: 'Letramento: transcrição',
  letramento_correcao: 'Correção de redações',
  letramento_enem: 'Redação ENEM',
  desconhecida: 'Não identificada',
}

export const featureLabel = (key: string | null | undefined) => (key ? (FEATURE_LABELS[key] ?? key) : '—')

/** Tarefas do motor de IA (prompts), que é o que a rota escolhe. */
export const TASK_LABELS: Record<string, string> = {
  'plano-gerar': 'Gerar plano de aula',
  'plano-revisar': 'Revisar plano',
  'plano-anual': 'Gerar plano anual',
  'plano-anual-revisar': 'Revisar plano anual',
  'sequencia-unidade': 'Sequência da unidade',
  'perguntas-plano': 'Perguntas antes do plano',
  'chat-tuco': 'Assistente (chat)',
  questoes: 'Geração de questões',
  'correcao-aberta': 'Correção discursiva',
  'correcao-aberta-lote': 'Correção discursiva em lote',
  'transcricao-discursiva': 'Transcrição de discursivas',
  materiais: 'Materiais e adaptação',
  'materiais-gabarito': 'Gabarito de materiais',
  feedback: 'Análise de desempenho',
  quiz: 'Gerar quiz',
  'quiz-editar': 'Editar quiz',
  'quiz-respostas': 'Respostas do quiz',
  'letramento-proposta': 'Letramento: proposta',
  'letramento-transcricao': 'Letramento: transcrição',
  'letramento-correcao': 'Correção de redações',
  'letramento-enem': 'Redação ENEM',
  'letramento-enem-tema': 'Redação ENEM: tema',
}

export const taskLabel = (key: string) => TASK_LABELS[key] ?? key

const PROVIDER_LABELS: Record<string, string> = {
  anthropic: 'Anthropic',
  openai: 'OpenAI',
  google: 'Google',
  gemini: 'Google Gemini',
  mistral: 'Mistral',
  bedrock: 'AWS Bedrock',
}

export const providerLabel = (id: string | null | undefined) => (id ? (PROVIDER_LABELS[id] ?? id) : '—')

export const CREDIT_MODE_LABELS: Record<string, string> = { sombra: 'Só mede (sombra)', ativo: 'Ativo (bloqueia ao esgotar)' }

const usd = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'USD' })
const usdPrice = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'USD', minimumFractionDigits: 2, maximumFractionDigits: 4 })
const brlFine = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL', minimumFractionDigits: 2, maximumFractionDigits: 4 })

/** Micro-dólares → "US$ 12,34"; abaixo de 1 centavo vira "< US$ 0,01". */
export function formatMicroUSD(micro: number | null | undefined): string {
  if (micro == null) return '—'
  if (micro > 0 && micro < 10_000) return '< US$ 0,01'
  return usd.format(micro / 1e6)
}

/** Preço de lista (US$ por milhão de tokens). */
export const formatPrice = (v: number | null | undefined) => (v == null ? '—' : usdPrice.format(v))

/** Custo médio por operação, em reais, sem arredondar para zero. */
export function formatAvgCents(costCents: number, operations: number): string {
  if (!operations) return '—'
  const v = costCents / operations
  if (v > 0 && v < 0.01) return '< R$ 0,0001'
  return brlFine.format(v / 100)
}

/** Câmbio em centavos de real por dólar → "R$ 5,4200 / US$". */
export const formatFx = (brlPerUsdCents: number | null | undefined) => (brlPerUsdCents ? `${brlFine.format(brlPerUsdCents / 100)} / US$` : '—')

/** Tokens: "850", "12,4 mil", "3,2 mi". */
export function formatTokens(n: number | null | undefined): string {
  const v = Number(n ?? 0)
  if (v >= 1_000_000) return `${(v / 1_000_000).toLocaleString('pt-BR', { maximumFractionDigits: 1 })} mi`
  if (v >= 1_000) return `${(v / 1_000).toLocaleString('pt-BR', { maximumFractionDigits: 1 })} mil`
  return v.toLocaleString('pt-BR')
}

/** Hoje em AAAA-MM-DD no fuso de Brasília (o do backend para vigência). */
export function todayBRT(now = new Date()): string {
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Sao_Paulo', year: 'numeric', month: '2-digit', day: '2-digit' }).format(now)
}

/** AAAA-MM-DD somado de n dias, sem fuso. */
export function addDays(day: string, n: number): string {
  const [y, m, d] = day.split('-').map(Number)
  const dt = new Date(Date.UTC(y, m - 1, d + n))
  return dt.toISOString().slice(0, 10)
}

/** Dias entre duas datas AAAA-MM-DD, contando as duas. */
export function daysBetween(from: string, to: string): number {
  const a = Date.parse(`${from}T00:00:00Z`)
  const b = Date.parse(`${to}T00:00:00Z`)
  if (Number.isNaN(a) || Number.isNaN(b)) return 0
  return Math.round((b - a) / 86_400_000) + 1
}

/** "AAAA-MM-DD" → "DD/MM/AAAA" sem passar por Date. */
export const formatDay = (d: string | null | undefined) => (d && /^\d{4}-\d{2}-\d{2}$/.test(d) ? d.split('-').reverse().join('/') : (d ?? '—'))

/** Número digitado em pt-BR ("3,75", "1.000,5") ou com ponto ("3.75"); undefined se não for número ≥ 0. */
export function parseDecimal(raw: string): number | undefined {
  let s = raw.trim()
  if (!s) return undefined
  if (s.includes(',')) s = s.replace(/\./g, '').replace(',', '.')
  if (!/^\d+(\.\d+)?$/.test(s)) return undefined
  return Number(s)
}

/** Segundos → "3 d 4 h", "2 h 10 min", "45 min". */
export function formatDuration(seconds: number): string {
  const s = Math.max(0, Math.floor(seconds))
  const d = Math.floor(s / 86_400)
  const h = Math.floor((s % 86_400) / 3600)
  const m = Math.floor((s % 3600) / 60)
  if (d) return `${d} d ${h} h`
  if (h) return `${h} h ${m} min`
  return `${m} min`
}
