import type { RouteObject } from 'react-router-dom'
import { RequirePermission } from '@/permissions/RequirePermission'
import { DashboardPage } from './pages/DashboardPage'

export const dashboardRoutes: RouteObject[] = [
  {
    index: true,
    element: (
      <RequirePermission permission="dashboard">
        <DashboardPage />
      </RequirePermission>
    ),
  },
]
