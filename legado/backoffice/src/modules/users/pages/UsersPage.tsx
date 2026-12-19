import { useCallback, useState } from 'react'
import { Link } from 'react-router-dom'
import { DataTable, FilterBar, PageHeader, SearchInput, SelectFilter, StatusBadge, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { formatDate, formatDateTime, formatNumber } from '@/utils/format'
import { UserDetail } from '../components/UserDetail'
import { usersApi } from '../services/api'
import type { UserItem } from '../types'
import { ROLE_LABEL, USER_STATUS, statusOf } from '../utils/labels'

const PAGE_SIZE = 25

const columns: Column<UserItem>[] = [
  {
    key: 'name',
    header: 'Nome',
    render: (u) => (
      <>
        {u.name}
        <div className="cell-sub">{u.email || u.username}</div>
      </>
    ),
  },
  { key: 'role', header: 'Tipo', render: (u) => ROLE_LABEL[u.role] ?? u.role },
  {
    key: 'school',
    header: 'Escola',
    render: (u) =>
      u.school_id ? (
        <Link to={`/escolas/${u.school_id}`} onClick={(e) => e.stopPropagation()}>
          {u.school_name || u.school_id}
        </Link>
      ) : (
        '—'
      ),
  },
  {
    key: 'status',
    header: 'Situação',
    render: (u) => {
      const st = statusOf(u.status)
      return <StatusBadge tone={st.tone}>{st.label}</StatusBadge>
    },
  },
  { key: 'created', header: 'Cadastro', render: (u) => formatDate(u.created_at) },
  { key: 'last', header: 'Último acesso', render: (u) => (u.last_login_at ? formatDateTime(u.last_login_at) : <span className="muted">Nunca</span>) },
]

/** Usuários (§3.3): busca global paginada no servidor, por nome, e-mail ou escola. */
export function UsersPage() {
  const [q, setQ] = useState('')
  const [schoolId, setSchoolId] = useState('')
  const [role, setRole] = useState('')
  const [status, setStatus] = useState('')
  const [page, setPage] = useState(1)
  const [selected, setSelected] = useState<UserItem | null>(null)

  const schools = useAsync(() => usersApi.schools(), [])
  const result = useAsync(
    () => usersApi.search({ q, school_id: schoolId, role, status, page, page_size: PAGE_SIZE }),
    [q, schoolId, role, status, page],
  )

  // Filtro novo volta para a página 1.
  const filter = useCallback(
    (set: (v: string) => void) => (v: string) => {
      set(v)
      setPage(1)
    },
    [],
  )
  const onSearch = useCallback((v: string) => {
    setQ(v)
    setPage(1)
  }, [])

  const narrowed = Boolean(q || schoolId || role || status)
  return (
    <>
      <PageHeader
        title="Usuários"
        subtitle={result.data ? `${formatNumber(result.data.total)} usuário(s) encontrado(s)` : 'Pessoas cadastradas nas escolas'}
      />
      <FilterBar>
        <SearchInput value={q} onChange={onSearch} placeholder="Nome, e-mail ou usuário" label="Buscar usuário" />
        <SelectFilter label="Tipo" value={role} onChange={filter(setRole)} options={Object.entries(ROLE_LABEL).map(([value, label]) => ({ value, label }))} />
        <SelectFilter label="Situação" value={status} onChange={filter(setStatus)} options={Object.entries(USER_STATUS).map(([value, s]) => ({ value, label: s.label }))} />
        <SelectFilter
          label="Escola"
          value={schoolId}
          onChange={filter(setSchoolId)}
          allLabel={schools.error ? 'Todas (lista indisponível)' : 'Todas'}
          options={(schools.data ?? []).map((s) => ({ value: s.id, label: s.name }))}
        />
      </FilterBar>
      {selected && (
        <UserDetail
          user={selected}
          onClose={() => setSelected(null)}
          onChanged={(u) => {
            setSelected(u)
            if (result.data) result.setData({ ...result.data, items: result.data.items.map((x) => (x.id === u.id ? u : x)) })
          }}
        />
      )}
      <DataTable
        columns={columns}
        rows={result.data?.items}
        rowKey={(u) => u.id}
        loading={result.loading}
        error={result.error}
        onRetry={result.reload}
        onRowClick={setSelected}
        empty={narrowed ? 'Nenhum usuário com esses filtros.' : 'Nenhum usuário cadastrado.'}
        serverPage={{ page, pageSize: result.data?.page_size ?? PAGE_SIZE, total: result.data?.total ?? 0, onChange: setPage }}
      />
    </>
  )
}
