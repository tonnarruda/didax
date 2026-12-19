import type { RouteObject } from 'react-router-dom'
import { RequirePermission } from '@/permissions/RequirePermission'
import { ContractDetailPage } from './pages/ContractDetailPage'
import { ContractsPage } from './pages/ContractsPage'
import { PlansPage } from './pages/PlansPage'
import { ProposalEditorPage } from './pages/ProposalEditorPage'

/** Rotas do módulo Comercial (§3.4). Todas exigem a permissão `comercial`. */
const guard = (el: JSX.Element) => <RequirePermission permission="comercial">{el}</RequirePermission>

export const commercialRoutes: RouteObject[] = [
  { path: 'comercial/contratos', element: guard(<ContractsPage />) },
  { path: 'comercial/contratos/:schoolId', element: guard(<ContractDetailPage />) },
  { path: 'comercial/planos', element: guard(<PlansPage />) },
  { path: 'comercial/planos/propostas/nova', element: guard(<ProposalEditorPage />) },
  { path: 'comercial/planos/propostas/:id', element: guard(<ProposalEditorPage />) },
]
