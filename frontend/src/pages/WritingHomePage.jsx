import { useState } from 'react'

import ActivitiesPanel from '../components/literacy/ActivitiesPanel.jsx'
import PendingPanel from '../components/literacy/PendingPanel.jsx'
import PromptsPanel from '../components/literacy/PromptsPanel.jsx'
import RubricsPanel from '../components/literacy/RubricsPanel.jsx'
import { TabPanel, Tabs } from '../components/Tabs.jsx'
import { Banner } from '../components/ui.jsx'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useLiteracyManage } from '../hooks/useLiteracyManage.js'
import { useRole } from '../hooks/useRole.jsx'
import './ModulePages.css'

const TABS = [
  { id: 'pendentes', label: 'Correções pendentes', manage: true },
  { id: 'propostas', label: 'Propostas' },
  { id: 'atividades', label: 'Atividades' },
  { id: 'rubricas', label: 'Rubricas' },
]

/**
 * Produção Textual do Letramento (SPEC-023): propostas, atividades, correções
 * pendentes e rubricas. Fluência Leitora, Redação ENEM e Evolução são seções
 * irmãs dentro do módulo (LetramentoLayout). O aluno vê as próprias produções.
 */
export default function WritingHomePage() {
  const { isStudent } = useRole()
  const { canManage, blocked } = useLiteracyManage()
  const [tab, setTab] = useState(null)
  useDocumentTitle(isStudent ? 'Minhas produções' : 'Produção Textual')
  const tabs = TABS.filter((t) => !t.manage || canManage)
  const current = tab ?? tabs[0].id

  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">{isStudent ? 'Minhas produções' : 'Produção Textual'}</h1>
          <p className="page-head__subtitle">
            {isStudent
              ? 'Escreva os textos que o professor propõe e acompanhe o feedback de cada um.'
              : 'Crie propostas de produção textual, publique para as turmas e revise as correções sugeridas pela IA.'}
          </p>
        </div>
      </header>
      {blocked && (
        <Banner tone="info">
          O Letramento não foi liberado para você. Para criar propostas, peça à coordenação ou à direção.
        </Banner>
      )}
      {isStudent ? (
        <ActivitiesPanel student />
      ) : (
        <>
          <Tabs tabs={tabs} active={current} onChange={setTab} idPrefix="lit" label="Produção Textual" />
          <TabPanel idPrefix="lit" id={current}>
            {current === 'pendentes' && <PendingPanel />}
            {current === 'propostas' && <PromptsPanel canManage={canManage} />}
            {current === 'atividades' && <ActivitiesPanel canManage={canManage} />}
            {current === 'rubricas' && <RubricsPanel canManage={canManage} />}
          </TabPanel>
        </>
      )}
    </div>
  )
}
