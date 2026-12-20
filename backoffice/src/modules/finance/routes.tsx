import type { RouteObject } from 'react-router-dom'
import { RequirePermission } from '@/permissions/RequirePermission'
import { AIConsumptionPage } from './pages/AIConsumptionPage'
import { ExchangePage } from './pages/ExchangePage'
import { FeatureCostsPage } from './pages/FeatureCostsPage'
import { FinanceOverviewPage } from './pages/FinanceOverviewPage'
import { ProfitabilityPage } from './pages/ProfitabilityPage'
import { SchoolCostsPage } from './pages/SchoolCostsPage'

const guard = (el: JSX.Element) => <RequirePermission permission="financeiro">{el}</RequirePermission>

/** Financeiro e Custos (§3.6). Caminhos relativos ao layout. */
export const financeRoutes: RouteObject[] = [
  { path: 'financeiro', element: guard(<FinanceOverviewPage />) },
  { path: 'financeiro/cambio', element: guard(<ExchangePage />) },
  { path: 'financeiro/consumo', element: guard(<AIConsumptionPage />) },
  { path: 'financeiro/funcionalidades', element: guard(<FeatureCostsPage />) },
  { path: 'financeiro/escolas', element: guard(<SchoolCostsPage />) },
  { path: 'financeiro/rentabilidade', element: guard(<ProfitabilityPage />) },
]
