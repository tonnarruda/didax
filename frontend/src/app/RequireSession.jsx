import { Navigate, useLocation } from 'react-router-dom'

import { Button, PanelState } from '../components/ui'
import { useSession } from './session.jsx'

/**
 * Guarda das rotas logadas (BR-54, BR-55): conferindo o cookie → carregando;
 * sem sessão → entrar (com a rota de volta); escola por escolher → escolher.
 */
export function RequireSession({ children }) {
  const { status, memberships, user, logout } = useSession()
  const location = useLocation()
  const here = location.pathname + location.search
  if (status === 'loading') return <PanelState kind="loading" title="Abrindo o Didax" />
  if (status === 'anonymous') return <Navigate to={`/entrar?volta=${encodeURIComponent(here)}`} replace />
  if (status === 'choosing') return <Navigate to={`/escolas?volta=${encodeURIComponent(here)}`} replace />
  if (memberships.length === 0) {
    // Sem vínculo ativo: equipe Didax no app da escola, ou vínculos suspensos.
    return (
      <PanelState
        kind="forbidden"
        title="Você não está em nenhuma escola."
        action={
          <Button variant="ghost" icon="logout" onClick={() => logout()}>
            Sair
          </Button>
        }
      >
        {user?.isPlatformAdmin
          ? 'Contas da equipe Didax usam o backoffice.'
          : 'Seu acesso pode ter sido suspenso. Fale com a coordenação da escola.'}
      </PanelState>
    )
  }
  return children
}
