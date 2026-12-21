import type { RouteObject } from 'react-router-dom'
import { RequirePermission } from '@/permissions/RequirePermission'
import { BillingPage } from './BillingPage'
import { FinanceLayout } from './FinanceLayout'
import { FxPage } from './FxPage'
import { OverviewPage } from './OverviewPage'
import { ProviderBalancePage } from './ProviderBalancePage'

/** Financeiro (RF-006). Consulta com financeiro.ler; edição exige financeiro.editar. */
export const financeRoutes: RouteObject[] = [
  {
    path: 'financeiro',
    element: (
      <RequirePermission permission="financeiro.ler">
        <FinanceLayout />
      </RequirePermission>
    ),
    children: [
      { index: true, element: <OverviewPage /> },
      { path: 'cobrancas', element: <BillingPage /> },
      { path: 'cambio', element: <FxPage /> },
      {
        path: 'saldo-provedor',
        element: (
          <RequirePermission permission="ia_consumo.ler">
            <ProviderBalancePage />
          </RequirePermission>
        ),
      },
    ],
  },
]
