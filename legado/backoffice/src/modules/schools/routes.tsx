import type { RouteObject } from 'react-router-dom'
import { RequirePermission } from '@/permissions/RequirePermission'
import { NewSchoolPage } from './pages/NewSchoolPage'
import { SchoolDetailPage } from './pages/SchoolDetailPage'
import { SchoolsListPage } from './pages/SchoolsListPage'

const guard = (el: JSX.Element) => <RequirePermission permission="operacao">{el}</RequirePermission>

export const schoolsRoutes: RouteObject[] = [
  { path: 'escolas', element: guard(<SchoolsListPage />) },
  { path: 'escolas/nova', element: guard(<NewSchoolPage />) },
  { path: 'escolas/:id', element: guard(<SchoolDetailPage />) },
]
