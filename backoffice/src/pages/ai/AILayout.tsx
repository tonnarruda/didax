import { Outlet } from 'react-router-dom'
import { PageHeader, Tabs } from '@/ui'
import './ai.css'

/** IA e consumo (RF-007): consumo, custo por escola, limites e uso justo. */
export function AILayout() {
  return (
    <>
      <PageHeader title="IA e consumo" subtitle="Quanto a IA custa para a DIDAX, por quem e em quê, e os limites de uso." />
      <Tabs
        label="Seções de IA e consumo"
        items={[
          { key: 'consumo', label: 'Consumo', to: '/ia' },
          { key: 'escolas', label: 'Custo por escola', to: '/ia/escolas' },
          { key: 'limites', label: 'Limites', to: '/ia/limites' },
          { key: 'uso-justo', label: 'Uso justo', to: '/ia/uso-justo' },
        ]}
      />
      <Outlet />
    </>
  )
}
