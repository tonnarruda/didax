import { useEffect, useMemo, useState } from 'react'
import { auditApi, AUDIT_RESOURCES, type AuditItem } from '@/api/audit'
import { useAsync } from '@/hooks/useAsync'
import { Badge, DataTable, DateFilter, matches, SelectFilter, type Column } from '@/ui'
import { formatDateTime } from '@/utils/format'
import { actionLabel, RESULT_LABELS } from '../shared/auditActions'

const LIMIT = 500

type Row = AuditItem & { _k: number }

/** Texto digitado vira filtro só depois de uma pausa (não chama a API a cada tecla). */
function useDebounced(value: string, ms = 400): string {
  const [v, setV] = useState(value)
  useEffect(() => {
    const t = setTimeout(() => setV(value), ms)
    return () => clearTimeout(t)
  }, [value, ms])
  return v
}

/** Trilha de auditoria (RF-011): só leitura, filtros e exportação. */
export function AuditLogTab() {
  const [resource, setResource] = useState('')
  const [from, setFrom] = useState('')
  const [to, setTo] = useState('')
  const [targetText, setTargetText] = useState('')
  const [operatorText, setOperatorText] = useState('')
  const [result, setResult] = useState('')
  const target = useDebounced(targetText.trim())
  const invalidRange = !!(from && to && from > to)

  const state = useAsync(
    () => (invalidRange ? Promise.resolve([] as Row[]) : auditApi.list({ resource, from, to, target, limit: LIMIT }).then((r) => (r.items ?? []).map((a, i) => ({ ...a, _k: i })))),
    [resource, from, to, target, invalidRange],
  )

  const rows = useMemo(
    () => state.data?.filter((a) => (!result || a.result === result) && matches(operatorText, a.operator_email)),
    [state.data, result, operatorText],
  )

  const columns: Column<Row>[] = [
    { key: 'at', header: 'Data e hora', sort: (a) => a.at, csv: (a) => formatDateTime(a.at), render: (a) => <span className="nowrap">{formatDateTime(a.at)}</span> },
    { key: 'operator', header: 'Operador', sort: (a) => a.operator_email, csv: (a) => a.operator_email || 'sistema', render: (a) => a.operator_email || <span className="muted">sistema</span> },
    {
      key: 'action', header: 'Ação', primary: true, sort: (a) => actionLabel(a.action), csv: (a) => `${actionLabel(a.action)} (${a.action})`,
      render: (a) => (
        <>
          <span className="cell-title">{actionLabel(a.action)}</span>
          <span className="cell-sub mono">{a.action}</span>
        </>
      ),
    },
    {
      key: 'target', header: 'Recurso afetado', sort: (a) => a.target ?? '', csv: (a) => [a.target, a.school_id].filter(Boolean).join(' · '),
      render: (a) => (
        <>
          <span className="cell-title">{a.target || '—'}</span>
          {a.school_id && <span className="cell-sub mono">{a.school_id}</span>}
        </>
      ),
    },
    { key: 'detail', header: 'Detalhe (antes → depois)', csv: (a) => a.detail, render: (a) => (a.detail ? <span className="pre audit-detail">{a.detail}</span> : <span className="muted">—</span>) },
    { key: 'origin', header: 'Origem (IP)', hideOnMobile: true, csv: (a) => a.origin, render: (a) => <span className="mono">{a.origin || '—'}</span> },
    {
      key: 'result', header: 'Resultado', sort: (a) => a.result, csv: (a) => RESULT_LABELS[a.result] ?? a.result,
      render: (a) => (a.result === 'negado' ? <Badge tone="danger">Negado</Badge> : <Badge tone="ok">{RESULT_LABELS[a.result] ?? a.result}</Badge>),
    },
  ]

  return (
    <div className="stack">
      <p className="muted small">Registro somente de leitura: ninguém altera nem apaga eventos. Mostra os {LIMIT} mais recentes que atendem aos filtros.</p>
      {invalidRange && (
        <p className="notice notice--warn" role="alert">
          A data inicial é depois da final.
        </p>
      )}
      <DataTable
        columns={columns}
        rows={rows}
        rowKey={(a) => String(a._k)}
        loading={state.loading}
        error={state.error}
        onRetry={state.reload}
        exportName="auditoria"
        emptyTitle="Nenhum evento com esses filtros"
        toolbar={
          <>
            <SelectFilter label="Recurso" value={resource} onChange={setResource} options={AUDIT_RESOURCES} />
            <DateFilter label="De" value={from} onChange={setFrom} />
            <DateFilter label="Até" value={to} onChange={setTo} />
            <label className="filter">
              <span className="filter__label">Alvo</span>
              <input className="input" value={targetText} onChange={(e) => setTargetText(e.target.value)} placeholder="E-mail, id, chave" />
            </label>
            <label className="filter">
              <span className="filter__label">Operador</span>
              <input className="input" value={operatorText} onChange={(e) => setOperatorText(e.target.value)} placeholder="E-mail do operador" />
            </label>
            <SelectFilter label="Resultado" value={result} onChange={setResult} options={Object.entries(RESULT_LABELS).map(([value, label]) => ({ value, label }))} />
          </>
        }
      />
    </div>
  )
}
