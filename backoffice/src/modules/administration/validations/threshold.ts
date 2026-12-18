/** Limite de uso justo em dólares por mês: número, não negativo. Aceita vírgula. */
export function parseThreshold(raw: string): { value?: number; error?: string } {
  const t = raw.trim().replace(',', '.')
  if (!t) return { error: 'Informe o limite em dólares por mês.' }
  const n = Number(t)
  if (!Number.isFinite(n)) return { error: 'Use apenas números (ex.: 15 ou 15,50).' }
  if (n < 0) return { error: 'O limite não pode ser negativo.' }
  return { value: Math.round(n * 100) / 100 }
}
