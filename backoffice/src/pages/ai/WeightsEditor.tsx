import { useMemo, useState } from 'react'
import { aiOpsApi, type CalibrationFeature, type WeightTable } from '@/api/aiOps'
import { useAsync } from '@/hooks/useAsync'
import { useMutation } from '@/hooks/useMutation'
import { ApiError } from '@/services/errors'
import { Async, Button, Card, ConfirmDialog, DataTable, type Column } from '@/ui'
import { formatDateTime } from '@/utils/format'
import { featureLabel } from './aiFormat'

interface Row {
  feature: string
  weight: number
  suggested?: number
}

type SaveResult = { ok: true } | { ok: false; conflict: string }

/**
 * Pesos de crédito por funcionalidade: quantos créditos da escola cada uso
 * consome. Grava a tabela inteira como versão nova, com base_version para não
 * sobrescrever a gravação de outra pessoa (409). Usos já cobrados não mudam.
 */
export function WeightsEditor({ calibration, canEdit }: { calibration?: CalibrationFeature[]; canEdit: boolean }) {
  const state = useAsync(() => aiOpsApi.weights(), [])
  const [edits, setEdits] = useState<Record<string, string>>({})
  const [confirm, setConfirm] = useState(false)
  const [conflict, setConflict] = useState<string>()

  const current = state.data?.current
  const max = state.data?.max_weight ?? 100
  const rows: Row[] = useMemo(() => {
    if (!current) return []
    const sug = new Map((calibration ?? []).map((c) => [c.feature, c.suggested]))
    return Object.entries(current.weights)
      .map(([feature, weight]) => ({ feature, weight, suggested: sug.get(feature) }))
      .sort((a, b) => featureLabel(a.feature).localeCompare(featureLabel(b.feature), 'pt-BR'))
  }, [current, calibration])

  const invalid = Object.values(edits).some((v) => !/^\d+$/.test(v) || Number(v) < 1 || Number(v) > max)
  const diff = current
    ? Object.entries(edits)
        .filter(([f, v]) => /^\d+$/.test(v) && Number(v) !== current.weights[f])
        .map(([f, v]) => ({ feature: f, from: current.weights[f], to: Number(v) }))
    : []

  const save = useMutation(
    async (base: string, all: Record<string, number>, note: string): Promise<SaveResult> => {
      try {
        await aiOpsApi.saveWeights(base, all, note)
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
          setEdits({})
          setConflict(undefined)
        } else setConflict(r.conflict)
        state.reload()
      },
    },
  )

  function submit(note: string) {
    if (!current) return
    const all: Record<string, number> = { ...current.weights }
    for (const d of diff) all[d.feature] = d.to
    void save.run(current.version, all, note)
  }

  const columns: Column<Row>[] = [
    { key: 'feature', header: 'Funcionalidade', primary: true, sort: (r) => featureLabel(r.feature), csv: (r) => featureLabel(r.feature), render: (r) => featureLabel(r.feature) },
    { key: 'weight', header: 'Peso em vigor', align: 'right', sort: (r) => r.weight, csv: (r) => r.weight, render: (r) => `${r.weight} crédito${r.weight === 1 ? '' : 's'}` },
  ]
  if (canEdit) {
    columns.push(
      {
        key: 'edit', header: 'Novo peso',
        render: (r) => (
          <input
            className="input weights__input"
            type="number"
            min={1}
            max={max}
            aria-label={`Novo peso de ${featureLabel(r.feature)}`}
            value={edits[r.feature] ?? String(r.weight)}
            onChange={(e) => setEdits((x) => ({ ...x, [r.feature]: e.target.value }))}
          />
        ),
      },
      {
        key: 'suggested', header: 'Sugestão da calibração',
        render: (r) =>
          r.suggested != null && r.suggested !== r.weight ? (
            <Button size="sm" variant="ghost" onClick={() => setEdits((x) => ({ ...x, [r.feature]: String(r.suggested) }))} aria-label={`Usar ${r.suggested} em ${featureLabel(r.feature)}`}>
              Usar {r.suggested}
            </Button>
          ) : (
            <span className="muted">—</span>
          ),
      },
    )
  } else {
    columns.push({ key: 'suggested', header: 'Sugestão da calibração', align: 'right', render: (r) => (r.suggested != null && r.suggested !== r.weight ? r.suggested : '—') })
  }

  return (
    <Card title="Pesos por funcionalidade" subtitle="Quantos créditos da escola cada uso consome. Cada gravação é uma versão nova; usos já cobrados não mudam.">
      <Async state={state}>
        {(d) => (
          <div className="stack">
            {conflict && (
              <p className="notice notice--warn" role="alert">
                Outra pessoa gravou uma versão nova dos pesos antes de você ({conflict}). A tabela foi recarregada; confira e salve de novo.
              </p>
            )}
            <p className="muted small">
              Tabela em vigor: <strong>{d.current.version}</strong>
              {d.current.default ? ' (padrão do código)' : d.current.at ? ` · desde ${formatDateTime(d.current.at)}` : ''}.
            </p>
            <DataTable columns={columns} rows={rows} rowKey={(r) => r.feature} pageSize={50} emptyTitle="Nenhuma funcionalidade cobrada" exportName="pesos-de-credito" />
            {canEdit && (
              <div className="row row--between">
                {invalid ? <span className="field__error">Cada peso precisa ser um inteiro de 1 a {max}.</span> : <span />}
                <div className="row">
                  <Button variant="ghost" disabled={!Object.keys(edits).length} onClick={() => setEdits({})}>
                    Descartar alterações
                  </Button>
                  <Button variant="primary" disabled={!diff.length || invalid} onClick={() => setConfirm(true)}>
                    Salvar nova versão
                  </Button>
                </div>
              </div>
            )}
            <details className="disclosure">
              <summary>Histórico de versões ({d.history.length})</summary>
              <DataTable<WeightTable>
                columns={[
                  { key: 'version', header: 'Versão', primary: true, render: (t) => t.version },
                  { key: 'at', header: 'Gravada em', render: (t) => formatDateTime(t.at) },
                  { key: 'note', header: 'Motivo', render: (t) => t.note || '—' },
                ]}
                rows={d.history}
                rowKey={(t) => t.version}
                pageSize={10}
                emptyTitle="Nenhuma versão gravada"
                emptyMessage="Vale a tabela padrão do código."
              />
            </details>
          </div>
        )}
      </Async>
      {confirm && (
        <ConfirmDialog
          title="Salvar nova versão dos pesos"
          message={
            <>
              <p>Vale na hora para todas as escolas e muda o custo em créditos de cada uso de IA.</p>
              <ul>
                {diff.map((x) => (
                  <li key={x.feature}>
                    {featureLabel(x.feature)}: {x.from} → <strong>{x.to}</strong>
                  </li>
                ))}
              </ul>
            </>
          }
          reason={{ label: 'Motivo (fica na auditoria e no histórico)', required: true }}
          confirmLabel="Salvar e aplicar"
          busy={save.busy}
          onClose={() => setConfirm(false)}
          onConfirm={submit}
        />
      )}
    </Card>
  )
}
