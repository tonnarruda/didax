import { useMemo, useState } from 'react'
import { aiOpsApi, type RouteTable, type RouteTask } from '@/api/aiOps'
import { useAsync } from '@/hooks/useAsync'
import { useMutation } from '@/hooks/useMutation'
import { useCan } from '@/permissions/RequirePermission'
import { ApiError } from '@/services/errors'
import { Async, Badge, Button, Card, ConfirmDialog, DataTable, useToast, type Column } from '@/ui'
import { formatDateTime } from '@/utils/format'
import { providerLabel, taskLabel } from '../ai/aiFormat'

/** provider '' = padrão da API. */
interface Choice {
  provider: string
  model: string
}

interface Row extends RouteTask {
  saved: Choice
  choice: Choice
  changed: boolean
}

type SaveResult = { ok: true } | { ok: false; conflict: string }

const DEFAULT: Choice = { provider: '', model: '' }
const same = (a: Choice, b: Choice) => a.provider === b.provider && a.model === b.model

function describe(c: Choice, t: RouteTask) {
  return c.provider ? `${providerLabel(c.provider)} · ${c.model}` : `Padrão (${providerLabel(t.default_provider)} · ${t.default_from_env ? 'AI_MODEL' : t.default_model})`
}

/**
 * Provedor e modelo de cada funcionalidade. Cada gravação é uma versão nova
 * da tabela inteira, com base_version para não sobrescrever a gravação de
 * outra pessoa (409). Versões antigas ficam só para consulta.
 */
