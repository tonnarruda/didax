import { useMemo, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { FINANCE_LABELS, ONBOARDING_LABELS, schoolsApi, type School } from '@/api/schools'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { Button, DataTable, downloadCSV, matches, PageHeader, SearchInput, SelectFilter, useToast, type Column, type CsvColumn } from '@/ui'
import { formatCNPJ, formatNumber } from '@/utils/format'
import { FinanceBadge, SchoolStatusBadge } from '../shared/labels'
import { AccessLink } from './AccessLink'
import { OnboardingBadge, teachersText } from './labels'
import { SchoolForm } from './SchoolForm'

/** Exportação da lista filtrada: CNPJ em coluna própria (na tela fica sob o nome). */
const CSV: CsvColumn<School>[] = [
  { header: 'Escola', value: (s) => s.name },
  { header: 'CNPJ', value: (s) => formatCNPJ(s.cnpj) },
  { header: 'ID', value: (s) => s.id },
  { header: 'Acesso', value: (s) => s.url ?? '' },
  { header: 'Organização', value: (s) => s.organization_name },
  { header: 'Situação', value: (s) => (s.status === 'suspended' ? 'Suspensa' : 'Ativa') },
  { header: 'Onboarding', value: (s) => ONBOARDING_LABELS[s.onboarding] ?? s.onboarding },
  { header: 'Professores ativos', value: (s) => s.teachers_active },
  { header: 'Limite de professores', value: (s) => (s.teacher_limit ? s.teacher_limit : 'Sem limite') },
  { header: 'Alunos', value: (s) => s.students },
  { header: 'Financeiro', value: (s) => FINANCE_LABELS[s.finance] ?? s.finance },
  { header: 'Cidade', value: (s) => (s.address?.city ? `${s.address.city}/${s.address.uf}` : '') },
]

/** Escolas e unidades (RF-003). */
export function SchoolsPage() {
  const state = useAsync(() => schoolsApi.list(), [])
  const canEdit = useCan('organizacoes.editar')
  const navigate = useNavigate()
  const toast = useToast()
  const [q, setQ] = useState('')
  const [org, setOrg] = useState('')
  const [status, setStatus] = useState('')
  const [onboarding, setOnboarding] = useState('')
  const [finance, setFinance] = useState('')
  const [creating, setCreating] = useState(false)

  const orgOptions = useMemo(() => {
    const seen = new Map<string, string>()
    for (const s of state.data ?? []) if (s.organization_id) seen.set(s.organization_id, s.organization_name || s.organization_id)
    return [...seen].map(([value, label]) => ({ value, label })).sort((a, b) => a.label.localeCompare(b.label, 'pt-BR'))
  }, [state.data])

  const rows = useMemo(
    () =>
      state.data?.filter(
        (s) =>
          (!org || s.organization_id === org) &&
          (!status || s.status === status) &&
          (!onboarding || s.onboarding === onboarding) &&
          (!finance || s.finance === finance) &&
          matches(q, s.name, s.legal_name, s.cnpj, s.id, s.organization_name, s.address?.city),
      ),
    [state.data, q, org, status, onboarding, finance],
  )
  const filtered = !!(q || org || status || onboarding || finance)

  const columns: Column<School>[] = [
    {
      key: 'name', header: 'Escola', primary: true, sort: (s) => s.name.toLowerCase(), csv: (s) => s.name,
      render: (s) => (
        <>
          <span className="cell-title">{s.name}</span>
          <span className="cell-sub">{s.cnpj ? formatCNPJ(s.cnpj) : s.id}</span>
          {s.url && <span className="cell-sub"><AccessLink url={s.url} /></span>}
        </>
      ),
    },
    {
      key: 'org', header: 'Organização', sort: (s) => (s.organization_name || '').toLowerCase(), csv: (s) => s.organization_name,
      render: (s) =>
        s.organization_id ? (
          <Link to={`/organizacoes/${encodeURIComponent(s.organization_id)}`} onClick={(e) => e.stopPropagation()}>
            {s.organization_name || s.organization_id}
          </Link>
        ) : (
          '—'
        ),
    },
    { key: 'status', header: 'Situação', sort: (s) => s.status, csv: (s) => (s.status === 'suspended' ? 'Suspensa' : 'Ativa'), render: (s) => <SchoolStatusBadge status={s.status} /> },
    {
      key: 'onboarding', header: 'Onboarding', sort: (s) => s.onboarding, csv: (s) => ONBOARDING_LABELS[s.onboarding] ?? s.onboarding,
      render: (s) => <OnboardingBadge value={s.onboarding} stalledDays={s.stalled_days} />,
    },
    {
      key: 'teachers', header: 'Professores', align: 'right', sort: (s) => s.teachers_active, csv: (s) => teachersText(s),
      render: (s) => teachersText(s),
    },
    { key: 'students', header: 'Alunos', align: 'right', sort: (s) => s.students, csv: (s) => s.students, render: (s) => formatNumber(s.students), hideOnMobile: true },
    { key: 'finance', header: 'Financeiro', sort: (s) => s.finance, csv: (s) => FINANCE_LABELS[s.finance] ?? s.finance, render: (s) => <FinanceBadge value={s.finance} /> },
  ]

  return (
    <>
      <PageHeader
        title="Escolas e unidades"
        subtitle="Cadastro, organização, pessoas, módulos e pacotes do Letramento de cada escola."
        actions={
          <>
            <Button variant="ghost" disabled={!rows?.length} onClick={() => downloadCSV('escolas', rows ?? [], CSV)}>
              Exportar CSV
            </Button>
            {canEdit && (
              <Button variant="primary" onClick={() => setCreating(true)}>
                Nova escola
              </Button>
            )}
          </>
        }
      />
      <DataTable
        columns={columns}
        rows={rows}
        rowKey={(s) => s.id}
        loading={state.loading}
        error={state.error}
        onRetry={state.reload}
        onRowClick={(s) => navigate(`/escolas/${encodeURIComponent(s.id)}`)}
        caption="Escolas"
        emptyTitle={filtered ? 'Nenhuma escola com esses filtros' : 'Nenhuma escola cadastrada'}
        emptyMessage={filtered ? 'Troque a busca ou limpe os filtros.' : canEdit ? 'Use "Nova escola" para cadastrar a primeira.' : undefined}
        toolbar={
          <>
            <SearchInput value={q} onChange={setQ} placeholder="Nome, CNPJ, cidade ou organização" />
            <SelectFilter label="Organização" value={org} onChange={setOrg} options={orgOptions} allLabel="Todas" />
            <SelectFilter label="Situação" value={status} onChange={setStatus} allLabel="Todas" options={[{ value: 'active', label: 'Ativa' }, { value: 'suspended', label: 'Suspensa' }]} />
            <SelectFilter label="Onboarding" value={onboarding} onChange={setOnboarding} options={Object.entries(ONBOARDING_LABELS).map(([value, label]) => ({ value, label }))} />
            <SelectFilter label="Financeiro" value={finance} onChange={setFinance} options={Object.entries(FINANCE_LABELS).map(([value, label]) => ({ value, label }))} />
          </>
        }
      />
      {creating && (
        <SchoolForm
          onClose={() => setCreating(false)}
          onSave={async (body) => {
            const s = await schoolsApi.create(body)
            toast.success('Escola cadastrada.')
            navigate(`/escolas/${encodeURIComponent(s.id)}`)
          }}
        />
      )}
    </>
  )
}
