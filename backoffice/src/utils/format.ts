const brl = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' })
const usd = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'USD' })
const num = new Intl.NumberFormat('pt-BR')
const pct = new Intl.NumberFormat('pt-BR', { style: 'percent', maximumFractionDigits: 1 })

/** Centavos → R$. */
export const formatCents = (cents: number | null | undefined) => (cents == null ? '—' : brl.format(cents / 100))
export const formatBRL = (value: number | null | undefined) => (value == null ? '—' : brl.format(value))
export const formatUSD = (value: number | null | undefined) => (value == null ? '—' : usd.format(value))
const usdFine = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'USD', minimumFractionDigits: 2, maximumFractionDigits: 4 })
/** Dólar com até 4 casas, para valores unitários (ex.: US$ 0,009 por crédito). */
export const formatUSDFine = (value: number | null | undefined) => (value == null ? '—' : usdFine.format(value))
export const formatNumber = (n: number | null | undefined) => (n == null ? '—' : num.format(n))
/** Fração (0..1) → %. */
export const formatPercent = (f: number | null | undefined) => (f == null || !Number.isFinite(f) ? '—' : pct.format(f))

export function formatDate(iso: string | null | undefined): string {
  if (!iso) return '—'
  const d = /^\d{4}-\d{2}-\d{2}$/.test(iso) ? new Date(`${iso}T12:00:00`) : new Date(iso)
  return Number.isNaN(d.getTime()) ? '—' : d.toLocaleDateString('pt-BR')
}

export function formatDateTime(iso: string | null | undefined): string {
  if (!iso) return '—'
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? '—' : d.toLocaleString('pt-BR', { dateStyle: 'short', timeStyle: 'short' })
}

/** Mês corrente em AAAA-MM (fuso local). */
export function currentMonth(now = new Date()): string {
  return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`
}

export function formatMonth(period: string): string {
  const [y, m] = period.split('-').map(Number)
  if (!y || !m) return period
  return new Date(y, m - 1, 1).toLocaleDateString('pt-BR', { month: 'long', year: 'numeric' })
}

export function formatCNPJ(raw: string | null | undefined): string {
  const d = (raw ?? '').replace(/\D/g, '')
  if (d.length !== 14) return raw ?? '—'
  return `${d.slice(0, 2)}.${d.slice(2, 5)}.${d.slice(5, 8)}/${d.slice(8, 12)}-${d.slice(12)}`
}

const usdMoney = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'USD' })

/** Micro-dólares (1e-6 US$) → "US$ 12,34"; abaixo de 1 centavo vira "< US$ 0,01". */
export function formatMicroUSD(micro: number | null | undefined): string {
  if (micro == null) return '—'
  if (micro > 0 && micro < 10_000) return '< US$ 0,01'
  return usdMoney.format(micro / 1e6)
}

/** Micro-dólares → centavos de real pelo câmbio (centavos de R$ por US$), como o backend. */
export function microUSDToCents(micro: number, brlPerUSDCents: number): number {
  return Math.round((micro * brlPerUSDCents) / 1_000_000)
}

const usdUnit = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'USD', minimumFractionDigits: 2, maximumFractionDigits: 4 })

/** Micro-dólares com até 4 casas, para valor unitário (ex.: US$ 0,009 por crédito). */
export const formatMicroUSDUnit = (micro: number | null | undefined) => (micro == null ? '—' : usdUnit.format(micro / 1e6))
