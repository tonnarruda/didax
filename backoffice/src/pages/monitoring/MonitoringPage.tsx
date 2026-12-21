import { useCallback, useState } from 'react'
import { opsApi, type ClientErrorGroup, type ErrorGroup } from '@/api/ops'
import { useAsync } from '@/hooks/useAsync'
import { Async, Badge, Card, DataTable, FilterBar, Kpi, KpiGrid, PageHeader, SelectFilter, type Column } from '@/ui'
import { formatDateTime, formatNumber } from '@/utils/format'
import { formatDuration } from '../ai/aiFormat'
import { AIQualitySection } from './AIQualitySection'
import { ErrorGroupPanel } from './ErrorGroupPanel'
import { codeLabel, WINDOWS } from './labels'
import { redact } from './redact'
import { RequestId } from './RequestId'
import './monitoring.css'

const groupColumns: Column<ErrorGroup>[] = [
  {
    key: 'route', header: 'Rota', primary: true, sort: (g) => g.route, csv: (g) => `${g.method} ${g.route}`,
    render: (g) => (
      <>
        <span className="cell-title mono">
          {g.method} {g.route}
        </span>
        <span className="cell-sub">{codeLabel(g.code)}</span>
      </>
    ),
  },
  { key: 'status', header: 'Status', sort: (g) => g.status, csv: (g) => g.status, render: (g) => <Badge tone="danger">{g.status}</Badge> },
  { key: 'code', header: 'Código', csv: (g) => g.code, render: (g) => <span className="mono small">{g.code || '—'}</span>, hideOnMobile: true },
  { key: 'message', header: 'Mensagem', csv: (g) => redact(g.message), render: (g) => <span className="cell-message">{redact(g.message) || '—'}</span>, hideOnMobile: true },
  { key: 'count', header: 'Ocorrências', align: 'right', sort: (g) => g.count, csv: (g) => g.count, render: (g) => formatNumber(g.count) },
  { key: 'schools', header: 'Escolas', align: 'right', sort: (g) => g.schools, csv: (g) => g.schools, render: (g) => formatNumber(g.schools) },
  { key: 'first', header: 'Primeira', sort: (g) => g.first_at, csv: (g) => g.first_at, render: (g) => formatDateTime(g.first_at), hideOnMobile: true },
  { key: 'last', header: 'Última', sort: (g) => g.last_at, csv: (g) => g.last_at, render: (g) => formatDateTime(g.last_at) },
  { key: 'rid', header: 'Última requisição', csv: (g) => g.last_request_id, render: (g) => <RequestId id={g.last_request_id} />, hideOnMobile: true },
]

const clientColumns: Column<ClientErrorGroup>[] = [
  { key: 'route', header: 'Rota', primary: true, sort: (g) => g.route, csv: (g) => `${g.method} ${g.route}`, render: (g) => <span className="cell-title mono">{g.method} {g.route}</span> },
  { key: 'status', header: 'Status', sort: (g) => g.status, csv: (g) => g.status, render: (g) => <Badge tone="warn">{g.status}</Badge> },
  { key: 'code', header: 'Motivo', sort: (g) => g.code, csv: (g) => g.code, render: (g) => codeLabel(g.code) },
  { key: 'count', header: 'Ocorrências', align: 'right', sort: (g) => g.count, csv: (g) => g.count, render: (g) => formatNumber(g.count) },
  { key: 'schools', header: 'Escolas', align: 'right', sort: (g) => g.schools, csv: (g) => g.schools, render: (g) => formatNumber(g.schools), hideOnMobile: true },
  { key: 'last', header: 'Última', sort: (g) => g.last_at, csv: (g) => g.last_at, render: (g) => formatDateTime(g.last_at) },
]

/** Monitoramento técnico (RF-010, D-18): saúde da API, erros agrupados e falhas da IA. Só leitura. */
export function MonitoringPage() {
  const [hours, setHours] = useState('24')
  const state = useAsync(() => opsApi.summary(Number(hours)), [hours])
  const [open, setOpen] = useState<ErrorGroup | null>(null)
  const closePanel = useCallback(() => setOpen(null), [])

  return (
    <>
      <PageHeader title="Monitoramento" subtitle="Saúde da plataforma, erros do servidor e falhas da IA. Os registros são só leitura." />
      <FilterBar>
        <SelectFilter label="Janela" value={hours} onChange={setHours} options={WINDOWS} allLabel={null} />
      </FilterBar>
      <Async state={state}>
        {(s) => (
          <>
            <KpiGrid>
              <Kpi label="API" value="No ar" tone="ok" hint={`Versão ${s.version || '—'}`} />
              <Kpi
                label="Banco de dados"
                value={s.database.ok ? 'Respondendo' : 'Fora do ar'}
                tone={s.database.ok ? (s.database.latency_ms > 500 ? 'warn' : 'ok') : 'danger'}
                hint={s.database.ok ? `Latência ${formatNumber(s.database.latency_ms)} ms` : redact(s.database.error) || undefined}
              />
              <Kpi label="No ar há" value={formatDuration(s.uptime_seconds)} hint={`Desde ${formatDateTime(s.started_at)}`} />
              <Kpi label="Erros do servidor (5xx)" value={formatNumber(s.errors_total)} tone={s.errors_total ? 'danger' : 'ok'} hint={`${formatNumber(s.groups.length)} grupos`} />
              <Kpi label="Pedidos recusados (4xx)" value={s.client_errors === null ? '—' : formatNumber(s.client_errors_total)} hint={s.client_errors === null ? 'Não contados neste servidor' : undefined} />
            </KpiGrid>
            {s.dropped_events > 0 && (
              <p className="notice notice--warn">
                {formatNumber(s.dropped_events)} {s.dropped_events === 1 ? 'evento foi descartado' : 'eventos foram descartados'} por excesso de volume: os números podem estar abaixo do real.
              </p>
            )}
            <Card title="Erros do servidor" subtitle="Agrupados por causa. Clique num grupo para ver as ocorrências.">
              <DataTable
                columns={groupColumns}
                rows={s.groups}
                rowKey={(g) => g.fingerprint}
                onRowClick={setOpen}
                exportName={`erros-servidor-${hours}h`}
                emptyTitle="Nenhum erro do servidor na janela"
              />
            </Card>
            {s.client_errors !== null && (
              <Card title="Pedidos recusados (4xx)" subtitle="Sessão vencida, permissão, dados inválidos e limites. Ajuda a achar telas que falham para o usuário.">
                <DataTable
                  columns={clientColumns}
                  rows={s.client_errors}
                  rowKey={(g) => `${g.method} ${g.route} ${g.status} ${g.code}`}
                  exportName={`recusados-${hours}h`}
                  emptyTitle="Nenhum pedido recusado na janela"
                />
              </Card>
            )}
            <p className="muted small">Atualizado em {formatDateTime(s.now)}.</p>
          </>
        )}
      </Async>
      <AIQualitySection />
      {open && <ErrorGroupPanel group={open} hours={Number(hours)} onClose={closePanel} />}
    </>
  )
}
