import { Navigate, type RouteObject } from 'react-router-dom'
import { LoginPage } from '@/auth/LoginPage'
import { RequireAuth } from '@/auth/RequireAuth'
import { analyticsRoutes } from '@/pages/analytics/routes'
import { auditRoutes } from '@/pages/audit/routes'
import { contractsRoutes } from '@/pages/contracts/routes'
import { dashboardRoutes } from '@/pages/dashboard/routes'
import { financeRoutes } from '@/pages/finance/routes'
import { aiRoutes } from '@/pages/ai/routes'
import { monitoringRoutes } from '@/pages/monitoring/routes'
import { organizationsRoutes } from '@/pages/organizations/routes'
import { pedagogyRoutes } from '@/pages/pedagogy/routes'
import { providersRoutes } from '@/pages/providers/routes'
import { schoolsRoutes } from '@/pages/schools/routes'
import { settingsRoutes } from '@/pages/settings/routes'
import { supportRoutes } from '@/pages/support/routes'
import { usersRoutes } from '@/pages/users/routes'
import { ErrorState } from '@/ui'
import { ErrorBoundary } from './ErrorBoundary'
import { Shell } from './Shell'

/** Rotas. Cada módulo de `pages/` exporta as suas, já protegidas por permissão. */
export const routes: RouteObject[] = [
  { path: '/login', element: <LoginPage /> },
  {
    path: '/',
    element: (
      <RequireAuth>
        <Shell />
      </RequireAuth>
    ),
    errorElement: <ErrorState title="Algo deu errado" message="Recarregue a página." />,
    children: [
      ...dashboardRoutes,
      ...organizationsRoutes,
      ...schoolsRoutes,
      ...usersRoutes,
      ...supportRoutes,
      ...pedagogyRoutes,
      ...contractsRoutes,
      ...financeRoutes,
      ...analyticsRoutes,
      ...aiRoutes,
      ...providersRoutes,
      ...monitoringRoutes,
      ...auditRoutes,
      ...settingsRoutes,
      { path: '*', element: <ErrorState title="Página não encontrada" message="Confira o endereço ou use o menu." /> },
    ].map((r) => ({ ...r, element: <ErrorBoundary>{r.element}</ErrorBoundary> })),
  },
  { path: '*', element: <Navigate to="/" replace /> },
]
