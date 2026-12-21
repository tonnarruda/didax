import { useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { schoolsApi } from '@/api/schools'
import { usersApi, type UserItem } from '@/api/users'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { errorMessage } from '@/services/errors'
import { Button, DataTable, PageHeader, SearchInput, SelectFilter, downloadCSV, useToast, type Column, type CsvColumn } from '@/ui'
import { formatDate, formatDateTime, formatNumber } from '@/utils/format'
import { ROLE_LABELS, roleLabel, USER_STATUS_LABELS, UserStatusBadge, userStatusLabel } from './labels'
import { UserActions } from './UserActions'

const PAGE_SIZE = 50

/** Espera o operador parar de digitar antes de buscar no servidor. */
function useDebounced<T>(value: T, ms = 300): T {
  const [v, setV] = useState(value)
  useEffect(() => {
    const t = setTimeout(() => setV(value), ms)
    return () => clearTimeout(t)
  }, [value, ms])
  return v
}

const CSV: CsvColumn<UserItem>[] = [
  { header: 'Nome', value: (u) => u.name },
  { header: 'E-mail', value: (u) => u.email || u.username },
  { header: 'Perfil', value: (u) => roleLabel(u.role) },
  { header: 'Escola', value: (u) => u.school_name },
  { header: 'Situação', value: (u) => userStatusLabel(u.status) },
  { header: 'Cadastrado em', value: (u) => u.created_at },
  { header: 'Último acesso', value: (u) => u.last_login_at ?? '' },
]

/** Busca global de usuários das escolas (RF-004). Paginada no servidor. */
export function UsersPage() {
  const canEdit = useCan('usuarios.editar')
  const toast = useToast()
  const [q, setQ] = useState('')
  const [school, setSchool] = useState('')
  const [role, setRole] = useState('')
  const [status, setStatus] = useState('')
  const [page, setPage] = useState(1)
  const [exporting, setExporting] = useState(false)
  const query = useDebounced(q.trim())

  useEffect(() => setPage(1), [query, school, role, status])

  const schools = useAsync(() => schoolsApi.list(), [])
  const state = useAsync(() => usersApi.search({ q: query, school_id: school, role, status, page, page_size: PAGE_SIZE }), [query, school, role, status, page])

  const total = state.data?.total ?? 0
  const last = Math.max(1, Math.ceil(total / PAGE_SIZE))
  const filtered = !!(query || school || role || status)

  const schoolOptions = useMemo(
    () => (schools.data ?? []).map((s) => ({ value: s.id, label: s.name })).sort((a, b) => a.label.localeCompare(b.label, 'pt-BR')),
    [schools.data],
  )

  function patchStatus(id: string, st: string) {
    if (!state.data) return
    state.setData({ ...state.data, items: state.data.items.map((u) => (u.id === id ? { ...u, status: st } : u)) })
  }

  async function exportAll() {
    setExporting(true)
    try {
      const all = await usersApi.searchAll({ q: query, school_id: school, role, status })
      downloadCSV('usuarios', all, CSV)
    } catch (e) {
      toast.error(errorMessage(e))
    } finally {
      setExporting(false)
    }
  }

  const columns: Column<UserItem>[] = [
    {
      key: 'name', header: 'Nome', primary: true,
      render: (u) => (
        <>
          <span className="cell-title">{u.name || '—'}</span>
          <span className="cell-sub">{u.email || u.username || '—'}</span>
        </>
      ),
    },
    { key: 'role', header: 'Perfil', render: (u) => roleLabel(u.role) },
    {
      key: 'school', header: 'Escola',
      render: (u) => (u.school_id ? <Link to={`/escolas/${encodeURIComponent(u.school_id)}`}>{u.school_name || u.school_id}</Link> : '—'),
    },
    { key: 'status', header: 'Situação', render: (u) => <UserStatusBadge status={u.status} /> },
    { key: 'created', header: 'Cadastrado em', hideOnMobile: true, render: (u) => formatDate(u.created_at) },
    { key: 'last', header: 'Último acesso', hideOnMobile: true, render: (u) => (u.last_login_at ? formatDateTime(u.last_login_at) : 'Nunca entrou') },
  ]
  if (canEdit) {
    columns.push({ key: 'actions', header: 'Ações', render: (u) => <UserActions user={u} onChanged={(st) => patchStatus(u.id, st)} /> })
  }

  return (
    <>
      <PageHeader
        title="Usuários"
        subtitle="Pessoas de todas as escolas: busca por nome ou e-mail. Senhas nunca aparecem aqui; o acesso é recuperado por link."
        actions={
          <Button variant="ghost" busy={exporting} disabled={!total} onClick={() => void exportAll()}>
            Exportar CSV
          </Button>
        }
      />
      <DataTable
        columns={columns}
        rows={state.data?.items}
        rowKey={(u) => u.id}
        loading={state.loading}
        error={state.error}
        onRetry={state.reload}
        pageSize={PAGE_SIZE}
        caption="Usuários das escolas"
        emptyTitle={filtered ? 'Nenhum usuário com esses filtros' : 'Nenhum usuário cadastrado'}
        emptyMessage={filtered ? 'Troque a busca ou limpe os filtros.' : undefined}
        toolbar={
          <>
            <SearchInput value={q} onChange={setQ} placeholder="Nome ou e-mail" label="Buscar por nome ou e-mail" />
            <SelectFilter label="Escola" value={school} onChange={setSchool} options={schoolOptions} allLabel="Todas" />
            <SelectFilter label="Perfil" value={role} onChange={setRole} options={Object.entries(ROLE_LABELS).map(([value, label]) => ({ value, label }))} />
            <SelectFilter label="Situação" value={status} onChange={setStatus} options={Object.entries(USER_STATUS_LABELS).map(([value, label]) => ({ value, label }))} />
          </>
        }
      />
      {total > 0 && (
        <nav className="pager" aria-label="Paginação dos usuários">
          <span className="pager__info">
            {formatNumber((page - 1) * PAGE_SIZE + 1)}–{formatNumber(Math.min(page * PAGE_SIZE, total))} de {formatNumber(total)}
          </span>
          <Button size="sm" variant="ghost" disabled={page <= 1 || state.loading} onClick={() => setPage(page - 1)}>
            Anterior
          </Button>
          <Button size="sm" variant="ghost" disabled={page >= last || state.loading} onClick={() => setPage(page + 1)}>
            Próxima
          </Button>
        </nav>
      )}
    </>
  )
}
