import type { RouteObject } from 'react-router-dom'
import { RequirePermission } from '@/permissions/RequirePermission'
import { UsersPage } from './UsersPage'

export const usersRoutes: RouteObject[] = [
  { path: 'usuarios', element: <RequirePermission permission="usuarios.ler"><UsersPage /></RequirePermission> },
]
