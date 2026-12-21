/**
 * Entrada de dinheiro digitado (pt-BR) → unidades inteiras, sem passar por
 * float: "1.234,56" → 123456. Aceita vírgula ou ponto como decimal, ponto
 * como milhar e o prefixo R$/US$. Vazio ou inválido → NaN.
 */
export function parseMoney(text: string | null | undefined, decimals = 2): number {
  const s = String(text ?? '')
    .replace(/R\$|US\$|\$/g, '')
    .replace(/\s/g, '')
  if (!s) return NaN
  let int: string
  let frac = ''
  const comma = s.lastIndexOf(',')
  if (comma >= 0) {
    int = s.slice(0, comma)
    frac = s.slice(comma + 1)
    if (!/^(\d+|\d{1,3}(\.\d{3})+)$/.test(int || '0')) return NaN
    int = int.replace(/\./g, '')
  } else if (/^\d+\.\d+$/.test(s) && s.split('.')[1].length <= decimals) {
    ;[int, frac] = s.split('.')
  } else if (/^(\d+|\d{1,3}(\.\d{3})+)$/.test(s)) {
    int = s.replace(/\./g, '')
  } else return NaN
  if (!/^\d*$/.test(frac) || frac.length > decimals) return NaN
  const value = Number(int || '0') * 10 ** decimals + Number(frac.padEnd(decimals, '0') || '0')
  return Number.isSafeInteger(value) ? value : NaN
}

/** Centavos → texto do campo ("1.234,56"); 0 ou vazio → ''. */
export function centsToInput(cents: number | null | undefined): string {
  if (!cents) return ''
  return (cents / 100).toLocaleString('pt-BR', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

/** Centavos de dólar → número em US$ para a API que recebe US$ decimal. */
export const centsToUnits = (cents: number) => cents / 100

const usd = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'USD', minimumFractionDigits: 2, maximumFractionDigits: 2 })
/** Micro-dólares → US$. */
export const formatMicroUSD = (micro: number | null | undefined) => (micro == null ? '—' : usd.format(micro / 1e6))

/** "2026-03" → "mar/2026". */
export function monthShort(period: string): string {
  const [y, m] = period.split('-')
  const names = ['jan', 'fev', 'mar', 'abr', 'mai', 'jun', 'jul', 'ago', 'set', 'out', 'nov', 'dez']
  const n = names[Number(m) - 1]
  return n ? `${n}/${y}` : period
}

export const isISODate = (v: string | undefined) => /^\d{4}-\d{2}-\d{2}$/.test(v ?? '')
export const isMonth = (v: string | undefined) => /^\d{4}-\d{2}$/.test(v ?? '')

/** Hoje (AAAA-MM-DD) no fuso de Brasília. */
export function todayISO(now = new Date()): string {
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Sao_Paulo', year: 'numeric', month: '2-digit', day: '2-digit' }).format(now)
}

export const plural = (n: number, one: string, many: string) => `${n.toLocaleString('pt-BR')} ${n === 1 ? one : many}`

/** Texto de inteiro; vazio ou inválido vira NaN. */
export const toInt = (v: string | number | undefined) => {
  const s = String(v ?? '').trim()
  return /^\d+$/.test(s) ? Number(s) : NaN
}

export const digitsOnly = (v: string) => v.replace(/\D/g, '')
