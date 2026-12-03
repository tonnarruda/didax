import { useEffect, useState } from 'react'
import { NavLink } from 'react-router-dom'

import { listClasses } from '../api/classes.js'
import { hasPortugueseClass } from '../lib/fluencyAccess.js'
import Logo from './Logo.jsx'
import ProfileAvatar from './ProfileAvatar.jsx'
import { coordinatorMenu, directorMenu, menu, studentMenu } from '../data/mock.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { useRole } from '../hooks/useRole.jsx'
import './Sidebar.css'

/** Menu lateral — itens e perfil mudam por papel da sessão. */
export default function Sidebar() {
  const { isCoordinator, isStudent, isDirector, basePath } = useRole()
  const { user, logout } = useAuth()
  const fluencyEnabled = import.meta.env.VITE_FLUENCY_ENABLED === 'true' || !import.meta.env.PROD
  // Item com `roles` só aparece para esses papéis (ex.: Histórico, só a direção
  // no menu do professor).
  const raw = (isStudent ? studentMenu : isCoordinator ? coordinatorMenu : isDirector ? directorMenu : menu).filter(
    (item) => !item.roles || item.roles.includes(user?.role),
  )
  // Fluência é de Português: só aparece com turma da disciplina. Até as turmas
  // chegarem (ou se falharem), o item fica oculto.
  const [hasPortuguese, setHasPortuguese] = useState(false)
  const needsClasses = fluencyEnabled && raw.some((item) => item.id === 'fluencia')

  useEffect(() => {
    if (!needsClasses) return undefined
    const ctrl = new AbortController()
    listClasses(ctrl.signal)
      .then((res) => setHasPortuguese(hasPortugueseClass(res?.items)))
      .catch(() => {})
    return () => ctrl.abort()
  }, [needsClasses, user?.id])

  const showFluency = fluencyEnabled && hasPortuguese
  const items = showFluency ? raw : raw.filter((item) => item.id !== 'fluencia')
  const displayName = user?.name || ''
  const homeTo = basePath || '/'

  return (
    <aside className="sidebar">
      <div className="sidebar__brand">
        <NavLink to={homeTo} aria-label="Início">
          <Logo />
        </NavLink>
      </div>

      <nav className="sidebar__nav" aria-label="Navegação principal">
        <ul>
          {items.map(({ id, label, to, Icon }) => (
            <li key={id}>
              <NavLink
                to={to}
                end={to === '/' || to === '/coordenador' || to === '/aluno' || to === '/diretor'}
                className={({ isActive }) =>
                  `nav-item${isActive ? ' nav-item--active' : ''}`
                }
              >
                {({ isActive }) => (
                  <>
                    <span className="nav-item__icon">
                      <Icon solid={isActive} />
                    </span>
                    <span className="nav-item__label">{label}</span>
                  </>
                )}
              </NavLink>
            </li>
          ))}
        </ul>
      </nav>

      <div className="sidebar__footer">
        <div className="profile">
          <ProfileAvatar name={displayName} userId={user?.id} editable={!isStudent} />
          <span className="profile__info">
            <span className="profile__name">{displayName}</span>
            <button type="button" className="profile__link" onClick={() => logout()}>
              Sair
            </button>
          </span>
        </div>
      </div>
    </aside>
  )
}
