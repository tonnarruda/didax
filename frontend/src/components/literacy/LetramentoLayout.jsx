import { Link, Navigate, Outlet, useLocation } from 'react-router-dom'

import { useAuth } from '../../hooks/useAuth.jsx'
import { useRole } from '../../hooks/useRole.jsx'
import { legacyLetramentoPath } from '../../lib/letramento.js'
import { hasModule, Module } from '../../lib/modules.js'
import { canRadar } from '../../lib/radar.js'
import SectionNav from '../SectionNav.jsx'
import '../../pages/PlansListPage.css'
import './Literacy.css'

// Cada seção é de uma parte do Letramento, vendida à parte (DIDAX-COM-004);
// Evolução junta todas e aparece com qualquer uma.
const STAFF_SECTIONS = [
  { to: 'producao-textual', label: 'Produção Textual', module: Module.producaoTextual },
  { to: 'redacao-enem', label: 'Redação ENEM', module: Module.redacaoEnem },
  { to: 'evolucao', label: 'Evolução' },
  // Com o Radar, a lista de intervenções é a dele, com as duas origens.
  { to: 'intervencoes', label: 'Intervenções', when: (user) => !canRadar(user, 'intervencoes') },
]

// PRD §12.2: menu do estudante.
const STUDENT_SECTIONS = [
  { to: 'producao-textual', label: 'Minhas redações', module: Module.producaoTextual },
  { to: 'redacao-enem', label: 'Preparação ENEM', module: Module.redacaoEnem },
  { to: 'evolucao', label: 'Minha evolução' },
]

// Coordenação e direção: só a visão geral (D-21). Turma, aluno e atividade
// abrem a partir dela, só para leitura, com o caminho de volta.
const MANAGER_SECTIONS = [{ to: 'visao-geral', label: 'Visão geral' }]

/** Seções do módulo para o papel, só das partes que a escola tem (exportado para teste). */
export const letramentoSections = (isStudent, isManager = false, user = null) =>
  (isStudent ? STUDENT_SECTIONS : isManager ? MANAGER_SECTIONS : STAFF_SECTIONS).filter((s) => (!s.module || hasModule(user, s.module)) && (!s.when || s.when(user)))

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
      <SectionNav label="Seções do Letramento" sections={sections.map((s) => ({ to: href(`/letramento/${s.to}`), label: s.label }))} />
      <Outlet />
    </div>
  )
}

/** Título do módulo, no padrão das outras telas (pl-head). */
export function ModuleHead({ isStudent = false, manager = false, scope = 'da escola' }) {
  const sub = manager
    ? `Visão geral ${scope}, calculada com as avaliações publicadas.`
    : isStudent
      ? 'Suas redações e a preparação para o ENEM.'
      : 'Produção textual e redação ENEM, com a evolução de cada turma.'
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
