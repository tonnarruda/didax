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
