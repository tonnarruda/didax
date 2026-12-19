import { useMemo } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { Button, DataTable, FilterBar, PageHeader, SearchInput, SelectFilter, StatusBadge, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { formatDateTime } from '@/utils/format'
import { useOperators } from '../hooks/useOperators'
import { administrationApi } from '../services/api'
import { auditCsv, downloadText } from '../services/csv'
import { ACTION_LABELS, actionLabel, RESULT_LABELS, type AuditEntry } from '../types'

const ACTION_OPTIONS = Object.keys(ACTION_LABELS)
  .map((value) => ({ value, label: ACTION_LABELS[value] }))
  .sort((a, b) => a.label.localeCompare(b.label, 'pt-BR'))

type AuditRow = AuditEntry & { key: string }

const RESULT_OPTIONS = [
  { value: 'sucesso', label: 'Sucesso' },
  { value: 'negado', label: 'Negado' },
]

const LIMIT_OPTIONS = [
  { value: '200', label: 'Últimos 200' },
  { value: '500', label: 'Últimos 500' },
]

/**
 * Auditoria (§3.7): quem fez o quê, em qual recurso, quando, com que valores,
 * com que resultado e de onde. Administrador, ação e escola filtram no
 * servidor; resultado e busca, no cliente. Os filtros ficam na URL para o link
 * "Atividades" da tela de administradores.
 */
export function AuditPage() {
  const [params, setParams] = useSearchParams()
  const operatorId = params.get('operator_id') ?? ''
  const action = params.get('action') ?? ''
  const schoolId = params.get('school_id') ?? ''
  const result = params.get('result') ?? ''
  const limit = params.get('limit') ?? '200'
  const q = params.get('q') ?? ''

  function setParam(key: string, value: string) {
    setParams(
      (p) => {
        const next = new URLSearchParams(p)
        if (value) next.set(key, value)
        else next.delete(key)
        return next
      },
      { replace: true },
    )
  }

  const operators = useOperators()
  const audit = useAsync(
    () => administrationApi.listAudit({ operator_id: operatorId, action, school_id: schoolId.trim(), limit: Number(limit) }),
    [operatorId, action, schoolId, limit],
  )

  const operatorOptions = useMemo(() => {
    const opts = (operators.data ?? []).map((o) => ({ value: o.id, label: `${o.name} (${o.email})` }))
    if (operatorId && !opts.some((o) => o.value === operatorId)) opts.unshift({ value: operatorId, label: operatorId })
    return opts
  }, [operators.data, operatorId])

  const rows = useMemo(() => {
    const t = q.trim().toLowerCase()
    return (audit.data ?? []).map((a, i) => ({ ...a, key: `${i}|${a.at}` })).filter((a) => {
      if (result && a.result !== result) return false
      if (!t) return true
      return [a.operator_email, a.target, a.detail, a.school_id, a.origin, actionLabel(a.action)].some((v) => (v ?? '').toLowerCase().includes(t))
    })
  }, [audit.data, result, q])

  const columns: Column<AuditRow>[] = [
    { key: 'at', header: 'Data e hora', sortValue: (a) => a.at, render: (a) => <span style={{ whiteSpace: 'nowrap' }}>{formatDateTime(a.at)}</span> },
    { key: 'who', header: 'Administrador', sortValue: (a) => a.operator_email, render: (a) => a.operator_email || '—' },
    {
      key: 'action',
      header: 'Ação',
      sortValue: (a) => actionLabel(a.action),
      render: (a) => (
        <>
          {actionLabel(a.action)}
          <span className="cell-sub">{a.action}</span>
        </>
      ),
    },
    {
      key: 'target',
      header: 'Recurso afetado',
      render: (a) =>
        a.target || a.school_id ? (
          <>
            {a.target || '—'}
            {a.school_id && (
              <span className="cell-sub">
                Escola <Link to={`/escolas/${encodeURIComponent(a.school_id)}`}>{a.school_id}</Link>
              </span>
            )}
          </>
        ) : (
          '—'
        ),
    },
    { key: 'detail', header: 'Detalhe', render: (a) => a.detail || <span className="muted">—</span> },
    {
      key: 'result',
      header: 'Resultado',
      sortValue: (a) => a.result,
      render: (a) =>
        a.result === 'negado' ? (
          <StatusBadge tone="danger">
            <strong>{RESULT_LABELS.negado}</strong>
          </StatusBadge>
        ) : (
          <StatusBadge tone="ok">{RESULT_LABELS[a.result] ?? a.result}</StatusBadge>
        ),
    },
    { key: 'origin', header: 'Origem', render: (a) => a.origin || <span className="muted">Não informada</span> },
  ]

  const denied = rows.filter((a) => a.result === 'negado').length

  return (
    <>
      <PageHeader title="Auditoria" subtitle="Operações administrativas e tentativas de acesso sem permissão. Senhas e tokens nunca são registrados." />
      <FilterBar
        actions={
          <Button onClick={() => downloadText(auditCsv(rows), `auditoria-${new Date().toISOString().slice(0, 10)}.csv`)} disabled={!rows.length}>
            Exportar CSV
          </Button>
        }
      >
        <SelectFilter label="Administrador" value={operatorId} onChange={(v) => setParam('operator_id', v)} options={operatorOptions} />
        <SelectFilter label="Ação" value={action} onChange={(v) => setParam('action', v)} options={ACTION_OPTIONS} allLabel="Todas" />
        <label className="filter">
          <span className="filter__label">Escola (ID)</span>
          <SearchInput value={schoolId} onChange={(v) => setParam('school_id', v.trim())} placeholder="sch_…" label="Filtrar por escola" />
        </label>
        <SelectFilter label="Resultado" value={result} onChange={(v) => setParam('result', v)} options={RESULT_OPTIONS} />
        <label className="filter">
          <span className="filter__label">Quantidade</span>
          <select className="input" value={limit} onChange={(e) => setParam('limit', e.target.value === '200' ? '' : e.target.value)}>
            {LIMIT_OPTIONS.map((o) => (
              <option key={o.value} value={o.value}>
                {o.label}
              </option>
            ))}
          </select>
        </label>
        <label className="filter">
          <span className="filter__label">Buscar</span>
          <SearchInput value={q} onChange={(v) => setParam('q', v)} placeholder="Detalhe, recurso, origem…" label="Buscar na auditoria" />
        </label>
      </FilterBar>
      {audit.data && (
        <p className="muted" aria-live="polite">
          {rows.length} registro(s){denied > 0 && <> · <strong style={{ color: 'var(--status-danger-fg)' }}>{denied} negado(s)</strong></>}
        </p>
      )}
      <DataTable
        columns={columns}
        rows={audit.data ? rows : undefined}
        rowKey={(a) => a.key}
        loading={audit.loading}
        error={audit.error}
        onRetry={audit.reload}
        empty="Nenhum registro com estes filtros."
        pageSize={50}
      />
    </>
  )
}
