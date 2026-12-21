import type { ReactNode } from 'react'
import { useAuth } from '@/auth/AuthProvider'
import { ErrorState } from '@/ui'
import type { Permission } from '@/types/auth'
import { can } from './permissions'

/** Bloqueia a página sem a permissão. O backend também recusa (403). */
export function RequirePermission({ permission, children }: { permission: Permission; children: ReactNode }) {
  const { operator } = useAuth()
  if (!can(operator, permission)) {
    return <ErrorState title="Sem acesso" message="Seu perfil não tem acesso a esta área. Peça a um Super Admin se precisar." />
  }
  return <>{children}</>
}

/** O perfil tem a permissão? Para esconder ações de edição. */
export function useCan(permission: Permission): boolean {
  const { operator } = useAuth()
  return can(operator, permission)
}
