/**
 * IA reservada × gasta no mês. A reserva é o custo de IA de referência do
 * contrato (franquia × custo por crédito); o gasto é o custo real das
 * chamadas no mês. Indicador para a DIDAX, não cobrança.
 */
export interface AIBudget {
  /** Gasto ÷ reservado, em %; null sem reserva. */
  percent: number | null
  /** Até 80% ok; até 100% aviso; acima, estourou. */
  tone: 'ok' | 'warn' | 'danger'
  /** Reservado − gasto (negativo quando estourou). */
  leftMicro: number
}

export function aiBudget(reservedMicro: number, spentMicro: number): AIBudget {
  const leftMicro = reservedMicro - spentMicro
  if (reservedMicro <= 0) return { percent: null, tone: spentMicro > 0 ? 'warn' : 'ok', leftMicro }
  const percent = (spentMicro / reservedMicro) * 100
  const tone = percent > 100 ? 'danger' : percent > 80 ? 'warn' : 'ok'
  return { percent, tone, leftMicro }
}
