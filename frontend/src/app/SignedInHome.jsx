import { useState } from 'react'
import { Link } from 'react-router-dom'

import { ChangePasswordModal } from '../components/auth/ChangePasswordModal.jsx'
import { Button, PanelState } from '../components/ui'
import { roleLabel } from '../lib/session.js'
import { useSession } from './session.jsx'
import './SignedInHome.css'

/**
 * Início provisório (T-03): mostra quem entrou e em qual escola, com trocar
 * senha, trocar escola e sair. A moldura e a tela inicial de verdade são da T-04.
 */
export default function SignedInHome({ app }) {
  const s = useSession()
  const [password, setPassword] = useState(false)
  const school = s.schoolNames[s.schoolId]
  return (
    <main className="signed">
      <PanelState kind="empty" title={`Olá, ${s.user?.name}`}>
        {app === 'Backoffice' ? 'Equipe Didax' : `${roleLabel[s.role] ?? ''}${school ? ` · ${school}` : ''}`}. {app} em construção: as telas chegam nas próximas tasks da SPEC-005.
      </PanelState>
      <div className="signed__actions">
        <Button onClick={() => setPassword(true)}>Trocar senha</Button>
        {s.memberships.length > 1 && <Link className="signed__link" to="/escolas">Trocar de escola</Link>}
        <Button variant="ghost" icon="logout" onClick={() => s.logout()}>
          Sair
        </Button>
      </div>
      <ChangePasswordModal open={password} onClose={() => setPassword(false)} />
    </main>
  )
}
