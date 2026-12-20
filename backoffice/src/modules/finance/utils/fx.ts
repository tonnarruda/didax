import type { FxRate } from '../types'

export type FxStatus = 'Vigente' | 'Encerrada' | 'Agendada' | 'Substituída'

/** Hoje em AAAA-MM-DD no fuso de Brasília (o mesmo do backend para "dia"). */
export function todayBRT(now = new Date()): string {
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Sao_Paulo', year: 'numeric', month: '2-digit', day: '2-digit' }).format(now)
}

/** Situação de uma cotação do histórico, só a partir do que a API devolve. */
export function fxStatus(r: FxRate, currentId: string | undefined, today: string): FxStatus {
  if (r.superseded) return 'Substituída'
  if (r.id === currentId) return 'Vigente'
  if (r.valid_from > today) return 'Agendada'
  return 'Encerrada'
}

/** "5,85" ou "5.85" → 585 centavos; NaN se inválido (até 2 casas). */
export function parseReaisToCents(raw: string): number {
  const s = raw.trim().replace(/^R\$\s*/, '')
  const normalized = s.includes(',') ? s.replace(/\./g, '').replace(',', '.') : s
  if (!/^\d+(\.\d{1,2})?$/.test(normalized)) return NaN
  return Math.round(Number(normalized) * 100)
}
