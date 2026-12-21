import type { RouteObject } from 'react-router-dom'
import { RequirePermission } from '@/permissions/RequirePermission'
import { AILayout } from './AILayout'
import { ConsumptionTab } from './ConsumptionTab'
import { CreditsTab } from './CreditsTab'
import { FairUseTab } from './FairUseTab'
import { LimitsTab } from './LimitsTab'

export const aiRoutes: RouteObject[] = [
  {
    path: 'ia',
    element: (
      <RequirePermission permission="ia_consumo.ler">
        <AILayout />
      </RequirePermission>
    ),
    children: [
      { index: true, element: <ConsumptionTab /> },
      { path: 'limites', element: <LimitsTab /> },
      { path: 'creditos', element: <CreditsTab /> },
      { path: 'uso-justo', element: <FairUseTab /> },
    ],
  },
]
