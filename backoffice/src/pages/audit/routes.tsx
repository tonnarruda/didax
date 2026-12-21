import type { RouteObject } from 'react-router-dom'
import { RequirePermission } from '@/permissions/RequirePermission'
import { AuditPage } from './AuditPage'

export const auditRoutes: RouteObject[] = [
  { path: 'auditoria', element: <RequirePermission permission="auditoria.ler"><AuditPage /></RequirePermission> },
]
