import { useState } from 'react'
import { aiOpsApi, type CalibrationFeature, type SchoolCreditLine } from '@/api/aiOps'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { Async, Badge, Card, DataTable, Kpi, KpiGrid, Meter, SelectFilter, type Column, type Tone } from '@/ui'
import { formatDate, formatMonth, formatNumber } from '@/utils/format'
import { CREDIT_MODE_LABELS, featureLabel, formatMicroUSD } from './aiFormat'
import { WeightsEditor } from './WeightsEditor'

const FLAG: Record<string, { label: string; tone: Tone }> = {
  prejuizo: { label: 'Peso baixo: custo acima da referência', tone: 'danger' },
  folga: { label: 'Peso alto: custo abaixo da referência', tone: 'info' },
  sem_cobranca: { label: 'Custo sem crédito cobrado', tone: 'warn' },
}

const MONTHS = [
  { value: '1', label: 'Último mês' },
  { value: '3', label: 'Últimos 3 meses' },
  { value: '6', label: 'Últimos 6 meses' },
]

const schoolColumns: Column<SchoolCreditLine>[] = [
  { key: 'school', header: 'Escola', primary: true, sort: (l) => l.school_name.toLowerCase(), csv: (l) => l.school_name, render: (l) => <span className="cell-title">{l.school_name}</span> },
  { key: 'mode', header: 'Modo', sort: (l) => l.balance.mode, csv: (l) => CREDIT_MODE_LABELS[l.balance.mode] ?? l.balance.mode, render: (l) => CREDIT_MODE_LABELS[l.balance.mode] ?? l.balance.mode, hideOnMobile: true },
  { key: 'allowance', header: 'Franquia', align: 'right', sort: (l) => l.balance.allowance, csv: (l) => l.balance.allowance, render: (l) => formatNumber(l.balance.allowance) },
  { key: 'used', header: 'Usados', align: 'right', sort: (l) => l.balance.used, csv: (l) => l.balance.used, render: (l) => formatNumber(l.balance.used) },
  { key: 'available', header: 'Disponíveis', align: 'right', sort: (l) => l.balance.available, csv: (l) => l.balance.available, render: (l) => formatNumber(l.balance.available), hideOnMobile: true },
  {
    key: 'percent', header: 'Uso', sort: (l) => l.percent, csv: (l) => l.percent,
    render: (l) => (
      <div className="stack stack--sm">
        <Meter value={l.percent} label={`Uso de créditos de ${l.school_name}`} tone={l.percent >= 100 ? 'danger' : l.percent >= 80 ? 'warn' : 'ok'} />
        <span className="small">{l.percent}%</span>
      </div>
    ),
  },
  { key: 'blocked', header: 'Situação', sort: (l) => (l.balance.blocked ? 1 : 0), csv: (l) => (l.balance.blocked ? 'Bloqueada' : 'Liberada'), render: (l) => (l.balance.blocked ? <Badge tone="danger">Bloqueada</Badge> : <Badge tone="ok">Liberada</Badge>) },
]

