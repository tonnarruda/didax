import { useCallback, useEffect, useId, useState } from 'react'

import { getPriceTable, savePriceTable } from './api.js'
import { FLUENCY_ADDON, MODULE_PACKAGES, formatDateTime } from './format.js'
import { AI_SHARE_LIMIT_PCT, centsInput, creditCost, formatBRL, formatBRLFine, parseBRL, tableAIShare } from './proposals.js'

function formFrom(t) {
  return {
    levels: Object.fromEntries(MODULE_PACKAGES.map((p) => [p.id, centsInput(t.levels?.[p.id] ?? 0)])),
    letramento: centsInput(t.letramento),
    credits: String(t.credits_per_teacher ?? 0),
    rate: centsInput(t.brl_per_usd_cents),
  }
}

/**
 * Tabela de preços do Didax, por professor por mês. A proposta por professor
 * tira o valor daqui; mudar a tabela não muda proposta enviada (ela guarda o
 * preço da época), e o rascunho pega o preço novo ao ser salvo de novo. Ao
 * lado de cada preço, quanto a IA pode custar com a franquia toda usada.
 */
export default function PriceTableTab() {
  const uid = useId()
  const [table, setTable] = useState(null)
  const [form, setForm] = useState(null)
  const [errors, setErrors] = useState({})
  const [error, setError] = useState('')
  const [saved, setSaved] = useState(false)
  const [busy, setBusy] = useState(false)

  const load = useCallback(() => {
    getPriceTable()
      .then((t) => {
        setTable(t)
        setForm(formFrom(t))
      })
      .catch((err) => setError(err.message))
  }, [])
  useEffect(load, [load])

  if (error && !table)
    return (
      <p className="bo__alert" role="alert">
        {error}
      </p>
    )
  if (!form) return <p className="bo__muted">Carregando…</p>

  const credits = Number(form.credits) || 0
  const rate = parseBRL(form.rate)
  const cost = creditCost(credits, rate)
  const share = (text) => {
    const pct = tableAIShare(parseBRL(text), credits, Number.isNaN(rate) ? 0 : rate)
    if (pct === null || Number.isNaN(pct)) return 'Sem preço: a proposta por professor não pode ser enviada.'
    return `IA até ${pct}% do preço com a franquia toda usada${pct > AI_SHARE_LIMIT_PCT ? `, acima do limite de ${AI_SHARE_LIMIT_PCT}%` : ''}.`
  }
  const over = (text) => (tableAIShare(parseBRL(text), credits, rate) ?? 0) > AI_SHARE_LIMIT_PCT

  const submit = async (e) => {
    e.preventDefault()
    const found = {}
    const levels = {}
    for (const p of MODULE_PACKAGES) {
      const v = parseBRL(form.levels[p.id])
      if (Number.isNaN(v)) found[p.id] = 'Use um valor como 80,00.'
      levels[p.id] = v
    }
    const letramento = parseBRL(form.letramento)
    if (Number.isNaN(letramento)) found.letramento = 'Use um valor como 20,00.'
    if (!/^\d+$/.test(form.credits) || credits > 10000) found.credits = 'De 0 a 10.000 créditos.'
    if (Number.isNaN(rate) || rate < 100 || rate > 5000) found.rate = 'De R$ 1,00 a R$ 50,00.'
    setErrors(found)
    setSaved(false)
    setError('')
    if (Object.keys(found).length) return
    setBusy(true)
    try {
      const next = await savePriceTable({ version: table.version, levels, letramento, credits_per_teacher: credits, brl_per_usd_cents: rate })
      setTable(next)
      setForm(formFrom(next))
      setSaved(true)
    } catch (err) {
      setError(err.status === 409 ? 'Outra pessoa salvou a tabela antes de você. Recarregue para ver os valores atuais.' : err.message)
    } finally {
      setBusy(false)
    }
  }

  const money = (key, label, value, onChange, hint, warn) => {
    const id = `${uid}-${key}`
    const note = errors[key] || hint
    return (
      <div className={`field${errors[key] ? ' field--error' : ''}`} key={key}>
        <label className="field__label" htmlFor={id}>
          {label}
        </label>
        <div className="bo-prop__money">
          <span aria-hidden="true">R$</span>
          <input id={id} className="input" inputMode="decimal" placeholder="0,00" value={value} onChange={(e) => onChange(e.target.value)} aria-invalid={errors[key] ? 'true' : undefined} aria-describedby={note ? `${id}-note` : undefined} />
        </div>
        {note && (
          <span id={`${id}-note`} className={errors[key] ? 'field__error' : warn ? 'field__hint bo-prop__hint--warn' : 'field__hint'}>
            {note}
          </span>
        )}
      </div>
    )
  }

  return (
    <form className="bo__card bo__schoolform bo-prop__prices" onSubmit={submit} noValidate aria-label="Tabela de preços">
      {saved && (
        <p className="bo__ok" role="status">
          Tabela salva. Rascunhos pegam o preço novo quando forem salvos; propostas enviadas continuam com o preço delas.
        </p>
      )}
      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}
      <fieldset>
        <legend>Preço por professor, por mês</legend>
        <p className="bo__muted bo-prop__lead">Cada nível inclui os anteriores. O {FLUENCY_ADDON.label} é somado ao nível quando entra na proposta.</p>
        <div className="bo__grid">
          {MODULE_PACKAGES.map((p) =>
            money(p.id, p.label, form.levels[p.id], (v) => setForm((f) => ({ ...f, levels: { ...f.levels, [p.id]: v } })), share(form.levels[p.id]), over(form.levels[p.id])),
          )}
          {money('letramento', `${FLUENCY_ADDON.label} (vendido à parte)`, form.letramento, (v) => setForm((f) => ({ ...f, letramento: v })), 'Somado ao preço do nível, por professor.')}
        </div>
      </fieldset>
      <fieldset>
        <legend>Franquia de IA</legend>
        <div className="bo__grid">
          <div className={`field${errors.credits ? ' field--error' : ''}`}>
            <label className="field__label" htmlFor={`${uid}-credits`}>
              Créditos por professor, por mês
            </label>
            <input id={`${uid}-credits`} className="input" inputMode="numeric" value={form.credits} onChange={(e) => setForm((f) => ({ ...f, credits: e.target.value.replace(/\D/g, '') }))} aria-describedby={`${uid}-credits-note`} aria-invalid={errors.credits ? 'true' : undefined} />
            <span id={`${uid}-credits-note`} className={errors.credits ? 'field__error' : 'field__hint'}>
              {errors.credits || 'Sugestão para propostas novas; cada proposta pode mudar.'}
            </span>
          </div>
          {money('rate', 'Câmbio de referência (por US$)', form.rate, (v) => setForm((f) => ({ ...f, rate: v })), 'Só para estimar o custo da IA. Não aparece para a escola.')}
          <div className="bo__wide bo-prop__cost" aria-live="polite">
            {cost ? (
              <>
                <span>
                  <strong>{formatBRLFine(cost.perCredit)}</strong> por crédito
                </span>
                <span>
                  <strong>{formatBRL(cost.perTeacher)}</strong> por professor/mês com {credits.toLocaleString('pt-BR')} {credits === 1 ? 'crédito' : 'créditos'} usados
                </span>
                <span className="bo-prop__costnote">Custo da IA para o Didax: US$ 0,02 por crédito × câmbio. Não aparece para a escola.</span>
              </>
            ) : (
              <span className="bo-prop__costnote">Informe o câmbio para ver o custo por crédito.</span>
            )}
          </div>
        </div>
      </fieldset>
      <div className="bo__formactions bo-prop__tableactions">
        <button className="btn btn--primary" type="submit" disabled={busy}>
          {busy ? 'Salvando…' : 'Salvar tabela'}
        </button>
        {table.updated_at && <span className="bo__muted">Atualizada em {formatDateTime(table.updated_at)}</span>}
      </div>
    </form>
  )
}
