import type { RouteObject } from 'react-router-dom'
import { RequirePermission } from '@/permissions/RequirePermission'
import { ActivityPage } from './pages/ActivityPage'
import { UsersPage } from './pages/UsersPage'

export const usersRoutes: RouteObject[] = [
  {
    path: 'usuarios',
    element: (
      <RequirePermission permission="operacao">
        <UsersPage />
      </RequirePermission>
    ),
  },
  {
    path: 'atividade',
    element: (
      <RequirePermission permission="operacao">
        <ActivityPage />
      </RequirePermission>
    ),
  },
]
