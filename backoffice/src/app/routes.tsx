import { Navigate, type RouteObject } from 'react-router-dom'
import { LoginPage } from '@/auth/LoginPage'
import { RequireAuth } from '@/auth/RequireAuth'
import { ErrorState } from '@/ui'
import { AreaPage } from './AreaPage'
import { ErrorBoundary } from './ErrorBoundary'
import { AREAS } from './navigation'
import { Shell } from './Shell'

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
      { index: true, element: <Navigate to={AREAS[0].to} replace /> },
      ...AREAS.map((a) => ({ path: a.to.slice(1) + '/*', element: <ErrorBoundary><AreaPage area={a} /></ErrorBoundary> })),
      { path: '*', element: <ErrorState title="Página não encontrada" message="Confira o endereço ou use o menu." /> },
    ],
  },
  { path: '*', element: <Navigate to="/" replace /> },
]
