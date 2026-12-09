import AuditTab from './AuditPage.jsx'
import HealthTab from './HealthPage.jsx'
import { PageHead, PageTabs, TabBody, useTabParam } from './Page.jsx'

const TABS = [
  { id: 'saude', label: 'Saúde' },
  { id: 'auditoria', label: 'Auditoria' },
]

/** Sistema: se a API e o banco respondem (Saúde) e o que a equipe Didax fez (Auditoria). */
export default function SystemPage() {
  const [tab, setTab] = useTabParam(TABS)
  return (
    <section className="bo-page">
      <PageHead title="Sistema" sub="Se a API e o banco estão respondendo, as falhas e o que a equipe Didax fez em cada escola." />
      <PageTabs tabs={TABS} active={tab} onChange={setTab} idPrefix="sys" label="Seções do sistema" />
      <TabBody idPrefix="sys" id={tab}>
        {tab === 'saude' ? <HealthTab /> : <AuditTab />}
      </TabBody>
    </section>
  )
}
