import { Outlet } from 'react-router-dom'
import { useCan } from '@/permissions/RequirePermission'
import { PageHeader, Tabs } from '@/ui'
import './finance.css'

/** Financeiro (RF-006): visão geral, cobranças, câmbio e saldo no provedor de IA. */
export function FinanceLayout() {
  // O saldo vem de GET /ai/provider-balance, que exige ia_consumo.ler no backend.
  const canAI = useCan('ia_consumo.ler')
  return (
    <>
      <PageHeader title="Financeiro" subtitle="Receita recorrente, cobranças, rentabilidade, comissões, câmbio e saldo no provedor de IA." />
      <Tabs
        label="Seções do financeiro"
        items={[
          { key: 'visao', label: 'Visão geral', to: '/financeiro' },
          { key: 'cobrancas', label: 'Cobranças', to: '/financeiro/cobrancas' },
          { key: 'rentabilidade', label: 'Rentabilidade', to: '/financeiro/rentabilidade' },
          { key: 'comissoes', label: 'Comissões', to: '/financeiro/comissoes' },
          { key: 'cambio', label: 'Câmbio', to: '/financeiro/cambio' },
          { key: 'ia', label: 'Saldo no provedor', to: '/financeiro/saldo-provedor', hidden: !canAI },
        ]}
      />
      <Outlet />
    </>
  )
}
