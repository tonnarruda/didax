import { useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { supportApi, TICKET_PRIORITY_LABELS, TICKET_STATUS_LABELS, type Ticket } from '@/api/support'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { Button, DataTable, matches, PageHeader, SearchInput, SelectFilter, useToast, type Column } from '@/ui'
import { formatDateTime } from '@/utils/format'
import { useDirectory } from './directory'
import { TicketForm } from './TicketForm'
import { categoryLabel, PRIORITY_ORDER, STATUS_ORDER, TicketPriorityBadge, TicketStatusBadge } from './ticketLabels'

const PRIORITY_RANK: Record<string, number> = { low: 0, medium: 1, high: 2, critical: 3 }

/** Chamados de suporte (RF-009). */
export function SupportPage() {
  const state = useAsync(() => supportApi.list(), [])
  const canEdit = useCan('suporte.editar')
  const dir = useDirectory()
  const navigate = useNavigate()
  const toast = useToast()
  const [q, setQ] = useState('')
  const [status, setStatus] = useState('')
  const [priority, setPriority] = useState('')
  const [category, setCategory] = useState('')
  const [org, setOrg] = useState('')
  const [school, setSchool] = useState('')
  const [creating, setCreating] = useState(false)

  const categories = state.data?.categories ?? []
  const rows = useMemo(
    () =>
      state.data?.items.filter(
        (t) =>
          (!status || t.status === status) &&
          (!priority || t.priority === priority) &&
          (!category || t.category === category) &&
          (!org || t.organization_id === org) &&
          (!school || t.school_id === school) &&
          matches(q, String(t.number), t.title, t.description, t.assignee, t.user_name, dir.schoolName(t.school_id), dir.orgName(t.organization_id)),
      ),
    [state.data, status, priority, category, org, school, q, dir],
  )
  const filtered = !!(q || status || priority || category || org || school)

  const columns: Column<Ticket>[] = [
    { key: 'number', header: 'Nº', sort: (t) => t.number, csv: (t) => t.number, render: (t) => <span className="mono">#{t.number}</span> },
    {
      key: 'title', header: 'Título', primary: true, sort: (t) => t.title.toLowerCase(), csv: (t) => t.title,
      render: (t) => (
        <>
          <span className="cell-title">{t.title}</span>
          {t.user_name && <span className="cell-sub">{t.user_name}</span>}
        </>
      ),
    },
    {
      key: 'where', header: 'Escola / organização', sort: (t) => dir.schoolName(t.school_id) || dir.orgName(t.organization_id), csv: (t) => [dir.schoolName(t.school_id), dir.orgName(t.organization_id)].filter(Boolean).join(' / '),
      render: (t) => (
        <>
          <span className="cell-title">{dir.schoolName(t.school_id) || '—'}</span>
          <span className="cell-sub">{dir.orgName(t.organization_id) || 'Sem organização'}</span>
        </>
      ),
    },
    { key: 'category', header: 'Categoria', hideOnMobile: true, sort: (t) => categoryLabel(t.category), csv: (t) => categoryLabel(t.category), render: (t) => categoryLabel(t.category) },
    { key: 'priority', header: 'Prioridade', sort: (t) => PRIORITY_RANK[t.priority] ?? 0, csv: (t) => TICKET_PRIORITY_LABELS[t.priority] ?? t.priority, render: (t) => <TicketPriorityBadge priority={t.priority} /> },
    { key: 'status', header: 'Status', sort: (t) => STATUS_ORDER.indexOf(t.status), csv: (t) => TICKET_STATUS_LABELS[t.status] ?? t.status, render: (t) => <TicketStatusBadge status={t.status} /> },
    { key: 'assignee', header: 'Responsável', hideOnMobile: true, sort: (t) => t.assignee, csv: (t) => t.assignee, render: (t) => t.assignee || <span className="muted">Sem responsável</span> },
    { key: 'opened', header: 'Aberto em', sort: (t) => t.opened_at, csv: (t) => formatDateTime(t.opened_at), render: (t) => formatDateTime(t.opened_at) },
  ]

  return (
    <>
      <PageHeader
        title="Suporte"
        subtitle="Chamados das escolas: prioridade, responsável, observações internas e histórico."
        actions={
          canEdit && (
            <Button variant="primary" onClick={() => setCreating(true)}>
              Novo chamado
            </Button>
          )
        }
      />
      <DataTable
        columns={columns}
        rows={rows}
        rowKey={(t) => t.id}
        loading={state.loading}
        error={state.error}
        onRetry={state.reload}
        onRowClick={(t) => navigate(`/suporte/${t.id}`)}
        exportName="chamados"
        emptyTitle={filtered ? 'Nenhum chamado com esses filtros' : 'Nenhum chamado aberto'}
        toolbar={
          <>
            <SearchInput value={q} onChange={setQ} placeholder="Nº, título, usuário, responsável" />
            <SelectFilter label="Status" value={status} onChange={setStatus} options={STATUS_ORDER.map((s) => ({ value: s, label: TICKET_STATUS_LABELS[s] }))} />
            <SelectFilter label="Prioridade" value={priority} onChange={setPriority} allLabel="Todas" options={PRIORITY_ORDER.map((p) => ({ value: p, label: TICKET_PRIORITY_LABELS[p] }))} />
            <SelectFilter label="Categoria" value={category} onChange={setCategory} allLabel="Todas" options={categories.map((c) => ({ value: c, label: categoryLabel(c) }))} />
            {dir.orgs.length > 0 && (
              <SelectFilter
                label="Organização"
                value={org}
                onChange={(v) => {
                  setOrg(v)
                  setSchool('')
                }}
                allLabel="Todas"
                options={dir.orgs.map((o) => ({ value: o.id, label: o.name }))}
              />
            )}
            {dir.schools.length > 0 && (
              <SelectFilter
                label="Escola"
                value={school}
                onChange={setSchool}
                allLabel="Todas"
                options={dir.schools.filter((s) => !org || s.organization_id === org).map((s) => ({ value: s.id, label: s.name }))}
              />
            )}
          </>
        }
      />
      {creating && (
        <TicketForm
          categories={categories}
          dir={dir}
          onClose={() => setCreating(false)}
          onSave={async (input) => {
            const t = await supportApi.create(input)
            toast.success(`Chamado nº ${t.number} aberto.`)
            navigate(`/suporte/${t.id}`)
          }}
        />
      )}
    </>
  )
}
