import type { RouteObject } from 'react-router-dom'
import { RequirePermission } from '@/permissions/RequirePermission'
import { CatalogTab } from './CatalogTab'
import { PricesTab } from './PricesTab'
import { ProvidersLayout } from './ProvidersLayout'
import { RoutesTab } from './RoutesTab'

export const providersRoutes: RouteObject[] = [
  {
    path: 'provedores',
    element: (
      <RequirePermission permission="ia_provedores.ler">
        <ProvidersLayout />
      </RequirePermission>
    ),
    children: [
      { index: true, element: <CatalogTab /> },
      { path: 'rotas', element: <RoutesTab /> },
      { path: 'precos', element: <PricesTab /> },
    ],
  },
]
