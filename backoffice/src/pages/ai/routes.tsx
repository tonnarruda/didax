import type { RouteObject } from 'react-router-dom'
import { RequirePermission } from '@/permissions/RequirePermission'
import { AILayout } from './AILayout'
import { ConsumptionTab } from './ConsumptionTab'
import { FairUseTab } from './FairUseTab'
import { LimitsTab } from './LimitsTab'
import { SchoolSpendTab } from './SchoolSpendTab'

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
      { path: 'escolas', element: <SchoolSpendTab /> },
      { path: 'limites', element: <LimitsTab /> },
      { path: 'uso-justo', element: <FairUseTab /> },
    ],
  },
]
