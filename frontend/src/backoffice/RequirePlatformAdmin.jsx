import { Navigate, useLocation } from 'react-router-dom'

import { useSession } from '../app/session.jsx'
import { AuthLayout } from '../components/auth/AuthLayout.jsx'
import { Button, PanelState } from '../components/ui'

/** Guarda do backoffice (FR-93): só platform admin; o backend confere de novo (SPEC-002 BR-12). */
export function RequirePlatformAdmin({ children }) {
  const s = useSession()
  const location = useLocation()
  if (s.status === 'loading') return <PanelState kind="loading" title="Abrindo o backoffice" />
  if (s.status === 'anonymous') return <Navigate to={`/entrar?volta=${encodeURIComponent(location.pathname + location.search)}`} replace />
  if (!s.user?.isPlatformAdmin) {
    return (
      <AuthLayout title="Acesso restrito">
        <PanelState kind="forbidden" title="O backoffice é só da equipe Didax.">
          Você entrou como {s.user?.username}. Para usar o Didax da escola, abra o app da escola.
        </PanelState>
        <Button block onClick={() => s.logout()}>
          Sair
        </Button>
      </AuthLayout>
    )
  }
  return children
}
