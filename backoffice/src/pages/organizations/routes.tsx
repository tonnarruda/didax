import type { RouteObject } from 'react-router-dom'
import { RequirePermission } from '@/permissions/RequirePermission'
import { OrganizationDetailPage } from './OrganizationDetailPage'
import { OrganizationsPage } from './OrganizationsPage'

export const organizationsRoutes: RouteObject[] = [
  { path: 'organizacoes', element: <RequirePermission permission="organizacoes.ler"><OrganizationsPage /></RequirePermission> },
  { path: 'organizacoes/:id', element: <RequirePermission permission="organizacoes.ler"><OrganizationDetailPage /></RequirePermission> },
]
