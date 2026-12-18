import type { RouteObject } from 'react-router-dom'
import { RequirePermission } from '@/permissions/RequirePermission'
import { FeaturesConfigPage } from './pages/FeaturesConfigPage'
import { ModelsPage } from './pages/ModelsPage'
import { PricesPage } from './pages/PricesPage'
import { ProvidersPage } from './pages/ProvidersPage'

const guard = (el: JSX.Element) => <RequirePermission permission="ia_config">{el}</RequirePermission>

/** Inteligência Artificial (§3.5). Caminhos relativos ao layout. */
export const aiRoutes: RouteObject[] = [
  { path: 'ia/provedores', element: guard(<ProvidersPage />) },
  { path: 'ia/modelos', element: guard(<ModelsPage />) },
  { path: 'ia/precos', element: guard(<PricesPage />) },
  { path: 'ia/funcionalidades', element: guard(<FeaturesConfigPage />) },
]
