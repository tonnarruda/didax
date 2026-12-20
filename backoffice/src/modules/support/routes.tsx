import type { RouteObject } from 'react-router-dom'
import { Navigate } from 'react-router-dom'
import { RequirePermission } from '@/permissions/RequirePermission'
import { ErrorsPage } from './pages/ErrorsPage'
import { HealthPage } from './pages/HealthPage'
import { IntegrationsPage } from './pages/IntegrationsPage'

const guard = (el: JSX.Element) => <RequirePermission permission="suporte">{el}</RequirePermission>

/** Suporte e diagnóstico (§3.8). Só leitura: sem comandos nem ferramenta de infraestrutura. */
export const supportRoutes: RouteObject[] = [
  { path: 'suporte', element: <Navigate to="/suporte/saude" replace /> },
  { path: 'suporte/saude', element: guard(<HealthPage />) },
  { path: 'suporte/erros', element: guard(<ErrorsPage />) },
  { path: 'suporte/integracoes', element: guard(<IntegrationsPage />) },
]
