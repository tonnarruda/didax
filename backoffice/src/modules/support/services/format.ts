/** "3 d 4 h", "5 h 12 min", "8 min". */
export function formatUptime(seconds: number | null | undefined): string {
  if (seconds == null || !Number.isFinite(seconds) || seconds < 0) return '—'
  const d = Math.floor(seconds / 86400)
  const h = Math.floor((seconds % 86400) / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  if (d > 0) return `${d} d ${h} h`
  if (h > 0) return `${h} h ${m} min`
  return `${m} min`
}

/** Micro-dólares → "US$ 0,0123" (custo por chamada é pequeno). */
export function formatMicroUSD(micro: number | null | undefined): string {
  if (micro == null) return '—'
  return (micro / 1e6).toLocaleString('pt-BR', { style: 'currency', currency: 'USD', minimumFractionDigits: 4, maximumFractionDigits: 4 })
}
