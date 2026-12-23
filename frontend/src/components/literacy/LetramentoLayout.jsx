import { useEffect, useRef } from 'react'
import { Link, Navigate, NavLink, Outlet, useLocation } from 'react-router-dom'

import { useAuth } from '../../hooks/useAuth.jsx'
import { useRole } from '../../hooks/useRole.jsx'
import { legacyLetramentoPath } from '../../lib/letramento.js'
import { hasModule, Module } from '../../lib/modules.js'
import '../../pages/PlansListPage.css'
import './Literacy.css'

// Cada seção é de uma parte do Letramento, vendida à parte (DIDAX-COM-004);
// Evolução junta todas e aparece com qualquer uma.
const STAFF_SECTIONS = [
  { to: 'producao-textual', label: 'Produção Textual', module: Module.producaoTextual },
  { to: 'leitura', label: 'Fluência Leitora', module: Module.fluenciaLeitora },
  { to: 'redacao-enem', label: 'Redação ENEM', module: Module.redacaoEnem },
  { to: 'evolucao', label: 'Evolução' },
]

// PRD §12.2: menu do estudante.
const STUDENT_SECTIONS = [
  { to: 'producao-textual', label: 'Minhas redações', module: Module.producaoTextual },
  { to: 'leitura', label: 'Minhas leituras', module: Module.fluenciaLeitora },
  { to: 'redacao-enem', label: 'Preparação ENEM', module: Module.redacaoEnem },
  { to: 'evolucao', label: 'Minha evolução' },
]

// Coordenação e direção: só a visão geral (D-21). Turma, aluno e atividade
// abrem a partir dela, só para leitura, com o caminho de volta.
const MANAGER_SECTIONS = [{ to: 'visao-geral', label: 'Visão geral' }]

/** Seções do módulo para o papel, só das partes que a escola tem (exportado para teste). */
export const letramentoSections = (isStudent, isManager = false, user = null) =>
  (isStudent ? STUDENT_SECTIONS : isManager ? MANAGER_SECTIONS : STAFF_SECTIONS).filter((s) => !s.module || hasModule(user, s.module))

/** Entrada do módulo: a gestão abre na visão geral; o resto, na primeira parte que a escola tem. */
export function LetramentoIndex() {
  const { isCoordinator, isDirector, isStudent } = useRole()
  const { user } = useAuth()
  if (!isStudent && (isCoordinator || isDirector)) return <Navigate to="visao-geral" replace />
  return <Navigate to={letramentoSections(isStudent, false, user)[0]?.to ?? 'evolucao'} replace />
}

/**
 * Módulo Letramento (SPEC-023): um item no menu e as seções dentro dele, cada
 * uma com o próprio endereço (link, notificação e "voltar" continuam valendo).
 */
export default function LetramentoLayout() {
  const { isStudent, isCoordinator, isDirector, href } = useRole()
  const { user } = useAuth()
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
  const sections = letramentoSections(isStudent, false, user)
  // Na tela principal de cada seção o título é o do módulo, como em Turmas e
  // Avaliações; nas telas de detalhe vale o título da própria tela.
  const atSection = sections.some((s) => pathname === href(`/letramento/${s.to}`))
  return (
    <div className="lit-module">
      {atSection && <ModuleHead isStudent={isStudent} />}
      <nav className="lit-sections" aria-label="Seções do Letramento">
        <ul ref={listRef} className="lit-sections__list">
          {sections.map((s) => (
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

/** Título do módulo, no padrão das outras telas (pl-head). */
export function ModuleHead({ isStudent = false, manager = false, scope = 'da escola' }) {
  const sub = manager
    ? `Visão geral ${scope}, calculada com as avaliações publicadas.`
    : isStudent
      ? 'Suas redações, suas leituras e a preparação para o ENEM.'
      : 'Produção textual, fluência leitora e redação ENEM, com a evolução de cada turma.'
  return (
    <div className="pl-head">
      <div className="pl-head__text">
        <h1 className="pl-head__title">Letramento</h1>
        <p className="pl-head__sub">{sub}</p>
      </div>
    </div>
  )
}

/** Endereços de antes do módulo único: /producao-textual, /redacao-enem, /evolucao. */
export function LetramentoRedirect() {
  const { pathname, search } = useLocation()
  return <Navigate to={legacyLetramentoPath(pathname) + search} replace />
}
