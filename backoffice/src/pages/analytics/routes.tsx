import type { RouteObject } from 'react-router-dom'
import { RequirePermission } from '@/permissions/RequirePermission'
import { AnalyticsPage } from './AnalyticsPage'

export const analyticsRoutes: RouteObject[] = [
  { path: 'analytics', element: <RequirePermission permission="analytics.ler"><AnalyticsPage /></RequirePermission> },
]
