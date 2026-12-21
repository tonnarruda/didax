import { useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { organizationsApi, ORG_STATUS_LABELS, type Organization, type OrgStatus } from '@/api/organizations'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { Button, DataTable, matches, PageHeader, SearchInput, SelectFilter, useToast, type Column } from '@/ui'
import { formatCents, formatCNPJ, formatDate, formatNumber } from '@/utils/format'
import { FinanceBadge, OrgStatusBadge } from '../shared/labels'
import { OrgForm } from './OrgForm'

/** Lista de organizações (RF-002). */
export function OrganizationsPage() {
  const state = useAsync(() => organizationsApi.list().then((r) => r.items), [])
  const canEdit = useCan('organizacoes.editar')
  const navigate = useNavigate()
  const toast = useToast()
  const [q, setQ] = useState('')
  const [status, setStatus] = useState('')
  const [creating, setCreating] = useState(false)

  const rows = useMemo(
    () => state.data?.filter((o) => (!status || o.status === status) && matches(q, o.name, o.legal_name, o.cnpj, ...o.schools.map((s) => s.name))),
    [state.data, q, status],
  )

  const columns: Column<Organization>[] = [
    {
      key: 'name', header: 'Organização', primary: true, sort: (o) => o.name.toLowerCase(), csv: (o) => o.name,
      render: (o) => (
        <>
          <span className="cell-title">{o.name}</span>
          <span className="cell-sub">{o.cnpj ? formatCNPJ(o.cnpj) : o.legal_name || '—'}</span>
        </>
      ),
    },
    { key: 'status', header: 'Status', sort: (o) => o.status, csv: (o) => ORG_STATUS_LABELS[o.status], render: (o) => <OrgStatusBadge status={o.status} /> },
    { key: 'schools', header: 'Escolas', align: 'right', sort: (o) => o.schools.length, csv: (o) => o.schools.length, render: (o) => formatNumber(o.schools.length) },
    { key: 'students', header: 'Alunos', align: 'right', sort: (o) => o.students, csv: (o) => o.students, render: (o) => formatNumber(o.students), hideOnMobile: true },
    { key: 'teachers', header: 'Professores', align: 'right', sort: (o) => o.teachers, csv: (o) => o.teachers, render: (o) => formatNumber(o.teachers), hideOnMobile: true },
    { key: 'mrr', header: 'Mensalidade', align: 'right', sort: (o) => o.monthly_cents, csv: (o) => (o.monthly_cents / 100).toFixed(2), render: (o) => formatCents(o.monthly_cents) },
    { key: 'finance', header: 'Financeiro', sort: (o) => o.finance, csv: (o) => o.finance, render: (o) => <FinanceBadge value={o.finance} /> },
    { key: 'ends', header: 'Contrato até', sort: (o) => o.contract_ends_on || '9', csv: (o) => o.contract_ends_on, render: (o) => formatDate(o.contract_ends_on), hideOnMobile: true },
  ]

  return (
    <>
      <PageHeader
        title="Organizações"
        subtitle="Clientes institucionais e as escolas de cada um."
        actions={
          canEdit && (
            <Button variant="primary" onClick={() => setCreating(true)}>
              Nova organização
            </Button>
          )
        }
      />
      <DataTable
        columns={columns}
        rows={rows}
        rowKey={(o) => o.id}
        loading={state.loading}
        error={state.error}
        onRetry={state.reload}
        onRowClick={(o) => navigate(`/organizacoes/${o.id}`)}
        exportName="organizacoes"
        emptyTitle={q || status ? 'Nenhuma organização com esses filtros' : 'Nenhuma organização cadastrada'}
        toolbar={
          <>
            <SearchInput value={q} onChange={setQ} placeholder="Nome, CNPJ ou escola" />
            <SelectFilter label="Status" value={status} onChange={setStatus} options={(Object.keys(ORG_STATUS_LABELS) as OrgStatus[]).map((s) => ({ value: s, label: ORG_STATUS_LABELS[s] }))} />
          </>
        }
      />
      {creating && (
        <OrgForm
          creating
          onClose={() => setCreating(false)}
          onSave={async (p, st) => {
            const o = await organizationsApi.create({ ...p, status: st })
            toast.success('Organização cadastrada.')
            navigate(`/organizacoes/${o.id}`)
          }}
        />
      )}
    </>
  )
}
