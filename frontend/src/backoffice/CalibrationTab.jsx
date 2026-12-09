import { useCallback, useEffect, useId, useMemo, useState } from 'react'

import { Modal } from '../components/ui.jsx'
import { getCalibration, getWeights, saveWeights } from './api.js'
import {
  CALIBRATION_FLAG,
  aiFeatureLabel,
  calibrationSummary,
  formatCredits,
  formatDateTime,
  formatMargin,
  formatUSD,
  formatUSDPerCredit,
  marginOf,
  okCost,
  periodLabel,
  projectedCredits,
  validWeight,
  versionChanges,
  vsReference,
  weightsDiff,
} from './format.js'

const BASIS_HINT = {
  custo_por_uso: 'custo sem as falhas ÷ usos cobrados ÷ referência, arredondado para cima; não depende do peso de hoje',
  custo_por_chamada: 'sem crédito cobrado: custo médio por chamada ÷ referência, arredondado para cima',
  sem_uso: 'sem uso no período: fica o peso atual',
}

/**
 * Calibração de pesos (SPEC-018 CR-15, CR-21): custo real de cada
 * funcionalidade contra o peso cobrado, peso sugerido, simulação do impacto
 * na margem e gravação de uma versão nova da tabela.
 */
export default function CalibrationTab() {
  const [months, setMonths] = useState(3)
  const [data, setData] = useState(null)
  const [weights, setWeights] = useState(null)
  const [error, setError] = useState('')
  const [edits, setEdits] = useState({})
  const [confirm, setConfirm] = useState(false)
  const [notice, setNotice] = useState('')

  const load = useCallback(() => {
    Promise.all([getCalibration(months), getWeights()])
      .then(([cal, w]) => {
        setData(cal)
        setWeights(w)
        setError('')
      })
      .catch((err) => setError(err.message))
  }, [months])
  useEffect(load, [load])

  const ref = data?.reference_micro_usd_per_credit ?? 20000
  const max = data?.max_weight ?? 100
  const current = weights?.current?.weights ?? {}
  // Edições válidas entram na simulação; as inválidas só marcam o campo.
  const validEdits = useMemo(
    () => Object.fromEntries(Object.entries(edits).filter(([, v]) => validWeight(v, max)).map(([f, v]) => [f, Number(v)])),
    [edits, max],
  )
  const invalid = Object.entries(edits).filter(([, v]) => !validWeight(v, max)).map(([f]) => f)
  const diff = weightsDiff(current, validEdits)
  const summary = useMemo(() => calibrationSummary(data?.features, validEdits, ref), [data, validEdits, ref])

  if (error && !data)
    return (
      <p className="bo__alert" role="alert">
        {error}
      </p>
    )
  if (!data || !weights) return <p className="bo__muted">Carregando…</p>

  const setEdit = (feature, value) => setEdits((e) => ({ ...e, [feature]: value }))
  const applySuggested = () => {
    const next = {}
    for (const f of data.features) if (f.weight > 0 && f.suggested !== f.weight) next[f.feature] = String(f.suggested)
    setEdits(next)
  }

  return (
    <>
      {notice && (
        <p className="bo__ok" role="status">
          {notice}
        </p>
      )}
      <div className="bo-toolbar">
        <select className="select" aria-label="Período" value={months} onChange={(e) => setMonths(Number(e.target.value))}>
          <option value={1}>Mês atual</option>
          <option value={3}>Últimos 3 meses</option>
          <option value={6}>Últimos 6 meses</option>
          <option value={12}>Últimos 12 meses</option>
        </select>
      </div>
      <SummaryCard summary={summary} reference={ref} months={months} changed={diff.length > 0} />

      <section className="bo-section" aria-labelledby="calib-weights">
        <div className="bo-head__text">
          <h2 id="calib-weights" className="bo-section__title">
            Pesos por funcionalidade
          </h2>
          <p className="bo-section__sub">
            Créditos cobrados contra o custo real. O sugerido é o menor peso com que 1 crédito não passa de {formatUSD(ref)}, supondo o período todo
            cobrado com o peso de hoje.
          </p>
        </div>
        {error && (
          <p className="bo__alert" role="alert">
            {error}
          </p>
        )}
        <WeightsTable features={data.features} edits={edits} onEdit={setEdit} reference={ref} max={max} />
        <div className="bo__calib-actions">
          <span className="bo__muted">
            Tabela em vigor: <strong>{weights.current.version}</strong>
            {weights.current.default ? ' (padrão do código)' : weights.current.at ? ` · desde ${formatDateTime(weights.current.at)}` : ''}
          </span>
          <span className="bo__calib-buttons">
            <button type="button" className="btn btn--ghost" onClick={applySuggested}>
              Usar sugeridos
            </button>
            <button type="button" className="btn btn--ghost" onClick={() => setEdits({})} disabled={Object.keys(edits).length === 0}>
              Descartar
            </button>
            <button type="button" className="btn btn--primary" onClick={() => setConfirm(true)} disabled={diff.length === 0 || invalid.length > 0}>
              Salvar novos pesos{diff.length ? ` (${diff.length})` : ''}
            </button>
          </span>
        </div>
        {invalid.length > 0 && (
          <p className="bo__alert" role="alert">
            Peso inválido em {invalid.map(aiFeatureLabel).join(', ')}: use um inteiro de 1 a {max}.
          </p>
        )}
      </section>

      <HistoryCard history={weights.history} />
      <MonthlyCard items={data.items} />

      {confirm && (
        <SaveModal
          diff={diff}
          base={weights.current.version}
          all={{ ...current, ...validEdits }}
          summary={summary}
          onClose={() => setConfirm(false)}
          onConflict={(msg) => {
            setConfirm(false)
            setError(msg)
            load()
          }}
          onSaved={(t) => {
            setConfirm(false)
            setEdits({})
            setNotice(`Versão ${t.version} em vigor. Vale para todas as escolas e na tela do professor.`)
            load()
          }}
        />
      )}
    </>
  )
}

