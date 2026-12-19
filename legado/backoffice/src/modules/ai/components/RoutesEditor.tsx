import { useMemo, useState } from 'react'
import { Button, Card, ConfirmDialog, DataTable, ErrorState, FormField, LoadingState, StatusBadge, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { useMutation } from '@/hooks/useMutation'
import { ApiError } from '@/services/errors'
import { formatDateTime } from '@/utils/format'
import { aiApi } from '../services/api'
import type { RouteAssignment, RouteTable, RouteTask } from '../types'
import { featureLabel, providerLabel } from '../utils/labels'

/** Escolha de uma linha: provider '' = padrão da API. */
interface Choice {
  provider: string
  model: string
}

interface Row extends RouteTask {
  saved: Choice
  choice: Choice
  changed: boolean
}

type SaveResult = { ok: true; table: RouteTable } | { ok: false; conflict: string }

const DEFAULT: Choice = { provider: '', model: '' }
const same = (a: Choice, b: Choice) => a.provider === b.provider && a.model === b.model

function describe(c: Choice, t: RouteTask) {
  return c.provider ? `${providerLabel(c.provider)} · ${c.model}` : `Padrão (${providerLabel(t.default_provider)} · ${t.default_from_env ? 'AI_MODEL' : t.default_model})`
}

/**
 * Provedor e modelo de cada funcionalidade (DIDAX-RF-001). Grava a tabela
 * inteira como versão nova, com base_version para não sobrescrever a
 * gravação de outra pessoa (409). Tarefa fora da lista volta ao padrão.
 */
export function RoutesEditor() {
  const routes = useAsync(() => aiApi.routes(), [])
  const [edits, setEdits] = useState<Record<string, Choice>>({})
  const [note, setNote] = useState('')
  const [noteError, setNoteError] = useState<string>()
  const [confirm, setConfirm] = useState(false)
  const [conflict, setConflict] = useState<string>()

  const data = routes.data
  const current = data?.current
  const models = data?.models ?? {}

  const rows: Row[] = useMemo(() => {
    if (!data) return []
    const saved = new Map(data.current.routes.map((r) => [r.task, { provider: r.provider, model: r.model }]))
    return data.tasks
      .map((t) => {
        const s = saved.get(t.task) ?? DEFAULT
        const choice = edits[t.task] ?? s
        return { ...t, saved: s, choice, changed: !same(choice, s) }
      })
      .sort((a, b) => featureLabel(a.task).localeCompare(featureLabel(b.task), 'pt-BR'))
  }, [data, edits])

  const changed = rows.filter((r) => r.changed)
  const missingModel = rows.filter((r) => r.choice.provider && !r.choice.model)

  const save = useMutation(
    async (base: number, all: RouteAssignment[], n: string): Promise<SaveResult> => {
      try {
        return { ok: true, table: await aiApi.saveRoutes(base, all, n) }
      } catch (e) {
        if (e instanceof ApiError && e.isConflict) return { ok: false, conflict: e.message }
        throw e
      }
    },
    {
      onDone: (r) => {
        setConfirm(false)
        if (r.ok) {
          setEdits({})
          setNote('')
          setConflict(undefined)
        } else {
          setConflict(r.conflict)
        }
        routes.reload()
      },
    },
  )

  function pick(task: string, c: Choice) {
    setEdits((x) => ({ ...x, [task]: c }))
  }

  // Trocar o provedor recarrega a lista de modelos. Nunca escolhe um modelo
  // por conta própria (o primeiro da lista podia ser o mais caro): mantém o
  // gravado ou o padrão da funcionalidade, se existirem nesse provedor; senão
  // a pessoa escolhe, e o Salvar fica travado até isso.
  function pickProvider(r: Row, provider: string) {
    if (!provider) return pick(r.task, DEFAULT)
    if (provider === r.saved.provider) return pick(r.task, r.saved)
    const list = models[provider] ?? []
    const keep = provider === r.default_provider && list.includes(r.default_model) ? r.default_model : ''
    pick(r.task, { provider, model: keep })
  }

  function review() {
    if (!note.trim()) return setNoteError('Informe o motivo: ele fica na auditoria e no histórico de versões.')
    setNoteError(undefined)
    setConfirm(true)
  }

  function submit() {
    if (!current) return
    // Tabela inteira: só as tarefas fora do padrão entram.
    const all = rows.filter((r) => r.choice.provider).map((r) => ({ task: r.task, provider: r.choice.provider, model: r.choice.model }))
    void save.run(current.version, all, note.trim())
  }

  const columns: Column<Row>[] = [
    {
      key: 'task',
      header: 'Funcionalidade',
      render: (r) => (
        <>
          {featureLabel(r.task)}
          {featureLabel(r.task) !== r.task && <div className="cell-sub">{r.task}</div>}
        </>
      ),
      sortValue: (r) => featureLabel(r.task),
    },
    {
      key: 'default',
      header: 'Padrão da API',
      render: (r) => (
        <>
          <code>{r.default_model}</code>
          <div className="cell-sub">
            {providerLabel(r.default_provider)} · {r.default_from_env ? 'AI_MODEL (variável do servidor)' : 'definido no prompt'}
          </div>
        </>
      ),
    },
    {
      key: 'provider',
      header: 'Provedor',
      render: (r) => (
        <select className="input" aria-label={`Provedor de ${featureLabel(r.task)}`} value={r.choice.provider} onChange={(e) => pickProvider(r, e.target.value)}>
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
      key: 'model',
      header: 'Modelo',
      render: (r) => {
        if (!r.choice.provider) return <span className="muted">Padrão</span>
        const list = models[r.choice.provider] ?? []
        return (
          <>
            <select className="input" aria-label={`Modelo de ${featureLabel(r.task)}`} value={r.choice.model} onChange={(e) => pick(r.task, { provider: r.choice.provider, model: e.target.value })}>
              {!r.choice.model && <option value="">{list.length ? 'Escolha o modelo' : 'Nenhum modelo com preço'}</option>}
              {list.map((m) => (
                <option key={m} value={m}>
                  {m}
                </option>
              ))}
              {r.choice.model && !list.includes(r.choice.model) && <option value={r.choice.model}>{r.choice.model} (sem preço vigente)</option>}
            </select>
            {!list.length && <div className="field__error">Cadastre o preço de um modelo deste provedor em Preços dos modelos.</div>}
          </>
        )
      },
    },
    {
      key: 'state',
      header: 'Situação',
      render: (r) =>
        r.changed ? (
          <StatusBadge tone="warn">Alterada</StatusBadge>
        ) : r.saved.provider ? (
          <StatusBadge tone="info">Definida no backoffice</StatusBadge>
        ) : (
          <StatusBadge>Padrão</StatusBadge>
        ),
    },
  ]

  if (routes.loading && !data) return <LoadingState />
  if (routes.error) return <ErrorState message={routes.error} onRetry={routes.reload} />
  if (!current || !data) return null

  const summary = (t: RouteTable) =>
    t.routes.length ? t.routes.map((r) => `${featureLabel(r.task)}: ${providerLabel(r.provider)} · ${r.model}`).join('; ') : 'Todas no padrão'

  return (
    <>
      {conflict && (
        <p className="notice" role="alert">
          Outra pessoa gravou uma versão nova das rotas antes de você. A tabela foi recarregada com a versão vigente e as suas alterações continuam marcadas: confira e salve de novo.
        </p>
      )}
      <p className="muted">
        {current.version > 0 ? (
          <>
            Versão vigente: <strong>{current.version}</strong>
            {current.by && ` · por ${current.by}`}
            {current.at && ` · em ${formatDateTime(current.at)}`}
            {current.note && ` · "${current.note}"`}.
          </>
        ) : (
          'Nenhuma versão gravada: todas as funcionalidades usam o padrão da API.'
        )}{' '}
        A troca vale em até 30 segundos, sem deploy.
      </p>
      <DataTable columns={columns} rows={rows} rowKey={(r) => r.task} empty="Nenhuma funcionalidade de IA." pageSize={50} />
      <form
        className="form-grid"
        aria-label="Salvar nova versão das rotas"
        noValidate
        onSubmit={(e) => {
          e.preventDefault()
          review()
        }}
      >
        <FormField label="Motivo" required error={noteError} hint="Fica na auditoria e no histórico.">
          <input className="input" value={note} onChange={(e) => setNote(e.target.value)} maxLength={300} />
        </FormField>
        <div className="form-actions">
          {missingModel.length > 0 && <span className="field__error">Escolha um modelo para cada funcionalidade com provedor definido.</span>}
          <Button variant="ghost" disabled={!Object.keys(edits).length} onClick={() => setEdits({})}>
            Descartar alterações
          </Button>
          <Button variant="primary" type="submit" disabled={changed.length === 0 || missingModel.length > 0}>
            Salvar
          </Button>
        </div>
      </form>
      <ConfirmDialog
        open={confirm}
        title="Salvar provedor e modelo das funcionalidades"
        message={
          <>
            <p>Vale em até 30 segundos para todas as escolas. Não há troca automática nem fallback: se o provedor escolhido falhar, a funcionalidade falha.</p>
            <ul>
              {changed.map((r) => (
                <li key={r.task}>
                  {featureLabel(r.task)}: {describe(r.saved, r)} → <strong>{describe(r.choice, r)}</strong>
                </li>
              ))}
            </ul>
          </>
        }
        confirmLabel="Salvar e aplicar"
        busy={save.busy}
        onCancel={() => setConfirm(false)}
        onConfirm={submit}
      />
      <Card title="Histórico de versões">
        <DataTable
          columns={[
            { key: 'version', header: 'Versão', render: (t: RouteTable) => t.version },
            { key: 'at', header: 'Gravada em', render: (t: RouteTable) => formatDateTime(t.at) },
            { key: 'by', header: 'Por', render: (t: RouteTable) => t.by || '—' },
            { key: 'note', header: 'Motivo', render: (t: RouteTable) => t.note || '—' },
            { key: 'routes', header: 'Rotas', render: (t: RouteTable) => <span className="cell-sub">{summary(t)}</span> },
          ]}
          rows={data.history}
          rowKey={(t) => String(t.version)}
          empty="Nenhuma versão gravada."
          pageSize={10}
        />
      </Card>
    </>
  )
}
