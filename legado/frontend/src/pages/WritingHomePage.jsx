import { useSearchParams } from 'react-router-dom'

import ActivitiesPanel from '../components/literacy/ActivitiesPanel.jsx'
import { StudentWritingList } from '../components/literacy/StudentLists.jsx'
import PendingPanel from '../components/literacy/PendingPanel.jsx'
import PromptsPanel from '../components/literacy/PromptsPanel.jsx'
import RubricsPanel from '../components/literacy/RubricsPanel.jsx'
import { TabPanel, Tabs } from '../components/Tabs.jsx'
import { Banner } from '../components/ui.jsx'
import { useCorrectionQueue } from '../hooks/useCorrectionQueue.js'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useLiteracyManage } from '../hooks/useLiteracyManage.js'
import { useRole } from '../hooks/useRole.jsx'
import { pendingCount } from '../lib/correctionQueue.js'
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
  const [params, setParams] = useSearchParams()
  useDocumentTitle(isStudent ? 'Minhas redações' : 'Produção Textual')
  // A fila de correção é buscada aqui para o número da aba e para a própria aba.
  const queue = useCorrectionQueue(!isStudent && canManage)
  const count = pendingCount(queue.waiting.data?.items, queue.pending.data?.items, 'writing')
  const tabs = TABS.filter((t) => !t.manage || canManage).map((t) => (t.id === 'pendentes' ? { ...t, count } : t))
  const current = tabs.some((t) => t.id === params.get('aba')) ? params.get('aba') : tabs[0].id
  const setTab = (id) => setParams(id === tabs[0].id ? {} : { aba: id }, { replace: true })

  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h2 className="lit-section-title">{isStudent ? 'Minhas redações' : 'Produção Textual'}</h2>
          <p className="page-head__subtitle">
            {isStudent
              ? 'Escreva as redações que o professor propõe e acompanhe o feedback de cada uma.'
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
        <StudentWritingList />
      ) : (
        <>
          <Tabs tabs={tabs} active={current} onChange={setTab} idPrefix="lit" label="Produção Textual" />
          <TabPanel idPrefix="lit" id={current}>
            {current === 'pendentes' && <PendingPanel queue={queue} scope="writing" />}
            {current === 'propostas' && <PromptsPanel canManage={canManage} />}
            {current === 'atividades' && <ActivitiesPanel canManage={canManage} />}
            {current === 'rubricas' && <RubricsPanel canManage={canManage} />}
          </TabPanel>
        </>
      )}
    </div>
  )
}