function SummaryCard({ summary: s, reference, months, changed }) {
  const healthy = s.perCredit !== null && s.perCredit <= reference
  const window = months === 1 ? 'no mês atual' : `nos últimos ${months} meses`
  return (
    <ul className="bo-stats bo-stats--3" aria-label={`Calibração ${window}`}>
      <li>
        <div className="bo-stats__item">
          <span className="bo-stats__label">Custo médio por crédito</span>
          <span className={`bo-stats__value${s.perCredit !== null && !healthy ? ' bo-stats__value--bad' : ''}`}>
            {s.perCredit === null ? '—' : formatUSDPerCredit(s.perCredit)}
          </span>
          <span className="bo-stats__sub">
            {s.perCredit === null ? 'nenhum crédito cobrado' : `${vsReference(s.perCredit, reference)} da referência ${formatUSD(reference)} · ${formatCredits(s.calls)} chamadas ${window}`}
            {s.errorCost > 0 && ` · sem ${formatUSD(s.errorCost)} de falhas estornadas`}
          </span>
        </div>
      </li>
      <li>
        <div className="bo-stats__item">
          <span className="bo-stats__label">Funcionalidades em alerta</span>
          <span className={`bo-stats__value${s.alerts ? ' bo-stats__value--bad' : ''}`}>{s.alerts}</span>
          <span className="bo-stats__sub">peso baixo (prejuízo) ou custo sem crédito</span>
        </div>
      </li>
      <li>
        <div className="bo-stats__item">
          <span className="bo-stats__label">{changed ? 'Margem com os pesos editados' : 'Margem estimada'}</span>
          <span className="bo-stats__value">{formatMargin(changed ? s.projectedMargin : s.margin)}</span>
          <span className="bo-stats__sub">{changed ? `hoje: ${formatMargin(s.margin)}` : `sobre ${formatUSD(reference)} por crédito`}</span>
        </div>
      </li>
    </ul>
  )
}

/** Funcionalidade que pede atenção na tabela: com uso, com alerta ou editada. */
const relevant = (f, edits) => f.credits > 0 || f.calls > 0 || Boolean(f.flag) || edits[f.feature] !== undefined

