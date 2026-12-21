import type { RouteObject } from 'react-router-dom'
import { RequirePermission } from '@/permissions/RequirePermission'
import { SettingsPage } from './SettingsPage'

export const settingsRoutes: RouteObject[] = [
  { path: 'configuracoes', element: <RequirePermission permission="configuracoes.ler"><SettingsPage /></RequirePermission> },
]
