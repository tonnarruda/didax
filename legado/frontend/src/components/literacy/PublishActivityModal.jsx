import { useState } from 'react'

import { listClasses } from '../../api/classes.js'
import * as api from '../../api/literacy.js'
import { useAsync } from '../../hooks/useAsync.js'
import { ENEM_RUBRIC_ID, activityFormErrors, activityPayload } from '../../lib/literacy.js'
import { Banner, Modal } from '../ui.jsx'
import InterventionLinkField from './InterventionLinkField.jsx'

/**
 * Publica uma proposta aprovada para turmas (SPEC-023 Entrega D): turmas,
 * forma de entrega, prazo e reescritas. A versão da rubrica fica fixa aqui.
 */
export default function PublishActivityModal({ prompt, onClose, onPublished }) {
  const classes = useAsync((signal) => listClasses(signal))
  const isEnem = prompt.rubric_id === ENEM_RUBRIC_ID
  const [form, setForm] = useState({ class_ids: [], modes: ['digital'], due_at: '', allow_late: false, max_rewrites: '1', time_limit_minutes: '' })
  const [busy, setBusy] = useState(false)
  const [intervention, setIntervention] = useState('')
  const [error, setError] = useState('')
  const errs = activityFormErrors(form)
  const toggle = (k, v) => setForm({ ...form, [k]: form[k].includes(v) ? form[k].filter((x) => x !== v) : [...form[k], v] })

  const submit = async () => {
    if (errs.length) return
    setBusy(true)
    setError('')
    try {
      onPublished(await api.createActivity({ ...activityPayload(form, prompt.id), intervention_id: intervention || undefined }))
    } catch (err) {
      setError(err.userMessage || err.message)
      setBusy(false)
    }
  }

  return (
    <Modal
      title={`Publicar “${prompt.title}”`}
      onClose={busy ? () => {} : onClose}
      footer={
        <>
          <button type="button" className="btn btn--ghost" onClick={onClose} disabled={busy}>
            Cancelar
          </button>
          <button type="button" className="btn btn--primary" onClick={submit} disabled={busy || errs.length > 0}>
            {busy ? 'Publicando…' : 'Publicar para os alunos'}
          </button>
        </>
      }
    >
      {error && <Banner tone="error">{error}</Banner>}
      <fieldset className="lit-fieldset">
        <legend className="field__label">Turmas</legend>
        {(classes.data?.items ?? []).map((c) => (
          <label key={c.id} className="lit-check">
            <input type="checkbox" checked={form.class_ids.includes(c.id)} onChange={() => toggle('class_ids', c.id)} />
            <span>
              {c.name} {c.grade ? `· ${c.grade}` : ''}
            </span>
          </label>
        ))}
        {classes.loading && <p className="lit-muted">Carregando turmas…</p>}
        {!classes.loading && !(classes.data?.items ?? []).length && <p className="lit-muted">Você ainda não tem turmas.</p>}
      </fieldset>
      <InterventionLinkField classIds={form.class_ids} kind={isEnem ? 'enem' : 'redacao'} value={intervention} onChange={setIntervention} />
      <fieldset className="lit-fieldset">
        <legend className="field__label">Forma de entrega</legend>
        <label className="lit-check">
          <input type="checkbox" checked={form.modes.includes('digital')} onChange={() => toggle('modes', 'digital')} />
          <span>Digitada no Didax</span>
        </label>
        <label className="lit-check">
          <input type="checkbox" checked={form.modes.includes('handwritten')} onChange={() => toggle('modes', 'handwritten')} />
          <span>Manuscrita (foto ou PDF)</span>
        </label>
      </fieldset>
      <div className="lit-crit__row">
        <label className="field lit-crit__name">
          <span className="field__label">Prazo (opcional)</span>
          <input className="input" type="datetime-local" value={form.due_at} onChange={(e) => setForm({ ...form, due_at: e.target.value })} />
        </label>
        <label className="field lit-crit__weight">
          <span className="field__label">Reescritas</span>
          <select className="select" value={form.max_rewrites} onChange={(e) => setForm({ ...form, max_rewrites: e.target.value })}>
            {['0', '1', '2', '3'].map((n) => (
              <option key={n} value={n}>
                {n}
              </option>
            ))}
          </select>
        </label>
      </div>
      {isEnem && (
        <label className="field lit-crit__weight">
          <span className="field__label">Tempo de prova (min)</span>
          <input
            className="input"
            inputMode="numeric"
            placeholder="sem tempo"
            value={form.time_limit_minutes}
            onChange={(e) => setForm({ ...form, time_limit_minutes: e.target.value.replace(/\D/g, '').slice(0, 3) })}
          />
          <span className="field__hint">Simulado: o relógio começa quando o aluno abre a redação (até 180 min).</span>
        </label>
      )}
      <label className="lit-check">
        <input type="checkbox" checked={form.allow_late} onChange={(e) => setForm({ ...form, allow_late: e.target.checked })} />
        <span>Aceitar entrega depois do prazo (marcada como atrasada)</span>
      </label>
      {errs.length > 0 && (
        <ul className="lit-errors" aria-live="polite">
          {errs.map((e) => (
            <li key={e}>{e}</li>
          ))}
        </ul>
      )}
    </Modal>
  )
}
