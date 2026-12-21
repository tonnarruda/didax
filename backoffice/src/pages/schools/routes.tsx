import type { RouteObject } from 'react-router-dom'
import { RequirePermission } from '@/permissions/RequirePermission'
import { SchoolDetailPage } from './SchoolDetailPage'
import { SchoolsPage } from './SchoolsPage'

export const schoolsRoutes: RouteObject[] = [
  { path: 'escolas', element: <RequirePermission permission="organizacoes.ler"><SchoolsPage /></RequirePermission> },
  { path: 'escolas/:id', element: <RequirePermission permission="organizacoes.ler"><SchoolDetailPage /></RequirePermission> },
]