const calibrationColumns: Column<CalibrationFeature>[] = [
  { key: 'feature', header: 'Funcionalidade', primary: true, sort: (f) => featureLabel(f.feature), csv: (f) => featureLabel(f.feature), render: (f) => featureLabel(f.feature) },
  { key: 'weight', header: 'Peso', align: 'right', sort: (f) => f.weight, csv: (f) => f.weight, render: (f) => f.weight },
  { key: 'credits', header: 'Créditos cobrados', align: 'right', sort: (f) => f.credits, csv: (f) => f.credits, render: (f) => formatNumber(f.credits), hideOnMobile: true },
  { key: 'calls', header: 'Chamadas', align: 'right', sort: (f) => f.calls, csv: (f) => f.calls, render: (f) => formatNumber(f.calls), hideOnMobile: true },
  { key: 'cost', header: 'Custo real', align: 'right', sort: (f) => f.cost_micro_usd, csv: (f) => (f.cost_micro_usd / 1e6).toFixed(4), render: (f) => formatMicroUSD(f.cost_micro_usd) },
  { key: 'per', header: 'Custo por crédito', align: 'right', sort: (f) => f.micro_usd_per_credit, csv: (f) => (f.micro_usd_per_credit / 1e6).toFixed(6), render: (f) => (f.credits ? formatMicroUSD(f.micro_usd_per_credit) : '—') },
  {
    key: 'flag', header: 'Situação', sort: (f) => f.flag, csv: (f) => FLAG[f.flag]?.label ?? '',
    render: (f) => {
      const flag = FLAG[f.flag]
      if (flag) return <Badge tone={flag.tone}>{flag.label}</Badge>
      return f.credits || f.calls ? <Badge tone="ok">Dentro da faixa</Badge> : <Badge>Sem uso</Badge>
    },
  },
  { key: 'suggested', header: 'Peso sugerido', align: 'right', sort: (f) => f.suggested, csv: (f) => f.suggested, render: (f) => f.suggested },
]

/** Créditos de IA (D-18: continuam existindo): saldo das escolas, saldo no provedor, calibração e pesos. */
export function CreditsTab() {
  const canEdit = useCan('ia_consumo.editar')
  const overview = useAsync(() => aiOpsApi.credits(), [])
  const [months, setMonths] = useState('3')
  const calibration = useAsync(() => aiOpsApi.calibration(Number(months)), [months])

  return (
    <>
      <Async state={overview}>
        {(o) => (
          <>
            <KpiGrid>
              <Kpi label="Escolas com créditos" value={formatNumber(o.schools.length)} hint={`Mês de ${formatMonth(o.period)}`} />
              <Kpi label="Escolas acima de 80%" value={formatNumber(o.above_80.length)} tone={o.above_80.length ? 'warn' : undefined} />
              <Kpi label="Saldo no provedor (Anthropic)" value={formatMicroUSD(o.anthropic.available_micro_usd)} tone={o.anthropic.below_committed ? 'danger' : undefined} hint="Estimado: aportes − gasto registrado" />
              <Kpi label="Gasto registrado" value={formatMicroUSD(o.anthropic.spent_micro_usd)} hint={o.anthropic.spent_since ? `Desde ${formatDate(o.anthropic.spent_since)}` : undefined} />
            </KpiGrid>
            {o.anthropic.below_committed && (
              <p className="notice notice--danger">
                O saldo estimado no provedor está abaixo dos créditos já vendidos e ainda não usados. Aporte sugerido: <strong>{formatMicroUSD(o.anthropic.suggested_topup_micro_usd)}</strong> (lançado
                em Financeiro).
              </p>
            )}
            <Card title="Créditos por escola" subtitle="Franquia do mês, uso e bloqueio.">
              <DataTable columns={schoolColumns} rows={o.schools} rowKey={(l) => l.school_id} exportName={`creditos-escolas-${o.period}`} emptyTitle="Nenhuma escola com créditos" />
            </Card>
          </>
        )}
      </Async>
      <Card title="Calibração" subtitle="Custo real por crédito cobrado contra a referência. A sugestão não muda nada sozinha." actions={<SelectFilter label="Período" value={months} onChange={setMonths} options={MONTHS} allLabel={null} />}>
        <Async state={calibration}>
          {(c) => (
            <div className="stack">
              <p className="muted small">Referência: {formatMicroUSD(c.reference_micro_usd_per_credit)} por crédito.</p>
              <DataTable columns={calibrationColumns} rows={c.features} rowKey={(f) => f.feature} pageSize={50} exportName="calibracao-creditos" emptyTitle="Sem dados de calibração" />
            </div>
          )}
        </Async>
      </Card>
      <WeightsEditor calibration={calibration.data?.features} canEdit={canEdit} />
    </>
  )
}
