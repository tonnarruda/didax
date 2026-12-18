import { useMemo, useState } from 'react'
import { Button, Card, ConfirmDialog, DataTable, ErrorState, FormField, LoadingState, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { useMutation } from '@/hooks/useMutation'
import { ApiError } from '@/services/errors'
import { formatDateTime } from '@/utils/format'
import { aiApi } from '../services/api'
import type { CalibrationFeature, WeightTable } from '../types'
import { featureLabel } from '../utils/labels'

interface Row {
  feature: string
  weight: number
  suggested?: number
}

type SaveResult = { ok: true; table: WeightTable } | { ok: false; conflict: string }

/**
 * Pesos de crédito por funcionalidade (SPEC-018 CR-21): quantos créditos da
 * escola cada uso consome. Grava a tabela inteira como nova versão, com
 * base_version para não sobrescrever a gravação de outra pessoa (409).
 */
export function WeightsEditor({ calibration }: { calibration?: CalibrationFeature[] }) {
  const weights = useAsync(() => aiApi.weights(), [])
  const [edits, setEdits] = useState<Record<string, string>>({})
  const [note, setNote] = useState('')
  const [noteError, setNoteError] = useState<string>()
  const [confirm, setConfirm] = useState(false)
  const [conflict, setConflict] = useState<string>()

  const current = weights.data?.current
  const max = weights.data?.max_weight ?? 100
  const rows: Row[] = useMemo(() => {
    if (!current) return []
    const sug = new Map((calibration ?? []).map((c) => [c.feature, c.suggested]))
    return Object.entries(current.weights)
      .map(([feature, weight]) => ({ feature, weight, suggested: sug.get(feature) }))
      .sort((a, b) => featureLabel(a.feature).localeCompare(featureLabel(b.feature), 'pt-BR'))
  }, [current, calibration])

  const invalid = Object.entries(edits).filter(([, v]) => !/^\d+$/.test(v) || Number(v) < 1 || Number(v) > max)
  const diff = current
    ? Object.entries(edits)
        .filter(([f, v]) => /^\d+$/.test(v) && Number(v) !== current.weights[f])
        .map(([f, v]) => ({ feature: f, from: current.weights[f], to: Number(v) }))
    : []

  const save = useMutation(
    async (base: string, all: Record<string, number>, n: string): Promise<SaveResult> => {
      try {
        return { ok: true, table: await aiApi.saveWeights(base, all, n) }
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
        weights.reload()
      },
    },
  )

  function review() {
    if (!note.trim()) return setNoteError('Informe o motivo: ele fica na auditoria e no histórico de versões.')
    setNoteError(undefined)
    setConfirm(true)
  }

  function submit() {
    if (!current) return
    const all: Record<string, number> = { ...current.weights }
    for (const d of diff) all[d.feature] = d.to
    void save.run(current.version, all, note.trim())
  }

  const columns: Column<Row>[] = [
    { key: 'feature', header: 'Funcionalidade', render: (r) => featureLabel(r.feature), sortValue: (r) => featureLabel(r.feature) },
    { key: 'weight', header: 'Peso em vigor', render: (r) => `${r.weight} crédito${r.weight === 1 ? '' : 's'}`, sortValue: (r) => r.weight, align: 'right' },
    {
      key: 'edit',
      header: 'Novo peso',
      render: (r) => (
        <input
          className="input num"
          type="number"
          min={1}
          max={max}
          aria-label={`Novo peso de ${featureLabel(r.feature)}`}
          value={edits[r.feature] ?? String(r.weight)}
          onChange={(e) => setEdits((x) => ({ ...x, [r.feature]: e.target.value }))}
          style={{ width: '6rem' }}
        />
      ),
    },
    {
      key: 'suggested',
      header: 'Sugestão da calibração',
      render: (r) =>
        r.suggested != null && r.suggested !== r.weight ? (
          <Button variant="ghost" onClick={() => setEdits((x) => ({ ...x, [r.feature]: String(r.suggested) }))} aria-label={`Usar ${r.suggested} em ${featureLabel(r.feature)}`}>
            Usar {r.suggested}
          </Button>
        ) : (
          <span className="muted">—</span>
        ),
    },
  ]

  if (weights.loading && !weights.data) return <LoadingState />
  if (weights.error) return <ErrorState message={weights.error} onRetry={weights.reload} />
  if (!current || !weights.data) return null

  return (
    <>
      {conflict && (
        <p className="notice" role="alert">
          Outra pessoa gravou uma versão nova dos pesos antes de você ({conflict}). A tabela foi recarregada; confira os valores e salve de novo.
        </p>
      )}
      <p className="muted">
        Tabela em vigor: <strong>{current.version}</strong>
        {current.default ? ' (padrão do código)' : current.at ? ` · desde ${formatDateTime(current.at)}` : ''}. Vale para todas as escolas a partir do momento em que é
        salva; usos já cobrados não mudam.
      </p>
      <DataTable columns={columns} rows={rows} rowKey={(r) => r.feature} empty="Nenhuma funcionalidade cobrada." pageSize={50} />
      <form
        className="form-grid"
        aria-label="Salvar nova versão dos pesos"
        onSubmit={(e) => {
          e.preventDefault()
          review()
        }}
      >
        <FormField label="Motivo da alteração" required error={noteError} hint="Fica na auditoria e no histórico.">
          <input className="input" value={note} onChange={(e) => setNote(e.target.value)} maxLength={300} />
        </FormField>
        <div className="form-actions">
          {invalid.length > 0 && <span className="field__error">Cada peso precisa ser um inteiro de 1 a {max}.</span>}
          <Button variant="ghost" disabled={!Object.keys(edits).length} onClick={() => setEdits({})}>
            Descartar alterações
          </Button>
          <Button variant="primary" type="submit" disabled={diff.length === 0 || invalid.length > 0}>
            Salvar nova versão
          </Button>
        </div>
      </form>
      <ConfirmDialog
        open={confirm}
        title="Salvar nova versão dos pesos"
        message={
          <>
            <p>Vale na hora para todas as escolas e muda o custo em créditos de cada uso de IA.</p>
            <ul>
              {diff.map((d) => (
                <li key={d.feature}>
                  {featureLabel(d.feature)}: {d.from} → <strong>{d.to}</strong>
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
            { key: 'version', header: 'Versão', render: (t: WeightTable) => t.version },
            { key: 'at', header: 'Gravada em', render: (t: WeightTable) => formatDateTime(t.at) },
            { key: 'note', header: 'Motivo', render: (t: WeightTable) => t.note || '—' },
          ]}
          rows={weights.data.history}
          rowKey={(t) => t.version}
          empty="Nenhuma versão gravada: vale a tabela padrão do código."
          pageSize={10}
        />
      </Card>
    </>
  )
}