export function RoutesTab() {
  const canEdit = useCan('ia_provedores.editar')
  const toast = useToast()
  const state = useAsync(() => aiOpsApi.routes(), [])
  const [edits, setEdits] = useState<Record<string, Choice>>({})
  const [confirm, setConfirm] = useState(false)
  const [conflict, setConflict] = useState<string>()

  const data = state.data
  const models = useMemo(() => data?.models ?? {}, [data])

  const rows: Row[] = useMemo(() => {
    if (!data) return []
    const saved = new Map(data.current.routes.map((r) => [r.task, { provider: r.provider, model: r.model }]))
    return data.tasks
      .map((t) => {
        const s = saved.get(t.task) ?? DEFAULT
        const choice = edits[t.task] ?? s
        return { ...t, saved: s, choice, changed: !same(choice, s) }
      })
      .sort((a, b) => taskLabel(a.task).localeCompare(taskLabel(b.task), 'pt-BR'))
  }, [data, edits])

  const changed = rows.filter((r) => r.changed)
  const missingModel = rows.some((r) => r.choice.provider && !r.choice.model)

  const save = useMutation(
    async (base: number, note: string): Promise<SaveResult> => {
      const all = rows.filter((r) => r.choice.provider).map((r) => ({ task: r.task, provider: r.choice.provider, model: r.choice.model }))
      try {
        await aiOpsApi.saveRoutes(base, all, note)
        return { ok: true }
      } catch (e) {
        if (e instanceof ApiError && e.isConflict) return { ok: false, conflict: e.message }
        throw e
      }
    },
    {
      onDone: (r) => {
        setConfirm(false)
        if (r.ok) {
          toast.success('Rotas salvas. Valem em até 30 segundos.')
          setEdits({})
          setConflict(undefined)
        } else setConflict(r.conflict)
        state.reload()
      },
    },
  )

  const pick = (task: string, c: Choice) => setEdits((x) => ({ ...x, [task]: c }))

  // Trocar o provedor nunca escolhe modelo sozinho (o primeiro podia ser o
  // mais caro): mantém o gravado ou o padrão, se existir nesse provedor.
  function pickProvider(r: Row, provider: string) {
    if (!provider) return pick(r.task, DEFAULT)
    if (provider === r.saved.provider) return pick(r.task, r.saved)
    const list = models[provider] ?? []
    pick(r.task, { provider, model: provider === r.default_provider && list.includes(r.default_model) ? r.default_model : '' })
  }

  const columns: Column<Row>[] = [
    {
      key: 'task', header: 'Funcionalidade', primary: true, sort: (r) => taskLabel(r.task),
      render: (r) => (
        <>
          <span className="cell-title">{taskLabel(r.task)}</span>
          {taskLabel(r.task) !== r.task && <span className="cell-sub mono">{r.task}</span>}
        </>
      ),
    },
    {
      key: 'default', header: 'Padrão', hideOnMobile: true,
      render: (r) => (
        <>
          <span className="mono">{r.default_model}</span>
          <span className="cell-sub">
            {providerLabel(r.default_provider)} · {r.default_from_env ? 'AI_MODEL do servidor' : 'definido no prompt'}
          </span>
        </>
      ),
    },
  ]
  if (canEdit) {
    columns.push(
      {
        key: 'provider', header: 'Provedor',
        render: (r) => (
          <select className="input route__select" aria-label={`Provedor de ${taskLabel(r.task)}`} value={r.choice.provider} onChange={(e) => pickProvider(r, e.target.value)}>
            <option value="">Padrão</option>
            {(data?.providers ?? []).map((p) => (
              <option key={p} value={p}>
                {providerLabel(p)}
              </option>
            ))}
            {r.choice.provider && !data?.providers.includes(r.choice.provider) && <option value={r.choice.provider}>{r.choice.provider} (não configurado)</option>}
          </select>
        ),
      },
      {
        key: 'model', header: 'Modelo',
        render: (r) => {
          if (!r.choice.provider) return <span className="muted">Padrão</span>
          const list = models[r.choice.provider] ?? []
          return (
            <div className="stack stack--sm">
              <select className="input route__select" aria-label={`Modelo de ${taskLabel(r.task)}`} value={r.choice.model} onChange={(e) => pick(r.task, { provider: r.choice.provider, model: e.target.value })}>
                {!r.choice.model && <option value="">{list.length ? 'Escolha o modelo' : 'Nenhum modelo com preço'}</option>}
                {list.map((m) => (
                  <option key={m} value={m}>
                    {m}
                  </option>
                ))}
                {r.choice.model && !list.includes(r.choice.model) && <option value={r.choice.model}>{r.choice.model} (sem preço vigente)</option>}
              </select>
              {!list.length && <span className="field__error">Cadastre o preço de um modelo deste provedor em Preços dos modelos.</span>}
            </div>
          )
        },
      },
    )
  } else {
    columns.push({
      key: 'current', header: 'Em uso',
      render: (r) => (r.saved.provider ? <span className="mono">{`${providerLabel(r.saved.provider)} · ${r.saved.model}`}</span> : <span className="muted">Padrão</span>),
    })
  }
  columns.push({
    key: 'state', header: 'Situação',
    render: (r) => (r.changed ? <Badge tone="warn">Alterada</Badge> : r.saved.provider ? <Badge tone="info">Definida no backoffice</Badge> : <Badge>Padrão</Badge>),
  })

  const summary = (t: RouteTable) => (t.routes.length ? t.routes.map((r) => `${taskLabel(r.task)}: ${providerLabel(r.provider)} · ${r.model}`).join('; ') : 'Todas no padrão')

  return (
    <Async state={state}>
      {(d) => (
        <>
          {conflict && (
            <p className="notice notice--warn" role="alert">
              Outra pessoa gravou uma versão nova das rotas antes de você. A tabela foi recarregada e as suas alterações continuam marcadas: confira e salve de novo.
            </p>
          )}
          <Card
            title="Rotas por funcionalidade"
            subtitle={
              d.current.version > 0
                ? `Versão ${d.current.version}${d.current.by ? ` · por ${d.current.by}` : ''}${d.current.at ? ` · em ${formatDateTime(d.current.at)}` : ''}. A troca vale em até 30 segundos, sem deploy.`
                : 'Nenhuma versão gravada: todas as funcionalidades usam o padrão. A troca vale em até 30 segundos, sem deploy.'
            }
          >
            <div className="stack">
              <DataTable columns={columns} rows={rows} rowKey={(r) => r.task} pageSize={50} emptyTitle="Nenhuma funcionalidade de IA" />
              {canEdit && (
                <div className="row row--between">
                  {missingModel ? <span className="field__error">Escolha um modelo para cada funcionalidade com provedor definido.</span> : <span className="muted small">{changed.length ? `${changed.length} alteração(ões) não salva(s).` : ''}</span>}
                  <div className="row">
                    <Button variant="ghost" disabled={!Object.keys(edits).length} onClick={() => setEdits({})}>
                      Descartar alterações
                    </Button>
                    <Button variant="primary" disabled={!changed.length || missingModel} onClick={() => setConfirm(true)}>
                      Salvar nova versão
                    </Button>
                  </div>
                </div>
              )}
            </div>
          </Card>
          <Card title="Histórico de versões" subtitle="Versões antigas não são editadas; para voltar atrás, grave uma versão nova.">
            <DataTable<RouteTable>
              columns={[
                { key: 'version', header: 'Versão', primary: true, render: (t) => t.version },
                { key: 'at', header: 'Gravada em', render: (t) => formatDateTime(t.at) },
                { key: 'by', header: 'Por', render: (t) => t.by || '—', hideOnMobile: true },
                { key: 'note', header: 'Motivo', render: (t) => t.note || '—' },
                { key: 'routes', header: 'Rotas', render: (t) => <span className="cell-sub">{summary(t)}</span> },
              ]}
              rows={d.history}
              rowKey={(t) => String(t.version)}
              pageSize={10}
              emptyTitle="Nenhuma versão gravada"
            />
          </Card>
          {confirm && (
            <ConfirmDialog
              title="Salvar provedor e modelo das funcionalidades"
              message={
                <>
                  <p>Vale em até 30 segundos para todas as escolas. Não há troca automática: se o provedor escolhido falhar, a funcionalidade falha.</p>
                  <ul>
                    {changed.map((r) => (
                      <li key={r.task}>
                        {taskLabel(r.task)}: {describe(r.saved, r)} → <strong>{describe(r.choice, r)}</strong>
                      </li>
                    ))}
                  </ul>
                </>
              }
              reason={{ label: 'Motivo (fica na auditoria e no histórico)', required: true }}
              confirmLabel="Salvar e aplicar"
              busy={save.busy}
              onClose={() => setConfirm(false)}
              onConfirm={(note) => void save.run(d.current.version, note)}
            />
          )}
        </>
      )}
    </Async>
  )
}
