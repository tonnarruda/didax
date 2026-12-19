import { useEffect, useRef, useState } from 'react'
import { NavLink } from 'react-router-dom'

import { listClasses } from '../api/classes.js'
import { hasPortugueseClass } from '../lib/portugueseClass.js'
import { filterLetramentoItems, showLetramentoItem } from '../lib/letramento.js'
import { getLetramentoAccess } from '../api/letramento.js'
import { Feature, filterByModule, hasFeature } from '../lib/modules.js'
import Logo from './Logo.jsx'
import ProfileAvatar from './ProfileAvatar.jsx'
import { IconClose, IconLogout } from './icons/Icons.jsx'
import { coordinatorMenu, directorMenu, menu, studentMenu } from '../data/mock.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { useRole } from '../hooks/useRole.jsx'
import { roleLabel } from '../lib/session.js'
import './Sidebar.css'

/**
 * Menu lateral — itens e perfil mudam por papel da sessão.
 *
 * Acima de 900px fica fixo; até 900px é uma gaveta aberta pelo ☰ do topo,
 * como no backoffice. O rodapé mostra quem está logado e com qual papel.
 */
export default function Sidebar({ open, onClose }) {
  const { isCoordinator, isStudent, isDirector, basePath } = useRole()
  const { user, logout } = useAuth()
  // Letramento: feature flag da escola, ligada no backoffice e só com o módulo
  // contratado (SPEC-023 D-07). Quem bloqueia é o backend.
  const letramentoEnabled = hasFeature(user, Feature.literacyWriting)
  // Item com `roles` só aparece para esses papéis (ex.: Histórico, só a direção
  // no menu do professor); item com `module`, só com o módulo ligado na escola
  // (SPEC-022 MD-32).
  const raw = filterByModule(
    (isStudent ? studentMenu : isCoordinator ? coordinatorMenu : isDirector ? directorMenu : menu).filter(
      (item) => !item.roles || item.roles.includes(user?.role),
    ),
    user,
  )
  // O Letramento é de Português: só aparece com turma da disciplina. Até as
  // turmas chegarem (ou se falharem), o item fica oculto.
  const [hasPortuguese, setHasPortuguese] = useState(false)
  const needsClasses = letramentoEnabled && raw.some((item) => item.id === 'letramento')
  const closeRef = useRef(null)

  // Letramento por professor: com limite no contrato, o professor só vê o
  // item se foi escolhido, tenha ou não turma de Português.
  const [letramento, setLetramento] = useState(null)
  useEffect(() => {
    if (!needsClasses) return undefined
    const ctrl = new AbortController()
    listClasses(ctrl.signal)
      .then((res) => setHasPortuguese(hasPortugueseClass(res?.items)))
      .catch(() => {})
    if (user?.role === 'professor')
      getLetramentoAccess(ctrl.signal)
        .then(setLetramento)
        .catch(() => {})
    return () => ctrl.abort()
  }, [needsClasses, user?.id, user?.role])

  // Gaveta aberta: o foco entra nela (o teclado não fica preso atrás do fundo).
  useEffect(() => {
    if (open) closeRef.current?.focus()
  }, [open])

  const items = filterLetramentoItems(raw, {
    enabled: letramentoEnabled,
    visible: showLetramentoItem(letramento, hasPortuguese),
    manager: ['coordenador', 'diretor', 'administrador'].includes(user?.role),
  })
  const displayName = user?.name || ''
  const role = roleLabel(user?.role)
  const homeTo = basePath || '/'

  return (
    <aside
      id="app-sidebar"
      className={`sidebar${open ? ' sidebar--open' : ''}`}
      aria-label="Menu"
    >
      <div className="sidebar__brand">
        <NavLink to={homeTo} aria-label="Início" className="sidebar__logo">
          <Logo />
        </NavLink>
        <button ref={closeRef} type="button" className="sidebar__iconbtn sidebar__close" aria-label="Fechar menu" onClick={onClose}>
          <IconClose aria-hidden="true" />
        </button>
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
            <span className="profile__name" title={displayName}>{displayName}</span>
            {role && <span className="profile__role">{role}</span>}
          </span>
          <button type="button" className="sidebar__iconbtn profile__logout" title="Sair" aria-label="Sair" onClick={() => logout()}>
            <IconLogout aria-hidden="true" />
          </button>
        </div>
      </div>
    </aside>
  )
}
