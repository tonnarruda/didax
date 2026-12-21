import { useSearchParams } from 'react-router-dom'
import { PageHeader, Tabs } from '@/ui'
import { FlagsTab } from './FlagsTab'
import { ParametersTab } from './ParametersTab'
import './settings.css'

/** Configurações globais (RF-012): parâmetros e feature flags. */
export function SettingsPage() {
  const [params, setParams] = useSearchParams()
  const tab = params.get('aba') === 'flags' ? 'flags' : 'parametros'
  return (
    <>
      <PageHeader title="Configurações" subtitle="Parâmetros globais da plataforma e feature flags. Toda alteração fica no histórico e na auditoria." />
      <Tabs
        label="Seções de configurações"
        active={tab}
        onChange={(k) => setParams(k === 'parametros' ? {} : { aba: k }, { replace: true })}
        items={[
          { key: 'parametros', label: 'Parâmetros' },
          { key: 'flags', label: 'Feature flags' },
        ]}
      />
      {tab === 'parametros' ? <ParametersTab /> : <FlagsTab />}
    </>
  )
}
