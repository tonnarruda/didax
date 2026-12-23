import { formatCents, formatNumber } from '@/utils/format'

/**
 * Apresentação do Letramento no backoffice (DIDAX-COM-004): partes que
 * consomem correção, escopo do saldo e valores dos pacotes. O catálogo de
 * pacotes saiu (2026-12-23): o Letramento é vendido como plano por correção
 * e a operação libera correções extras na escola.
 */

/** Partes do Letramento que consomem correção. */
export const CHARGED_PARTS = [
  { key: 'producao_textual', label: 'Produção textual' },
  { key: 'redacao_enem', label: 'Redação ENEM' },
]

/** "Produção textual e Redação ENEM (saldo único)", "Só Redação ENEM". */
export function scopeText(scope: string[] | null | undefined): string {
  const parts = CHARGED_PARTS.filter((p) => !scope?.length || scope.includes(p.key))
  return parts.length === 1 ? `Só ${parts[0].label}` : `${parts.map((p) => p.label).join(' e ')} (saldo único)`
}

/** Preço do pacote; 0 = sem preço (cortesia ou a definir). */
export const offerPrice = (cents: number) => (cents > 0 ? formatCents(cents) : 'sem preço')

/** "12 meses", "1 mês". */
export const validityText = (months: number) => `${formatNumber(months)} ${months === 1 ? 'mês' : 'meses'}`

/** Centavos fracionários por correção → "R$ 0,0070". */
const brlFine = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL', minimumFractionDigits: 2, maximumFractionDigits: 4 })
export const formatPerCorrection = (cents: number) => brlFine.format(cents / 100)
