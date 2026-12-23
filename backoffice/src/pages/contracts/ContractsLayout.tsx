import { Outlet } from 'react-router-dom'
import { PageHeader, Tabs } from '@/ui'
import './contracts.css'

/** Planos e contratos (RF-005): contratos por escola, planos e propostas. */
export function ContractsLayout() {
  return (
    <>
      <PageHeader title="Planos e contratos" subtitle="Relacionamento comercial: contratos das escolas, planos e o que cada um libera, e propostas." />
      <Tabs
        label="Seções de planos e contratos"
        items={[
          { key: 'contratos', label: 'Contratos', to: '/contratos' },
          { key: 'planos', label: 'Planos', to: '/contratos/planos' },
          { key: 'propostas', label: 'Propostas', to: '/contratos/propostas' },
        ]}
      />
      <Outlet />
    </>
  )
}
