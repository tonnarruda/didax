import { useState } from 'react'
import { Link } from 'react-router-dom'
import { Card, ErrorState, LoadingState, PageHeader, Tabs } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { CalibrationTable } from '../components/CalibrationTable'
import { RoutesEditor } from '../components/RoutesEditor'
import { ScopeLimits } from '../components/ScopeLimits'
import { WeightsEditor } from '../components/WeightsEditor'
import { aiApi } from '../services/api'

/** Configuração das funcionalidades de IA (§3.5): provedor e modelo por tarefa, pesos e calibração. */
export function FeaturesConfigPage() {
  const [tab, setTab] = useState('models')
  const calibration = useAsync(() => aiApi.calibration(3), [])

  return (
    <>
      <PageHeader title="Configuração de funcionalidades" subtitle="Que provedor e modelo cada funcionalidade usa e quantos créditos cada uso consome." />
      <Tabs
        tabs={[
          { id: 'models', label: 'Modelo por funcionalidade' },
          { id: 'weights', label: 'Pesos de crédito' },
          { id: 'calibration', label: 'Calibração' },
        ]}
        active={tab}
        onChange={setTab}
      >
        {tab === 'models' && (
          <>
            <ScopeLimits />
            <p className="muted">
              Só aparecem os modelos com preço vigente. Para usar um modelo novo, cadastre o preço antes em <Link to="/ia/precos">Preços dos modelos</Link>.
            </p>
            <Card>
              <RoutesEditor />
            </Card>
          </>
        )}
        {tab === 'weights' && <WeightsEditor calibration={calibration.data?.features} />}
        {tab === 'calibration' &&
          (calibration.loading && !calibration.data ? (
            <LoadingState />
          ) : calibration.error ? (
            <ErrorState message={calibration.error} onRetry={calibration.reload} />
          ) : calibration.data ? (
            <CalibrationTable features={calibration.data.features} reference={calibration.data.reference_micro_usd_per_credit} />
          ) : null)}
      </Tabs>
    </>
  )
}
