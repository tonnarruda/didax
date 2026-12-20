const usd = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'USD' })
const usdPrice = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'USD', minimumFractionDigits: 2, maximumFractionDigits: 4 })

/** Micro-dólares → "US$ 12,34"; uso real abaixo de 1 centavo vira "< US$ 0,01". */
export function formatMicroUSD(micro: number | null | undefined): string {
  if (micro == null) return '—'
  if (micro > 0 && micro < 10_000) return '< US$ 0,01'
  return usd.format(micro / 1e6)
}

/** Preço de lista (US$ por milhão de tokens), com até 4 casas. */
export const formatPrice = (v: number, currency = 'USD') =>
  currency === 'USD' ? usdPrice.format(v) : new Intl.NumberFormat('pt-BR', { style: 'currency', currency, maximumFractionDigits: 4 }).format(v)

/** Tokens: "850", "12,4 mil", "3,2 mi". */
export function formatTokens(n: number | null | undefined): string {
  const v = Number(n ?? 0)
  if (v >= 1_000_000) return `${(v / 1_000_000).toLocaleString('pt-BR', { maximumFractionDigits: 1 })} mi`
  if (v >= 1_000) return `${(v / 1_000).toLocaleString('pt-BR', { maximumFractionDigits: 1 })} mil`
  return v.toLocaleString('pt-BR')
}

/** Hoje em AAAA-MM-DD no fuso de Brasília (o mesmo que o backend usa para vigência). */
export function todayBRT(now = new Date()): string {
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Sao_Paulo', year: 'numeric', month: '2-digit', day: '2-digit' }).format(now)
}

/**
 * Número digitado em pt-BR ("3,75", "1.000,5") ou com ponto ("3.75").
 * Devolve undefined quando não é um número não negativo.
 */
export function parseDecimal(raw: string): number | undefined {
  let s = raw.trim()
  if (!s) return undefined
  if (s.includes(',')) s = s.replace(/\./g, '').replace(',', '.')
  if (!/^\d+(\.\d+)?$/.test(s)) return undefined
  return Number(s)
}

/** "AAAA-MM-DD" → "DD/MM/AAAA" sem passar por Date (sem deslocamento de fuso). */
export const formatDay = (d: string | null | undefined) => (d && /^\d{4}-\d{2}-\d{2}$/.test(d) ? d.split('-').reverse().join('/') : (d ?? '—'))