function WeightsTable({ features, edits, onEdit, reference, max }) {
  const uid = useId()
  const [all, setAll] = useState(false)
  const hidden = features.filter((f) => !relevant(f, edits)).length
  const shown = all ? features : features.filter((f) => relevant(f, edits))
  return (
    <>
      {shown.length === 0 ? (
        <p className="bo__empty bo__empty--inline">Nenhuma funcionalidade com uso no período.</p>
      ) : (
        <div className="bo__tablewrap">
          <table className="bo__table bo__table--cards" aria-label="Pesos por funcionalidade">
            <thead>
              <tr>
                <th>Funcionalidade</th>
                <th className="num">Uso no período</th>
                <th>Custo de 1 crédito</th>
                <th>Peso</th>
                <th>Margem</th>
              </tr>
            </thead>
            <tbody>
              {shown.map((f) => {
                const flag = CALIBRATION_FLAG[f.flag]
                const raw = edits[f.feature]
                const edited = raw !== undefined
                const ok = !edited || validWeight(raw, max)
                const w = edited && ok ? Number(raw) : f.weight
                const used = f.credits > 0 || f.calls > 0
                const before = marginOf(okCost(f), projectedCredits(f, f.weight), reference)
                const after = marginOf(okCost(f), projectedCredits(f, w), reference)
                return (
                  <tr key={f.feature} className={edited && w !== f.weight ? 'bo__row--edited' : undefined}>
                    <td data-primary className="bo__strong">
                      {aiFeatureLabel(f.feature)}
                    </td>
                    <td data-label="Uso no período" className="num">
                      {used ? (
                        <>
                          {f.cost_micro_usd > 0 ? formatUSD(f.cost_micro_usd) : <span className="bo__muted">—</span>}
                          <span className="bo__cell-sub">
                            {formatCredits(f.calls)} chamadas · {formatCredits(f.credits)} créditos
                          </span>
                          {f.error_cost_micro_usd > 0 && (
                            <span className="bo__cell-sub bo__cell-sub--warn">{formatUSD(f.error_cost_micro_usd)} em falhas estornadas, fora da conta</span>
                          )}
                        </>
                      ) : (
                        <span className="bo__muted">sem uso</span>
                      )}
                    </td>
                    <td data-label="Custo de 1 crédito">
                      {f.credits > 0 && (
                        <span className="bo__nowrap">
                          {formatUSDPerCredit(f.micro_usd_per_credit)} <span className="bo__muted">({vsReference(f.micro_usd_per_credit, reference)})</span>
                        </span>
                      )}
                      <span className="bo__cell-sub">
                        {flag ? (
                          <span className={`bo__flag bo__flag--${flag.tone}`}>{flag.label}</span>
                        ) : used ? (
                          <span className="bo__flag bo__flag--ok">Dentro da faixa</span>
                        ) : (
                          <span className="bo__flag bo__flag--muted">Sem uso</span>
                        )}
                      </span>
                    </td>
                    <td data-label="Peso">
                      <label className="sr-only" htmlFor={`${uid}-${f.feature}`}>
                        Novo peso de {aiFeatureLabel(f.feature)}
                      </label>
                      <input
                        id={`${uid}-${f.feature}`}
                        className="input bo__weight-input"
                        type="number"
                        inputMode="numeric"
                        min={1}
                        max={max}
                        step={1}
                        value={edited ? raw : f.weight}
                        aria-invalid={!ok}
                        onChange={(e) => onEdit(f.feature, e.target.value)}
                      />
                      {f.suggested !== f.weight && (
                        <span className="bo__cell-sub" title={BASIS_HINT[f.basis]}>
                          <button
                            type="button"
                            className="bo__linkbtn"
                            onClick={() => onEdit(f.feature, String(f.suggested))}
                            aria-label={`Usar ${f.suggested} em ${aiFeatureLabel(f.feature)}`}
                          >
                            Sugerido: {f.suggested} {f.suggested > f.weight ? '↑' : '↓'}
                          </button>
                        </span>
                      )}
                    </td>
                    <td data-label="Margem">
                      {!used ? (
                        <span className="bo__muted">—</span>
                      ) : w === f.weight ? (
                        <span className="bo__nowrap">{formatMargin(before)}</span>
                      ) : (
                        <span className="bo__nowrap">
                          {formatMargin(before)} → <strong className={after >= 0 ? 'bo__pos' : 'bo__neg'}>{formatMargin(after)}</strong>
                        </span>
                      )}
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}
      {hidden > 0 && (
        <button type="button" className="bo__linkbtn bo-more" onClick={() => setAll((v) => !v)} aria-expanded={all}>
          {all ? 'Esconder as sem uso' : `Mostrar as ${hidden} funcionalidades sem uso`}
        </button>
      )}
    </>
  )
}

function SaveModal({ diff, base, all, summary, onClose, onSaved, onConflict }) {
  const uid = useId()
  const [note, setNote] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const submit = async (e) => {
    e.preventDefault()
    if (!note.trim()) {
      setError('Informe o motivo: ele fica na auditoria e no histórico de versões.')
      return
    }
    setBusy(true)
    try {
      onSaved(await saveWeights({ base_version: base, weights: all, note: note.trim() }))
    } catch (err) {
      if (err.status === 409) {
        onConflict(err.message)
        return
      }
      setError(err.message)
      setBusy(false)
    }
  }

  return (
    <Modal
      title="Salvar nova versão dos pesos"
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn btn--ghost" onClick={onClose} disabled={busy}>
            Cancelar
          </button>
          <button type="submit" form={`${uid}-form`} className="btn btn--primary" disabled={busy}>
            {busy ? 'Salvando…' : 'Salvar e aplicar'}
          </button>
        </>
      }
    >
      <form id={`${uid}-form`} className="bo__modal-form" onSubmit={submit} noValidate>
        <p className="bo__warn bo__warn--flush">
          Vale na hora para <strong>todas as escolas</strong> e muda o custo que o professor vê ao lado de cada botão de IA. Ações já cobradas não mudam: a
          devolução segue o peso que cobrou.
        </p>
        <ul className="bo__calib-diff">
          {diff.map((d) => (
            <li key={d.feature}>
              <span>{aiFeatureLabel(d.feature)}</span>
              <span className="bo__nowrap">
                {d.from} → <strong>{d.to}</strong> crédito{d.to === 1 ? '' : 's'}
              </span>
            </li>
          ))}
        </ul>
        <p className="bo__muted">
          Margem estimada no período: {formatMargin(summary.margin)} → <strong>{formatMargin(summary.projectedMargin)}</strong>
        </p>
        <div className="field">
          <label className="field__label" htmlFor={`${uid}-note`}>
            Motivo da mudança
          </label>
          <textarea
            id={`${uid}-note`}
            className="textarea"
            rows={3}
            maxLength={300}
            value={note}
            autoFocus
            onChange={(e) => setNote(e.target.value)}
            aria-invalid={Boolean(error)}
            aria-describedby={error ? `${uid}-err` : undefined}
          />
        </div>
        {error && (
          <p className="bo__alert" role="alert" id={`${uid}-err`}>
            {error}
          </p>
        )}
      </form>
    </Modal>
  )
}

function HistoryCard({ history }) {
  return (
    <details className="bo-fold">
      <summary className="bo-fold__summary">
        Versões dos pesos <span className="bo__muted">· {history.length}</span>
      </summary>
      <div className="bo__tablewrap bo-fold__body">
        <table className="bo__table bo__table--cards" aria-label="Histórico de versões dos pesos">
          <thead>
            <tr>
              <th>Versão</th>
              <th>Desde</th>
              <th>Mudanças</th>
              <th>Motivo</th>
            </tr>
          </thead>
          <tbody>
            {history.map((t, i) => {
              const changes = versionChanges(history, i)
              return (
                <tr key={t.version}>
                  <td data-primary className="bo__strong">
                    {t.version}
                    {i === 0 && <span className="bo__pill bo__pill--active bo__pill--inline">Em vigor</span>}
                  </td>
                  <td data-label="Desde">{t.default ? 'padrão do código' : formatDateTime(t.at)}</td>
                  <td data-label="Mudanças">
                    {changes.length ? changes.map((c) => `${aiFeatureLabel(c.feature)} ${c.from} → ${c.to}`).join(' · ') : <span className="bo__muted">—</span>}
                  </td>
                  <td data-label="Motivo">{t.note || <span className="bo__muted">—</span>}</td>
                </tr>
              )
            })}
          </tbody>
        </table>
      </div>
    </details>
  )
}

/** Detalhe por mês (CR-15), recolhido: a tabela de cima já soma o período. */
function MonthlyCard({ items }) {
  if (!items.length) return null
  return (
    <details className="bo-fold">
      <summary className="bo-fold__summary">Custo por mês</summary>
      <div className="bo__tablewrap bo-fold__body">
        <table className="bo__table bo__table--cards" aria-label="Calibração por mês">
          <thead>
            <tr>
              <th>Mês</th>
              <th>Funcionalidade</th>
              <th className="num">Créditos</th>
              <th className="num">Chamadas</th>
              <th className="num">Custo real</th>
              <th className="num">Por crédito</th>
            </tr>
          </thead>
          <tbody>
            {items.map((r) => (
              <tr key={`${r.period}-${r.feature}`}>
                <td data-label="Mês">{periodLabel(r.period)}</td>
                <td data-primary>{aiFeatureLabel(r.feature)}</td>
                <td data-label="Créditos" className="num">
                  {formatCredits(r.credits)}
                </td>
                <td data-label="Chamadas" className="num">
                  {formatCredits(r.calls)}
                </td>
                <td data-label="Custo real" className="num">
                  {formatUSD(r.cost_micro_usd)}
                </td>
                <td data-label="Por crédito" className="num">
                  {r.credits > 0 ? formatUSDPerCredit(r.micro_usd_per_credit) : '—'}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </details>
  )
}
