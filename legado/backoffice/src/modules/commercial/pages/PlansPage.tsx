import { useNavigate, useSearchParams } from 'react-router-dom'
import { Button, Card, PageHeader, PendingFeature, Tabs } from '@/components'
import { PriceTableForm } from '../components/PriceTableForm'
import { ProposalsList } from '../components/ProposalsList'
import { LETRAMENTO_LABEL, PACKAGES } from '../utils/labels'

const TABS = [
  { id: 'planos', label: 'Planos' },
  { id: 'precos', label: 'Tabela de preços' },
  { id: 'propostas', label: 'Propostas' },
]

/**
 * Planos e preços (§3.4). Hoje o "plano" é o nível comercial (Core, Gestão)
 * com o preço por professor da tabela; o cadastro de planos como entidade
 * própria ainda não tem API.
 */
export function PlansPage() {
  const navigate = useNavigate()
  const [params, setParams] = useSearchParams()
  const tab = TABS.some((t) => t.id === params.get('aba')) ? (params.get('aba') as string) : 'planos'
  return (
    <>
      <PageHeader
        title="Planos e preços"
        subtitle="Níveis comerciais, tabela de preços e propostas para as escolas."
        actions={
          tab === 'propostas' && (
            <Button variant="primary" onClick={() => navigate('/comercial/planos/propostas/nova')}>
              Nova proposta
            </Button>
          )
        }
      />
      <Tabs tabs={TABS} active={tab} onChange={(id) => setParams({ aba: id }, { replace: true })}>
        {tab === 'planos' && <PlansOverview onPrices={() => setParams({ aba: 'precos' })} />}
        {tab === 'precos' && <PriceTableForm />}
        {tab === 'propostas' && <ProposalsList />}
      </Tabs>
    </>
  )
}

function PlansOverview({ onPrices }: { onPrices: () => void }) {
  return (
    <>
      <div className="grid grid--2">
        {PACKAGES.map((p) => (
          <Card key={p.id} title={p.label}>
            <p>{p.description}</p>
            <p className="muted">Cobrança por professor, por mês, ou valor fechado (mensal ou anual) combinado na proposta.</p>
          </Card>
        ))}
        <Card title={`${LETRAMENTO_LABEL} (módulo adicional)`}>
          <p>Somado a qualquer nível, por professor com o módulo.</p>
        </Card>
      </div>
      <div className="form-actions">
        <Button onClick={onPrices}>Ver e editar preços</Button>
      </div>
      <PendingFeature
        title="Cadastro de planos"
        reason="O documento pede planos com nome, descrição, valor, periodicidade, funcionalidades incluídas, limites de utilização e situação. A API atual só tem os níveis fixos (Core, Gestão, Letramento) e a tabela de preços; não existe cadastro de planos como entidade própria para criar, editar ou inativar."
        phase="Fase 3 — Comercial (depende de API nova no backend)"
      />
    </>
  )
}
