import type { RouteObject } from 'react-router-dom'
import { RequirePermission } from '@/permissions/RequirePermission'
import { SupportPage } from './SupportPage'
import { TicketDetailPage } from './TicketDetailPage'

export const supportRoutes: RouteObject[] = [
  { path: 'suporte', element: <RequirePermission permission="suporte.ler"><SupportPage /></RequirePermission> },
  { path: 'suporte/:id', element: <RequirePermission permission="suporte.ler"><TicketDetailPage /></RequirePermission> },
]
