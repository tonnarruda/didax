import type { RouteObject } from 'react-router-dom'
import { RequirePermission } from '@/permissions/RequirePermission'
import { ContractsLayout } from './ContractsLayout'
import { ContractsListPage } from './ContractsListPage'
import { LiteracyPacksPage } from './LiteracyPacksPage'
import { PlansPage } from './PlansPage'
import { ProposalEditorPage } from './ProposalEditorPage'
import { ProposalsPage } from './ProposalsPage'
import { SchoolContractPage } from './SchoolContractPage'
import './contracts.css'

const guard = (el: JSX.Element) => <RequirePermission permission="contratos.ler">{el}</RequirePermission>

/** Planos e contratos (RF-005). Consulta com contratos.ler; edição exige contratos.editar. */
export const contractsRoutes: RouteObject[] = [
  {
    path: 'contratos',
    element: guard(<ContractsLayout />),
    children: [
      { index: true, element: <ContractsListPage /> },
      { path: 'planos', element: <PlansPage /> },
      { path: 'letramento', element: <LiteracyPacksPage /> },
      { path: 'propostas', element: <ProposalsPage /> },
    ],
  },
  { path: 'contratos/propostas/nova', element: guard(<ProposalEditorPage />) },
  { path: 'contratos/propostas/:id', element: guard(<ProposalEditorPage />) },
  { path: 'contratos/escola/:schoolId', element: guard(<SchoolContractPage />) },
]
