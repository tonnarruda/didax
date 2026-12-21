import { Outlet } from 'react-router-dom'
import { PageHeader, Tabs } from '@/ui'
import '../ai/ai.css'

/** Provedores e modelos de IA: catálogo, rota de cada funcionalidade e preços versionados. */
export function ProvidersLayout() {
  return (
    <>
      <PageHeader title="Provedores e modelos" subtitle="Quem atende cada funcionalidade de IA e quanto custa cada modelo." />
      <Tabs
        label="Seções de provedores e modelos"
        items={[
          { key: 'catalogo', label: 'Catálogo', to: '/provedores' },
          { key: 'rotas', label: 'Rotas por funcionalidade', to: '/provedores/rotas' },
          { key: 'precos', label: 'Preços dos modelos', to: '/provedores/precos' },
        ]}
      />
      <Outlet />
    </>
  )
}
