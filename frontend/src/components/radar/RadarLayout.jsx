import { useState } from 'react'
import { createPortal } from 'react-dom'
import { Navigate, Outlet, useLocation, useOutletContext } from 'react-router-dom'

import { useAuth } from '../../hooks/useAuth.jsx'
import { useRole } from '../../hooks/useRole.jsx'
import { letramentoOn } from '../../lib/modules.js'
import { canRadar, legacyRadarPath, radarSections } from '../../lib/radar.js'
import SectionNav from '../SectionNav.jsx'
import '../../pages/PlansListPage.css'
import './Radar.css'

const LEADS = {
  diagnostico: 'Diagnóstico por habilidade da BNCC e por aluno · Identifique lacunas de aprendizagem.',
  investigacoes: 'Poucas questões para confirmar uma dificuldade e achar a causa.',
  intervencoes: 'Acompanhe o andamento, o progresso dos alunos e os próximos passos.',
  evolucao: 'A média de cada turma, período a período, no ano letivo.',
}

const BY_STUDENT = 'Diagnóstico por aluno · Acompanhe o nível de cada estudante e planeje intervenções personalizadas.'

/**
 * Radar: um item no menu com Visão geral, Diagnóstico, Investigações,
 * Intervenções e Evolução histórica, cada seção com o próprio endereço. Na tela principal da seção
 * o título é o do módulo, como no Letramento; no detalhe vale o da tela.
 */
export default function RadarLayout() {
  const { user } = useAuth()
  const { href, scoped } = useRole()
  const { pathname, search } = useLocation()
  const [slot, setSlot] = useState(null)
  const sections = radarSections(user)
  const manager = (user?.role ?? 'professor') !== 'professor'
  const here = sections.find((s) => pathname.replace(/\/$/, '') === href(s.path))
  const byStudent = here?.id === 'diagnostico' && ['atencao', 'aluno'].includes(new URLSearchParams(search).get('visao'))
  let lead = here && LEADS[here.id]
  if (here?.id === 'geral') lead = `Visão geral ${manager && !scoped ? 'da escola' : 'das suas turmas'} · Identifique gargalos e atue onde é mais urgente.`
  if (byStudent) lead = BY_STUDENT
  else if (here?.id === 'diagnostico' && user?.role === 'administrador') lead = 'Diagnóstico por habilidade da BNCC · Identifique lacunas de aprendizagem.'
  return (
    <div className="radar">
      {here && (
        <div className="pl-head">
          <div className="pl-head__text">
            <h1 className="pl-head__title">Radar pedagógico</h1>
            <p className="pl-head__sub">{lead}</p>
          </div>
          <div ref={setSlot} className="radar-tools pl" />
        </div>
      )}
      <SectionNav label="Seções do Radar" sections={sections.map((s) => ({ to: href(s.path), label: s.label, end: s.end }))} />
      <Outlet context={slot} />
    </div>
  )
}

/** Filtros e ações da seção, à direita do título. */
export function HeadTools({ children }) {
  const slot = useOutletContext()
  return slot ? createPortal(children, slot) : null
}

/** Endereços de antes: /gestao, /diagnostico e /intervencoes, com os filtros. */
export function RadarRedirect() {
  const { pathname, search, hash } = useLocation()
  const { href } = useRole()
  const { user } = useAuth()
  let to = legacyRadarPath(pathname)
  // Só com o Letramento, a lista de intervenções é a dele.
  if (to === '/radar/intervencoes' && !canRadar(user, 'intervencoes') && letramentoOn(user)) to = '/letramento/intervencoes'
  return <Navigate to={href(to) + search + hash} replace />
}
