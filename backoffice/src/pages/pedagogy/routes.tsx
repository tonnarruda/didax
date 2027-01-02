import type { RouteObject } from 'react-router-dom'
import { RequirePermission } from '@/permissions/RequirePermission'
import { PrerequisitesPage } from './PrerequisitesPage'

export const pedagogyRoutes: RouteObject[] = [
  { path: 'pre-requisitos', element: <RequirePermission permission="pedagogico.ler"><PrerequisitesPage /></RequirePermission> },
]
