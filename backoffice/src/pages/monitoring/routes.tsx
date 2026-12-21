import type { RouteObject } from 'react-router-dom'
import { RequirePermission } from '@/permissions/RequirePermission'
import { MonitoringPage } from './MonitoringPage'

export const monitoringRoutes: RouteObject[] = [
  {
    path: 'monitoramento',
    element: (
      <RequirePermission permission="monitoramento.ler">
        <MonitoringPage />
      </RequirePermission>
    ),
  },
]
