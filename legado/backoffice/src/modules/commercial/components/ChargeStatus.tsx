import { StatusBadge } from '@/components'
import type { Charge } from '../types'
import { CHARGE_STATUS } from '../utils/labels'

/** Situação da mensalidade, com o indicador "parcial" à parte. */
export function ChargeStatus({ charge }: { charge: Pick<Charge, 'status' | 'partial'> }) {
  const st = CHARGE_STATUS[charge.status] ?? { label: charge.status, tone: 'neutral' as const }
  return (
    <>
      <StatusBadge tone={st.tone}>{st.label}</StatusBadge>
      {charge.partial && (
        <>
          {' '}
          <StatusBadge tone="warn">Parcial</StatusBadge>
        </>
      )}
    </>
  )
}
