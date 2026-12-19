import { formatCents } from '@/utils/format'

const usd = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'USD' })

/** Micro-dólares → "US$ 12,34". Uso real abaixo de 1 centavo vira "< US$ 0,01". */
export function formatMicroUSD(micro: number | null | undefined): string {
  if (micro == null) return '—'
  if (micro > 0 && micro < 10_000) return '< US$ 0,01'
  return usd.format(micro / 1e6)
}

/** Custo em R$; gasto real abaixo de 1 centavo não aparece como zero. */
export function spendBRL(cents: number, micro = 0): string {
  if (!cents && micro > 0) return '< R$ 0,01'
  return formatCents(cents)
}

/** Custo médio por chamada (frações de centavo com 3 casas). */
export function perCallLabel(cents: number, calls: number): string {
  if (!calls) return '—'
  const c = cents / calls
  if (c > 0 && c < 1) return `R$ ${(c / 100).toLocaleString('pt-BR', { minimumFractionDigits: 3, maximumFractionDigits: 3 })}`
  return formatCents(Math.round(c))
}

/** Tokens: "850", "12,4 mil", "3,2 mi". */
export function formatTokens(n: number | null | undefined): string {
  const v = Number(n ?? 0)
  if (v >= 1_000_000) return `${(v / 1_000_000).toLocaleString('pt-BR', { maximumFractionDigits: 1 })} mi`
  if (v >= 1_000) return `${(v / 1_000).toLocaleString('pt-BR', { maximumFractionDigits: 1 })} mil`
  return v.toLocaleString('pt-BR')
}

/** Parte do total (0..1); null sem total. */
export const share = (part: number, total: number) => (total ? part / total : null)

/**
 * Margem de contribuição estimada: receita contratada menos o custo variável
 * de IA, os dois já calculados pela API. null sem contrato vigente (não há
 * receita contratada para comparar). Não é resultado líquido da empresa.
 */
export function contributionMargin(revenueCents: number, costCents: number): number | null {
  return revenueCents > 0 ? revenueCents - costCents : null
}
