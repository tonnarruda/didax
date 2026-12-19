import type { RouteObject } from 'react-router-dom'
import { Navigate } from 'react-router-dom'
import { LoginPage } from '@/auth/LoginPage'
import { RequireAuth } from '@/auth/RequireAuth'
import { ErrorState } from '@/components'
import { administrationRoutes } from '@/modules/administration/routes'
import { aiRoutes } from '@/modules/ai/routes'
import { commercialRoutes } from '@/modules/commercial/routes'
import { dashboardRoutes } from '@/modules/dashboard/routes'
import { financeRoutes } from '@/modules/finance/routes'
import { schoolsRoutes } from '@/modules/schools/routes'
import { supportRoutes } from '@/modules/support/routes'
import { usersRoutes } from '@/modules/users/routes'
import { AdminLayout } from '../layouts/AdminLayout'

/**
 * Rotas do backoffice. Cada módulo exporta as suas (§5.3); nenhum módulo
 * importa outro.
 */
export const routes: RouteObject[] = [
  { path: '/login', element: <LoginPage /> },
  {
    path: '/',
    element: (
      <RequireAuth>
        <AdminLayout />
      </RequireAuth>
    ),
    children: [
      ...dashboardRoutes,
      ...schoolsRoutes,
      ...usersRoutes,
      ...commercialRoutes,
      ...aiRoutes,
      ...financeRoutes,
      ...administrationRoutes,
      ...supportRoutes,
      { path: '*', element: <ErrorState title="Página não encontrada" message="Confira o endereço ou use o menu." /> },
    ],
  },
  { path: '*', element: <Navigate to="/" replace /> },
]
