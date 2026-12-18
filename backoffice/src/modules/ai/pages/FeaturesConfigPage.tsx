import { useState } from 'react'
import { Card, DataTable, ErrorState, LoadingState, PageHeader, StatusBadge, Tabs, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { CalibrationTable } from '../components/CalibrationTable'
import { RF001Pending } from '../components/RF001Pending'
import { ScopeLimits } from '../components/ScopeLimits'
import { WeightsEditor } from '../components/WeightsEditor'
import { aiApi } from '../services/api'
import type { AICatalog, TaskModel } from '../types'
import { featureLabel } from '../utils/labels'

function taskColumns(catalog: AICatalog): Column<TaskModel>[] {
  return [
    { key: 'task', header: 'Funcionalidade', render: (t) => featureLabel(t.task), sortValue: (t) => featureLabel(t.task) },
    { key: 'provider', header: 'Provedor', render: (t) => catalog.providers.find((p) => p.id === t.provider)?.name ?? t.provider },
    { key: 'model', header: 'Modelo', render: (t) => <code>{t.model}</code>, sortValue: (t) => t.model },
    { key: 'origin', header: 'Origem', render: (t) => (t.default ? <StatusBadge>Padrão (AI_MODEL)</StatusBadge> : <StatusBadge tone="info">Definido na tarefa</StatusBadge>) },
  ]
}

/** Configuração das funcionalidades de IA (§3.5): modelo por tarefa, pesos e calibração. */
export function FeaturesConfigPage() {
  const [tab, setTab] = useState('models')
  const catalog = useAsync(() => aiApi.catalog(), [])
  const calibration = useAsync(() => aiApi.calibration(3), [])

  return (
    <>
      <PageHeader title="Configuração de funcionalidades" subtitle="Que modelo cada funcionalidade usa e quantos créditos cada uso consome." />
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
            <Card>
              {catalog.loading && !catalog.data ? (
                <LoadingState />
              ) : catalog.error ? (
                <ErrorState message={catalog.error} onRetry={catalog.reload} />
              ) : catalog.data ? (
                <DataTable columns={taskColumns(catalog.data)} rows={catalog.data.tasks} rowKey={(t) => t.task} empty="Nenhuma funcionalidade de IA configurada." pageSize={50} />
              ) : null}
            </Card>
            <RF001Pending title="Alterar o provedor ou o modelo de uma funcionalidade" what="A associação funcionalidade → modelo vem dos arquivos de prompt da API (cabeçalho model) e do AI_MODEL; não há API para alterá-la." />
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
