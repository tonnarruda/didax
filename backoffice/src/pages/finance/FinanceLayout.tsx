import { Outlet } from 'react-router-dom'
import { useCan } from '@/permissions/RequirePermission'
import { PageHeader, Tabs } from '@/ui'
import './finance.css'

/** Financeiro (RF-006): visão geral, cobranças, câmbio e custos da IA. */
export function FinanceLayout() {
  // Aportes vêm de GET /credits, que exige ia_consumo.ler no backend.
  const canAI = useCan('ia_consumo.ler')
  return (
    <>
      <PageHeader title="Financeiro" subtitle="Receita recorrente, cobranças, câmbio e custos da IA." />
      <Tabs
        label="Seções do financeiro"
        items={[
          { key: 'visao', label: 'Visão geral', to: '/financeiro' },
          { key: 'cobrancas', label: 'Cobranças', to: '/financeiro/cobrancas' },
          { key: 'cambio', label: 'Câmbio', to: '/financeiro/cambio' },
          { key: 'ia', label: 'Custos da IA', to: '/financeiro/custos-ia', hidden: !canAI },
        ]}
      />
      <Outlet />
    </>
  )
}
