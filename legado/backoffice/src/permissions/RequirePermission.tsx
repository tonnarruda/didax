import type { ReactNode } from 'react'
import { useAuth } from '@/auth/AuthProvider'
import { ErrorState } from '@/components'
import type { Permission } from '@/types/auth'
import { can } from './permissions'

/** Bloqueia a página sem a permissão. O backend também recusa (403). */
export function RequirePermission({ permission, children }: { permission: Permission; children: ReactNode }) {
  const { operator } = useAuth()
  if (!can(operator, permission)) {
    return <ErrorState title="Acesso negado" message="Seu perfil não tem acesso a esta área." />
  }
  return <>{children}</>
}

export function usePermission(permission: Permission): boolean {
  const { operator } = useAuth()
  return can(operator, permission)
}
