import { useEffect, useId, useState } from 'react'

import { IconDownload } from '../components/icons/Icons.jsx'
import { downloadFairUseCsv, getFairUse, setFairUseThreshold } from './api.js'
import { ROLE_LABEL, fairUseFeatures, fairUseOver, formatCount, formatUSD, parseFairUseUSD, periodLabel } from './format.js'

/**
 * Uso justo de IA (SPEC-022 UJ-02, UJ-03): quem passou do limite de custo real
 * no mês, o custo de cada pessoa e de cada escola, e o CSV para a calibração
 * do preço. Só informa: o piloto fica em modo sombra (UJ-01).
 */
export default function FairUseTab() {
  const uid = useId()
  const [period, setPeriod] = useState('')
  const [data, setData] = useState(null)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [limit, setLimit] = useState('')
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    let alive = true
    getFairUse(period)
      .then((d) => {
        if (!alive) return
        setData(d)
        setLimit(String(d.threshold_micro_usd / 1e6).replace('.', ','))
        setError('')
      })
      .catch((err) => alive && setError(err.message))
    return () => {
      alive = false
    }
  }, [period])

  if (error && !data)
    return (
      <p className="bo__alert" role="alert">
        {error}
      </p>
    )
  if (!data) return <p className="bo__muted">Carregando…</p>

  const over = fairUseOver(data.people)
  const saveLimit = async (e) => {
    e.preventDefault()
    setNotice('')
    const usd = parseFairUseUSD(limit)
    if (Number.isNaN(usd)) {
      setError('Limite do alerta: de US$ 1 a US$ 10.000 por mês (ex.: 15 ou 15,50).')
      return
    }
    setBusy(true)
    setError('')
    try {
      const d = await setFairUseThreshold(usd)
      setData(d)
      setNotice('Limite do alerta salvo.')
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }
  const exportCsv = async () => {
    setError('')
    try {
      await downloadFairUseCsv(data.period)
    } catch (err) {
      setError(err.message)
    }
  }

  return (
    <>
      <div className="bo-toolbar">
        <label className="sr-only" htmlFor={`${uid}-period`}>
          Mês
        </label>
        <select id={`${uid}-period`} className="select" value={data.period} onChange={(e) => setPeriod(e.target.value)}>
          {data.periods.map((p) => (
            <option key={p} value={p}>
              {periodLabel(p)}
              {p === data.periods[0] ? ' (atual)' : ''}
            </option>
          ))}
        </select>
        <form className="bo-inline-form" onSubmit={saveLimit} aria-label="Limite do alerta">
          <label className="bo-inline-form__label" htmlFor={`${uid}-limit`}>
            Alerta acima de US$
          </label>
          <input
            id={`${uid}-limit`}
            className="input bo-inline-form__input"
            inputMode="decimal"
            value={limit}
            onChange={(e) => setLimit(e.target.value)}
            disabled={busy}
            aria-describedby={`${uid}-limit-hint`}
          />
          <span id={`${uid}-limit-hint`} className="sr-only">
            Custo real por pessoa no mês, para todas as escolas. Padrão: US$ 15.
          </span>
          <button className="btn btn--ghost" type="submit" disabled={busy}>
            {busy ? 'Salvando…' : 'Salvar'}
          </button>
        </form>
        <button type="button" className="btn btn--ghost" onClick={exportCsv} disabled={data.people.length === 0}>
          <IconDownload aria-hidden="true" /> Exportar CSV
        </button>
      </div>
      {notice && (
        <p className="bo__ok" role="status">
          {notice}
        </p>
      )}
      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}

      <p className={over.length ? 'bo__warn' : 'bo-section__sub'} aria-label="Acima do limite" role="region">
        {over.length
          ? `${over.length === 1 ? '1 pessoa passou' : `${over.length} pessoas passaram`} de ${formatUSD(data.threshold_micro_usd)} em ${periodLabel(data.period)}: ${over.map((p) => p.name).join(', ')}. `
          : `Ninguém passou de ${formatUSD(data.threshold_micro_usd)} em ${periodLabel(data.period)}. `}
        Só avisa: as escolas do piloto ficam em modo sombra e nunca são bloqueadas por isso.
      </p>

      <section className="bo-section" aria-labelledby={`${uid}-people`}>
        <div className="bo-section__head">
          <h2 id={`${uid}-people`} className="bo-section__title">
            Custo real por pessoa
          </h2>
          <span className="bo-section__sub">
            {formatUSD(data.cost_micro_usd)} em {formatCount(data.calls)} chamada(s); quem passou do limite vem primeiro
          </span>
        </div>
        {data.people.length === 0 ? (
          <p className="bo__empty bo__empty--inline">Nenhum uso de IA neste mês.</p>
        ) : (
          <div className="bo__tablewrap">
            <table className="bo__table bo__table--cards" aria-label="Custo por pessoa">
              <thead>
                <tr>
                  <th>Pessoa</th>
                  <th>Escola</th>
                  <th className="num">Custo real</th>
                  <th>Onde gastou</th>
                </tr>
              </thead>
              <tbody>
                {data.people.map((p) => (
                  <tr key={`${p.school_id}/${p.user_id}`} className={p.over ? 'bo__row--alert' : undefined}>
                    <td data-primary>
                      <span className="bo__strong">{p.name}</span>
                      {p.role && <div className="bo__muted">{ROLE_LABEL[p.role] ?? p.role}</div>}
                    </td>
                    <td data-label="Escola">{p.school_name}</td>
                    <td className="num" data-label="Custo real">
                      {formatUSD(p.cost_micro_usd)}
                      <span className="bo__cell-sub">{formatCount(p.calls)} chamada(s)</span>
                    </td>
                    <td data-label="Onde gastou">{fairUseFeatures(p.features)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </>
  )
}
