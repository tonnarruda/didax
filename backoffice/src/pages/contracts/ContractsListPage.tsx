import { useMemo, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { commercialApi, CONTRACT_STATUS_LABELS, type ContractRow, type ContractStatus2 } from '@/api/commercial'
import { useAsync } from '@/hooks/useAsync'
import { DataTable, matches, SearchInput, SelectFilter, type Column } from '@/ui'
import { formatCents, formatDate } from '@/utils/format'
import { ContractStatusBadge, LicenseMeter } from './labels'

/** Contratos de todas as escolas com status 2.0, plano e licença (RF-005). */
export function ContractsListPage() {
  const state = useAsync(() => commercialApi.contracts().then((r) => r.items), [])
  const navigate = useNavigate()
  const [params, setParams] = useSearchParams()
  const [q, setQ] = useState('')
  const [org, setOrg] = useState('')
  const [plan, setPlan] = useState('')
  const status = params.get('status') ?? ''
  const setStatus = (v: string) => setParams(v ? { status: v } : {}, { replace: true })

  const orgOptions = useMemo(() => {
    const m = new Map<string, string>()
    state.data?.forEach((r) => r.organization_id && m.set(r.organization_id, r.organization_name))
    return [...m].map(([value, label]) => ({ value, label })).sort((a, b) => a.label.localeCompare(b.label))
  }, [state.data])
  const planOptions = useMemo(() => {
    const m = new Map<string, string>()
    state.data?.forEach((r) => r.terms.plan_id && m.set(r.terms.plan_id, r.plan_name || r.terms.plan_id))
    return [...m].map(([value, label]) => ({ value, label }))
  }, [state.data])

  const rows = useMemo(
    () =>
      state.data?.filter(
        (r) =>
          (!status || r.status === status) &&
          (!org || r.organization_id === org) &&
          (!plan || (plan === '-' ? !r.terms.plan_id : r.terms.plan_id === plan)) &&
          matches(q, r.school_name, r.organization_name, r.plan_name),
      ),
    [state.data, status, org, plan, q],
  )

  const columns: Column<ContractRow>[] = [
    {
      key: 'school', header: 'Escola', primary: true, sort: (r) => r.school_name.toLowerCase(), csv: (r) => r.school_name,
      render: (r) => <span className="cell-title">{r.school_name}</span>,
    },
    { key: 'org', header: 'Organização', sort: (r) => r.organization_name.toLowerCase(), csv: (r) => r.organization_name, render: (r) => r.organization_name || <span className="muted">Sem organização</span> },
    { key: 'status', header: 'Status', sort: (r) => r.status, csv: (r) => CONTRACT_STATUS_LABELS[r.status], render: (r) => <ContractStatusBadge status={r.status} /> },
    {
      key: 'plan', header: 'Plano', sort: (r) => r.plan_name, csv: (r) => r.plan_name,
      render: (r) => (r.plan_name ? <span>{r.plan_name}{r.terms.plan_version ? <span className="cell-sub">versão {r.terms.plan_version}</span> : null}</span> : <span className="muted">Sem plano</span>),
    },
    {
      key: 'monthly', header: 'Mensalidade', align: 'right', sort: (r) => r.contract?.monthly_cents ?? 0, csv: (r) => ((r.contract?.monthly_cents ?? 0) / 100).toFixed(2),
      render: (r) => formatCents(r.contract?.monthly_cents ?? null),
    },
    {
      key: 'reference', header: 'Referência do plano', align: 'right', sort: (r) => r.reference_cents, csv: (r) => (r.reference_cents / 100).toFixed(2), hideOnMobile: true,
      render: (r) => (r.terms.plan_id ? formatCents(r.reference_cents) : '—'),
    },
    {
      key: 'license', header: 'Licença', sort: (r) => r.licensing.percent, csv: (r) => `${r.licensing.registered}/${r.licensing.licensed} (${r.licensing.active} ativos)`,
      render: (r) => <LicenseMeter l={r.licensing} />,
    },
    {
      key: 'term', header: 'Vigência', sort: (r) => r.contract?.ends_on ?? '9', csv: (r) => (r.contract ? `${r.contract.starts_on} a ${r.contract.ends_on}` : ''), hideOnMobile: true,
      render: (r) => (r.contract ? `${formatDate(r.contract.starts_on)} a ${formatDate(r.contract.ends_on)}` : '—'),
    },
  ]

  const filtering = !!(q || status || org || plan)
  return (
    <DataTable
      caption="Contratos"
      columns={columns}
      rows={rows}
      rowKey={(r) => r.school_id}
      loading={state.loading}
      error={state.error}
      onRetry={state.reload}
      onRowClick={(r) => navigate(`/contratos/escola/${encodeURIComponent(r.school_id)}`)}
      exportName="contratos"
      emptyTitle={filtering ? 'Nenhum contrato com esses filtros' : 'Nenhuma escola cadastrada'}
      emptyMessage={filtering ? undefined : 'Cadastre escolas em Escolas e unidades; o contrato é feito na página de cada uma.'}
      toolbar={
        <>
          <SearchInput value={q} onChange={setQ} placeholder="Escola, organização ou plano" />
          <SelectFilter label="Status" value={status} onChange={setStatus} options={(Object.keys(CONTRACT_STATUS_LABELS) as ContractStatus2[]).map((s) => ({ value: s, label: CONTRACT_STATUS_LABELS[s] }))} />
          <SelectFilter label="Organização" value={org} onChange={setOrg} allLabel="Todas" options={orgOptions} />
          <SelectFilter label="Plano" value={plan} onChange={setPlan} options={[...planOptions, { value: '-', label: 'Sem plano' }]} />
        </>
      }
    />
  )
}
