import { Outlet } from 'react-router-dom'
import { PageHeader, Tabs } from '@/ui'
import './contracts.css'

/** Planos e contratos (RF-005): contratos por escola, planos, pacotes do Letramento e propostas. */
export function ContractsLayout() {
  return (
    <>
      <PageHeader title="Planos e contratos" subtitle="Relacionamento comercial: contratos das escolas, planos e o que cada um libera, pacotes do Letramento e propostas." />
      <Tabs
        label="Seções de planos e contratos"
        items={[
          { key: 'contratos', label: 'Contratos', to: '/contratos' },
          { key: 'planos', label: 'Planos', to: '/contratos/planos' },
          { key: 'letramento', label: 'Pacotes do Letramento', to: '/contratos/letramento' },
          { key: 'propostas', label: 'Propostas', to: '/contratos/propostas' },
        ]}
      />
      <Outlet />
    </>
  )
}
