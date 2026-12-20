import type { RouteObject } from 'react-router-dom'
import { Navigate } from 'react-router-dom'
import { RequirePermission } from '@/permissions/RequirePermission'
import { AdministratorsPage } from './pages/AdministratorsPage'
import { AuditPage } from './pages/AuditPage'
import { PermissionsPage } from './pages/PermissionsPage'
import { SettingsPage } from './pages/SettingsPage'

const guard = (el: JSX.Element) => <RequirePermission permission="administracao">{el}</RequirePermission>

/** Administração e segurança (§3.7). Exclusivo do Super Admin. */
export const administrationRoutes: RouteObject[] = [
  { path: 'admin', element: <Navigate to="/admin/administradores" replace /> },
  { path: 'admin/administradores', element: guard(<AdministratorsPage />) },
  { path: 'admin/permissoes', element: guard(<PermissionsPage />) },
  { path: 'admin/auditoria', element: guard(<AuditPage />) },
  { path: 'admin/configuracoes', element: guard(<SettingsPage />) },
]
