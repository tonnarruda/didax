import { useState } from 'react'
import { aiOpsApi, type FairUsePerson, type FairUseSchool } from '@/api/aiOps'
import { useAsync } from '@/hooks/useAsync'
import { useMutation } from '@/hooks/useMutation'
import { useCan } from '@/permissions/RequirePermission'
import { Async, Badge, Button, Card, ConfirmDialog, DataTable, Field, FilterBar, Kpi, KpiGrid, Modal, SelectFilter, type Column } from '@/ui'
import { formatMonth, formatNumber } from '@/utils/format'
import { featureLabel, formatMicroUSD, parseDecimal } from './aiFormat'

const ROLE_LABELS: Record<string, string> = { professor: 'Professor', coordenador: 'Coordenação', diretor: 'Direção', administrador: 'Administração', aluno: 'Aluno' }

const peopleColumns: Column<FairUsePerson>[] = [
  {
    key: 'name', header: 'Pessoa', primary: true, sort: (p) => (p.name || '').toLowerCase(),
    render: (p) => (
      <>
        <span className="cell-title">{p.name || (p.user_id ? p.user_id : 'Tarefa do sistema')}</span>
        <span className="cell-sub">
          {ROLE_LABELS[p.role] ?? p.role} · {p.school_name}
        </span>
      </>
    ),
  },
  { key: 'calls', header: 'Chamadas', align: 'right', sort: (p) => p.calls, render: (p) => formatNumber(p.calls) },
  { key: 'cost', header: 'Custo real', align: 'right', sort: (p) => p.cost_micro_usd, render: (p) => formatMicroUSD(p.cost_micro_usd) },
  { key: 'top', header: 'Maior custo', render: (p) => featureLabel(p.features[0]?.feature), hideOnMobile: true },
  { key: 'over', header: 'Limite', sort: (p) => (p.over ? 1 : 0), render: (p) => (p.over ? <Badge tone="danger">Acima do limite</Badge> : <Badge tone="ok">Dentro</Badge>) },
]

const schoolColumns: Column<FairUseSchool>[] = [
  { key: 'school', header: 'Escola', primary: true, sort: (s) => s.school_name.toLowerCase(), render: (s) => <span className="cell-title">{s.school_name}</span> },
  { key: 'calls', header: 'Chamadas', align: 'right', sort: (s) => s.calls, render: (s) => formatNumber(s.calls) },
  { key: 'cost', header: 'Custo real', align: 'right', sort: (s) => s.cost_micro_usd, render: (s) => formatMicroUSD(s.cost_micro_usd) },
  { key: 'people', header: 'Pessoas com uso', align: 'right', sort: (s) => s.people, render: (s) => formatNumber(s.people), hideOnMobile: true },
  { key: 'over', header: 'Acima do limite', align: 'right', sort: (s) => s.over, render: (s) => (s.over ? <Badge tone="danger">{s.over}</Badge> : '0') },
]

/** Uso justo (SPEC-022): custo de IA por pessoa no mês contra o limite mensal em dólar. */
export function FairUseTab() {
  const canEdit = useCan('ia_consumo.editar')
  const [period, setPeriod] = useState('')
  const state = useAsync(() => aiOpsApi.fairUse(period || undefined), [period])
  const [editing, setEditing] = useState(false)
  const [confirm, setConfirm] = useState<number | null>(null)

  const save = useMutation((usd: number) => aiOpsApi.setFairUseThreshold(usd), {
    success: 'Limite de uso justo atualizado.',
    onDone: (r) => {
      setConfirm(null)
      setEditing(false)
      state.setData(r)
    },
  })
  const exportCsv = useMutation((p: string) => aiOpsApi.fairUseCsv(p))

  return (
    <Async state={state}>
      {(d) => (
        <>
          <FilterBar>
            <SelectFilter label="Mês" value={period || d.period} onChange={setPeriod} options={d.periods.map((p) => ({ value: p, label: formatMonth(p) }))} allLabel={null} />
            <Button busy={exportCsv.busy} onClick={() => void exportCsv.run(d.period)}>
              Exportar CSV
            </Button>
            {canEdit && (
              <Button onClick={() => setEditing(true)}>Alterar limite</Button>
            )}
          </FilterBar>
          <KpiGrid>
            <Kpi label="Limite mensal por pessoa" value={formatMicroUSD(d.threshold_micro_usd)} hint="Custo real em dólar" />
            <Kpi label="Custo real no mês" value={formatMicroUSD(d.cost_micro_usd)} hint={`${formatNumber(d.calls)} chamadas`} />
            <Kpi label="Pessoas acima do limite" value={formatNumber(d.people.filter((p) => p.over).length)} tone={d.people.some((p) => p.over) ? 'warn' : undefined} hint={`de ${formatNumber(d.people.length)} com uso`} />
          </KpiGrid>
          <Card title="Por pessoa" subtitle={d.current ? 'Mês em andamento.' : undefined}>
            <DataTable columns={peopleColumns} rows={d.people} rowKey={(p) => `${p.school_id}:${p.user_id}`} emptyTitle="Ninguém usou IA no mês" />
          </Card>
          <Card title="Por escola">
            <DataTable columns={schoolColumns} rows={d.schools} rowKey={(s) => s.school_id} emptyTitle="Nenhuma escola usou IA no mês" />
          </Card>
          {editing && (
            <ThresholdForm
              initial={d.threshold_micro_usd}
              onClose={() => setEditing(false)}
              onReview={(v) => {
                setEditing(false)
                setConfirm(v)
              }}
            />
          )}
          {confirm !== null && (
            <ConfirmDialog
              title="Confirmar novo limite"
              message={`O limite passa de ${formatMicroUSD(d.threshold_micro_usd)} para ${formatMicroUSD(Math.round(confirm * 1e6))} por pessoa no mês, para todas as escolas.`}
              confirmLabel="Alterar limite"
              busy={save.busy}
              onClose={() => setConfirm(null)}
              onConfirm={() => void save.run(confirm)}
            />
          )}
        </>
      )}
    </Async>
  )
}

/** Formulário do limite com estado próprio: digitar não re-renderiza a página. */
function ThresholdForm({ initial, onClose, onReview }: { initial: number; onClose: () => void; onReview: (usd: number) => void }) {
  const [value, setValue] = useState(String(initial / 1e6).replace('.', ','))
  const [error, setError] = useState<string>()
  function review() {
    const v = parseDecimal(value)
    if (v === undefined || v <= 0) return setError('Informe um valor em dólares maior que zero.')
    setError(undefined)
    onReview(v)
  }
  return (
    <Modal
      title="Alterar limite de uso justo"
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          <Button variant="primary" onClick={review}>
            Revisar
          </Button>
        </>
      }
    >
      <form
        noValidate
        onSubmit={(e) => {
          e.preventDefault()
          review()
        }}
      >
        <Field label="Limite mensal por pessoa (US$)" required error={error} hint="Vale para todas as escolas. Só marca quem passou; não bloqueia.">
          <input className="input" inputMode="decimal" value={value} onChange={(e) => setValue(e.target.value)} />
        </Field>
      </form>
    </Modal>
  )
}
