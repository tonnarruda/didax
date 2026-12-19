import { useMemo, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { DataTable, FilterBar, PageHeader, SearchInput, SelectFilter, StatusBadge, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { formatCNPJ, formatDate, formatNumber } from '@/utils/format'
import { schoolsApi } from '../services/api'
import type { School } from '../types'
import { FINANCE, SCHOOL_STATUS, lookup } from '../utils/labels'
import { digits } from '../validations/schoolProfile'

/** Busca por nome, razão social ou CNPJ (com ou sem máscara). */
export function matchesSchool(s: School, text: string): boolean {
  const t = text.trim().toLowerCase()
  if (!t) return true
  const d = digits(t)
  return [s.name, s.legal_name].some((v) => (v ?? '').toLowerCase().includes(t)) || (d.length > 0 && (s.cnpj ?? '').includes(d))
}

const columns: Column<School>[] = [
  {
    key: 'name',
    header: 'Escola',
    sortValue: (s) => s.name.toLowerCase(),
    render: (s) => (
      <>
        <Link to={`/escolas/${s.id}`} onClick={(e) => e.stopPropagation()}>
          {s.name}
        </Link>
        <div className="cell-sub">{[s.legal_name, s.address?.city && `${s.address.city}/${s.address.uf}`].filter(Boolean).join(' · ')}</div>
      </>
    ),
  },
  { key: 'cnpj', header: 'CNPJ', render: (s) => formatCNPJ(s.cnpj) },
  {
    key: 'status',
    header: 'Situação',
    sortValue: (s) => s.status,
    render: (s) => {
      const st = lookup(SCHOOL_STATUS, s.status)
      return <StatusBadge tone={st.tone}>{st.label}</StatusBadge>
    },
  },
  {
    key: 'finance',
    header: 'Situação comercial',
    sortValue: (s) => s.finance,
    render: (s) => {
      const f = lookup(FINANCE, s.finance)
      return <StatusBadge tone={f.tone}>{f.label}</StatusBadge>
    },
  },
  { key: 'users', header: 'Usuários', align: 'right', sortValue: (s) => s.users, render: (s) => formatNumber(s.users) },
  { key: 'created', header: 'Cadastro', sortValue: (s) => s.created_at, render: (s) => formatDate(s.created_at) },
]

/** Lista de escolas (§3.2). GET /schools devolve tudo: busca, filtros e paginação são no cliente. */
export function SchoolsListPage() {
  const navigate = useNavigate()
  const { data, error, loading, reload } = useAsync(() => schoolsApi.list(), [])
  const [text, setText] = useState('')
  const [status, setStatus] = useState('')
  const [finance, setFinance] = useState('')

  const rows = useMemo(
    () => data?.filter((s) => matchesSchool(s, text) && (!status || s.status === status) && (!finance || s.finance === finance)),
    [data, text, status, finance],
  )
  const narrowed = Boolean(text.trim() || status || finance)

  return (
    <>
      <PageHeader
        title="Escolas"
        subtitle={data ? `${formatNumber(data.length)} escola(s) cadastrada(s)` : 'Organizações que usam o DIDAX'}
        actions={
          <Link to="/escolas/nova" className="btn btn--primary">
            Nova escola
          </Link>
        }
      />
      <FilterBar>
        <SearchInput value={text} onChange={setText} placeholder="Nome, razão social ou CNPJ" label="Buscar escola" />
        <SelectFilter
          label="Situação"
          value={status}
          onChange={setStatus}
          allLabel="Todas"
          options={Object.entries(SCHOOL_STATUS).map(([value, s]) => ({ value, label: s.label }))}
        />
        <SelectFilter
          label="Situação comercial"
          value={finance}
          onChange={setFinance}
          allLabel="Todas"
          options={Object.entries(FINANCE).map(([value, f]) => ({ value, label: f.label }))}
        />
      </FilterBar>
      <DataTable
        columns={columns}
        rows={rows}
        rowKey={(s) => s.id}
        loading={loading}
        error={error}
        onRetry={reload}
        onRowClick={(s) => navigate(`/escolas/${s.id}`)}
        empty={narrowed ? 'Nenhuma escola com esses filtros.' : 'Nenhuma escola cadastrada. Use “Nova escola”.'}
      />
    </>
  )
}
