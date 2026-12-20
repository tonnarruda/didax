import { useMemo, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { DataTable, EmptyState, FilterBar, SearchInput, SelectFilter, StatusBadge, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { formatCents, formatDate } from '@/utils/format'
import { commercialApi } from '../services/api'
import type { Proposal } from '../types'
import { PROPOSAL_STATUS, planLabel, plural, proposalNumber, shownProposalStatus } from '../utils/labels'

/** Propostas comerciais (GET /proposals). Totais vêm calculados da API. */
export function ProposalsList() {
  const navigate = useNavigate()
  const { data, error, loading, reload } = useAsync(() => commercialApi.proposals(), [])
  const [q, setQ] = useState('')
  const [status, setStatus] = useState('')

  const rows = useMemo(() => {
    const text = q.trim().toLowerCase()
    return (data ?? []).filter((p) => {
      if (status && shownProposalStatus(p) !== status) return false
      if (!text) return true
      return [proposalNumber(p.number), p.customer.name, p.customer.city].some((v) => String(v ?? '').toLowerCase().includes(text))
    })
  }, [data, q, status])

  const to = (p: Proposal) => `/comercial/planos/propostas/${encodeURIComponent(p.id)}`
  const columns: Column<Proposal>[] = [
    {
      key: 'school',
      header: 'Escola',
      sortValue: (p) => p.customer.name,
      render: (p) => (
        <>
          <Link to={to(p)} onClick={(e) => e.stopPropagation()}>
            {p.customer.name || '(sem nome)'}
          </Link>
          <span className="cell-sub">
            Nº {proposalNumber(p.number)}
            {p.customer.city ? ` · ${p.customer.city}/${p.customer.uf}` : ''}
            {p.direct ? ' · cadastro direto' : ''}
          </span>
        </>
      ),
    },
    {
      key: 'plan',
      header: 'Plano',
      render: (p) => (
        <>
          {planLabel(p.terms)}
          <span className="cell-sub">
            {plural(p.terms.teachers, 'professor', 'professores')}
            {p.terms.mode === 'valor_fechado' ? ' · valor fechado' : ''}
          </span>
        </>
      ),
    },
    {
      key: 'value',
      header: 'Valor',
      align: 'right',
      sortValue: (p) => p.totals.annual_cents || p.totals.monthly_cents,
      render: (p) => (
        <span className="num">
          {formatCents(p.totals.annual_cents || p.totals.monthly_cents)}
          <span className="cell-sub">
            {p.totals.annual_cents ? 'por ano' : 'por mês'} · {plural(p.terms.months, 'mês', 'meses')} · total {formatCents(p.totals.total_cents)}
          </span>
        </span>
      ),
    },
    {
      key: 'status',
      header: 'Situação',
      sortValue: (p) => shownProposalStatus(p),
      render: (p) => {
        const st = PROPOSAL_STATUS[shownProposalStatus(p)]
        return <StatusBadge tone={st.tone}>{st.label}</StatusBadge>
      },
    },
    {
      key: 'valid',
      header: 'Validade',
      sortValue: (p) => p.terms.valid_until,
      render: (p) => (
        <>
          {formatDate(p.terms.valid_until)}
          <span className="cell-sub">Atualizada em {formatDate(p.updated_at)}</span>
        </>
      ),
    },
  ]

  return (
    <>
      <FilterBar>
        <SearchInput value={q} onChange={setQ} placeholder="Número, escola ou cidade" label="Buscar proposta" />
        <SelectFilter
          label="Situação"
          value={status}
          onChange={setStatus}
          allLabel="Todas"
          options={Object.entries(PROPOSAL_STATUS).map(([value, s]) => ({ value, label: s.label }))}
        />
      </FilterBar>
      <DataTable
        columns={columns}
        rows={data ? rows : undefined}
        rowKey={(p) => p.id}
        loading={loading}
        error={error}
        onRetry={reload}
        onRowClick={(p) => navigate(to(p))}
        empty={
          q || status ? (
            <EmptyState title="Nenhuma proposta com esses filtros" />
          ) : (
            <EmptyState title="Nenhuma proposta ainda" message="Crie a primeira em “Nova proposta”." />
          )
        }
      />
    </>
  )
}
