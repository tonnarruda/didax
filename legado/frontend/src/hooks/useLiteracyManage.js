import { getLetramentoAccess } from '../api/letramento.js'
import { useAsync } from './useAsync.js'
import { useAuth } from './useAuth.jsx'
import { useRole } from './useRole.jsx'

/**
 * Quem pode criar e revisar no Letramento: professor (ou administração) com a
 * licença do Letramento (LF-04). Gestão e aluno só consultam.
 */
export function useLiteracyManage() {
  const { readOnly } = useRole()
  const { user } = useAuth()
  const access = useAsync((signal) => (readOnly ? Promise.resolve(null) : getLetramentoAccess(signal)), { deps: [readOnly] })
  const blocked = Boolean(access.data?.restricted && !access.data.allowed)
  const canManage = !readOnly && !blocked && (user?.role === 'professor' || user?.role === 'administrador')
  return { canManage, blocked }
}
