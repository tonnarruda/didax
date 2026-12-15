import { Link, useNavigate } from 'react-router-dom'

import { useSession } from '../../app/session.jsx'
import { useWallet } from '../../app/wallet.jsx'
import { credits, firstName } from '../../lib/format.js'
import { seesFullWallet } from '../../lib/nav.js'
import { Button, Icon, Menu } from '../ui'
import './Topbar.css'

/**
 * Barra superior (FR-80): ☰ (celular), escola ativa (com troca se houver mais
 * de uma), saldo de IA e o menu do usuário.
 */
export function Topbar({ menuButtonRef, onOpenMenu, onChangePassword }) {
  const s = useSession()
  const navigate = useNavigate()
  const schoolName = s.schoolNames[s.schoolId] ?? 'Escola'
  const many = s.memberships.length > 1

  return (
    <header className="topbar">
      <span className="topbar__menu">
        <Button ref={menuButtonRef} variant="ghost" icon="menu" iconOnly aria-label="Abrir menu" aria-controls="app-sidebar" onClick={onOpenMenu} />
      </span>
      <div className="topbar__school">
        {many ? (
          <Menu
            label={schoolName}
            icon="chevronDown"
            iconOnly={false}
            align="start"
            items={[
              ...s.memberships
                .filter((m) => m.schoolId !== s.schoolId)
                .map((m) => ({
                  label: s.schoolNames[m.schoolId] ?? 'Outra escola',
                  onSelect: async () => {
                    await s.chooseSchool(m.schoolId)
                    navigate('/')
                  },
                })),
              { label: 'Ver todas as escolas', onSelect: () => navigate('/escolas') },
            ]}
          />
        ) : (
          <span className="topbar__school-name">{schoolName}</span>
        )}
      </div>
      <div className="topbar__end">
        <Credits role={s.role} />
        <Menu
          label={firstName(s.user?.name)}
          icon="chevronDown"
          iconOnly={false}
          items={[
            { label: 'Trocar senha', onSelect: onChangePassword },
            { label: 'Sair', onSelect: () => s.logout() },
          ]}
        />
      </div>
    </header>
  )
}

/** Saldo de IA: coordenação e direção vão ao extrato; o professor só vê (D-45 pendente). */
function Credits({ role }) {
  const { available, loading, error } = useWallet()
  if (loading || error || available === null) return null
  const text = credits(available)
  const content = (
    <>
      <Icon name="sparkle" size={18} />
      <span>
        <span className="sr-only">Saldo de IA: </span>
        {text}
      </span>
    </>
  )
  return seesFullWallet(role) ? (
    <Link className="topbar__credits topbar__credits--link" to="/creditos">
      {content}
    </Link>
  ) : (
    <span className="topbar__credits">{content}</span>
  )
}
