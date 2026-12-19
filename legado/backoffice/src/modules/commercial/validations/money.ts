/** Conversão de campo de dinheiro (texto pt-BR) ↔ centavos. Só entrada de dados. */

/** "R$ 1.234,5" ou "1234.50" → 123450; NaN se inválido; '' → 0. */
export function parseBRL(text: string | number | null | undefined): number {
  let s = String(text ?? '').replace(/R\$|\s/g, '')
  if (s === '') return 0
  if (s.includes(',')) s = s.replace(/\./g, '').replace(',', '.')
  if (!/^\d+(\.\d{0,2})?$/.test(s)) return NaN
  return Math.round(Number(s) * 100)
}

/** 8000 → "80,00"; 0 → ''. */
export function centsInput(cents: number | null | undefined): string {
  if (!cents) return ''
  return (cents / 100).toLocaleString('pt-BR', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

export const isISODate = (v: string | undefined) => /^\d{4}-\d{2}-\d{2}$/.test(v ?? '')
export const isMonth = (v: string | undefined) => /^\d{4}-\d{2}$/.test(v ?? '')

/** Texto → inteiro; vazio ou inválido vira NaN. */
export const toInt = (v: string | number | undefined) => (String(v ?? '').trim() === '' ? NaN : Number(v))

/** Hoje (AAAA-MM-DD) no fuso de Brasília. */
export function todayISO(now = new Date()): string {
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Sao_Paulo', year: 'numeric', month: '2-digit', day: '2-digit' }).format(now)
}
