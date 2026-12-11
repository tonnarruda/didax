import { useEffect, useRef } from 'react'
import { Link, Navigate, NavLink, Outlet, useLocation } from 'react-router-dom'

import { useRole } from '../../hooks/useRole.jsx'
import { legacyLetramentoPath } from '../../lib/letramento.js'
import './Literacy.css'

const STAFF_SECTIONS = [
  { to: 'producao-textual', label: 'Produção Textual' },
  { to: 'leitura', label: 'Fluência Leitora' },
  { to: 'redacao-enem', label: 'Redação ENEM' },
  { to: 'evolucao', label: 'Evolução' },
]

// PRD §12.2: menu do estudante.
const STUDENT_SECTIONS = [
  { to: 'producao-textual', label: 'Minhas redações' },
  { to: 'leitura', label: 'Minhas leituras' },
  { to: 'redacao-enem', label: 'Preparação ENEM' },
  { to: 'evolucao', label: 'Minha evolução' },
]

// Coordenação e direção: só a visão geral (D-21). Turma, aluno e atividade
// abrem a partir dela, só para leitura, com o caminho de volta.
const MANAGER_SECTIONS = [{ to: 'visao-geral', label: 'Visão geral' }]

/** Seções do módulo para o papel (exportado para teste). */
export const letramentoSections = (isStudent, isManager = false) => (isStudent ? STUDENT_SECTIONS : isManager ? MANAGER_SECTIONS : STAFF_SECTIONS)

/** Entrada do módulo: a gestão abre na visão geral; o resto, na produção textual. */
export function LetramentoIndex() {
  const { isCoordinator, isDirector } = useRole()
  return <Navigate to={isCoordinator || isDirector ? 'visao-geral' : 'producao-textual'} replace />
}

/**
 * Módulo Letramento (SPEC-023): um item no menu e as seções dentro dele, cada
 * uma com o próprio endereço (link, notificação e "voltar" continuam valendo).
 */
export default function LetramentoLayout() {
  const { isStudent, isCoordinator, isDirector, href } = useRole()
  const { pathname } = useLocation()
  const listRef = useRef(null)
  // No celular a barra rola: a seção ativa entra na tela, só na horizontal
  // (mesma regra das abas, components/Tabs.jsx).
  useEffect(() => {
    const list = listRef.current
    const link = list?.querySelector('.lit-sections__link--active')
    if (!list || !link || list.scrollWidth <= list.clientWidth) return
    const left = link.offsetLeft - list.offsetLeft
    if (left < list.scrollLeft) list.scrollLeft = left
    else if (left + link.offsetWidth > list.scrollLeft + list.clientWidth) list.scrollLeft = left + link.offsetWidth - list.clientWidth
  }, [pathname])
  const manager = !isStudent && (isCoordinator || isDirector)
  if (manager) {
    const home = href('/letramento/visao-geral')
    return (
      <div className="lit-module">
        {pathname !== home && (
          <p className="lit-back">
            <Link to={home}>← Visão geral</Link>
          </p>
        )}
        <Outlet />
      </div>
    )
  }
  return (
    <div className="lit-module">
      <nav className="lit-sections" aria-label="Seções do Letramento">
        <span className="lit-sections__module">Letramento</span>
        <ul ref={listRef} className="lit-sections__list">
          {letramentoSections(isStudent, isCoordinator || isDirector).map((s) => (
            <li key={s.to}>
              <NavLink to={href(`/letramento/${s.to}`)} className={({ isActive }) => `lit-sections__link${isActive ? ' lit-sections__link--active' : ''}`}>
                {s.label}
              </NavLink>
            </li>
          ))}
        </ul>
      </nav>
      <Outlet />
    </div>
  )
}

/** Endereços de antes do módulo único: /producao-textual, /redacao-enem, /evolucao. */
export function LetramentoRedirect() {
  const { pathname, search } = useLocation()
  return <Navigate to={legacyLetramentoPath(pathname) + search} replace />
}
