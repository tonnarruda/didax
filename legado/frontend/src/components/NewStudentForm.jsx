import { useState } from 'react'

import { createStudent } from '../api/students.js'
import { Field, ModalFeedback, Spinner } from './ui.jsx'
import './Enrollment.css'

const EMPTY = { name: '', registrationCode: '', email: '' }

/**
 * Cadastro de aluno novo (SPEC-025 AL-01 a AL-03): nome, código de matrícula
 * e e-mail. Homônimo na escola: mostra quem já existe e pede para escolher
 * entre usar o cadastro existente (onPick) ou cadastrar outra pessoa.
 */
export default function NewStudentForm({ onCreated, onPick, onCancel, submitLabel = 'Cadastrar aluno' }) {
  const [form, setForm] = useState(EMPTY)
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)
  const [candidates, setCandidates] = useState(null)
  const set = (k) => (e) => setForm((f) => ({ ...f, [k]: e.target.value }))

  const save = async (confirmDuplicate) => {
    setBusy(true)
    setFeedback(null)
    try {
      const created = await createStudent({
        name: form.name.trim(), registrationCode: form.registrationCode.trim(), email: form.email.trim(), confirmDuplicate,
      })
      setForm(EMPTY)
      setCandidates(null)
      onCreated(created)
    } catch (err) {
      if (err.code === 'possible_duplicate') setCandidates(err.candidates ?? [])
      else setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const submit = (e) => {
    e.preventDefault()
    save(false)
  }

  return (
    <form className="enr-new" onSubmit={submit} noValidate>
      <ModalFeedback feedback={feedback} onDismiss={() => setFeedback(null)} />
      <Field label="Nome completo" htmlFor="new-student-name">
        <input id="new-student-name" className="input" value={form.name} onChange={set('name')} maxLength={120} required autoFocus
          disabled={Boolean(candidates)} />
      </Field>
      <div className="enr-new__pair">
        <Field label="Código de matrícula" htmlFor="new-student-code" hint="Opcional. Único na escola.">
          <input id="new-student-code" className="input" value={form.registrationCode} onChange={set('registrationCode')} maxLength={40}
            disabled={Boolean(candidates)} />
        </Field>
        <Field label="E-mail" htmlFor="new-student-email" hint="Opcional. Vira o login do aluno.">
          <input id="new-student-email" className="input" type="email" value={form.email} onChange={set('email')}
            disabled={Boolean(candidates)} />
        </Field>
      </div>

      {candidates && (
        <div className="enr-dup" role="alert">
          <p className="enr-dup__title">Já existe aluno com esse nome na escola</p>
          <p className="enr-dup__text">Confira se é a mesma pessoa antes de cadastrar outra vez.</p>
          <ul className="enr-dup__list">
            {candidates.map((c) => (
              <li key={c.id} className="enr-dup__row">
                <span className="enr-row__info">
                  <strong>{c.name}</strong>
                  <span>{[c.registration_code && `Código ${c.registration_code}`, c.enrollment?.class_name ?? 'Sem turma', c.email].filter(Boolean).join(' · ')}</span>
                </span>
                {onPick && (
                  <button type="button" className="btn btn--ghost enr-row__action" onClick={() => onPick(c)}>É este aluno</button>
                )}
              </li>
            ))}
          </ul>
          <div className="enr-new__actions">
            <button type="button" className="btn btn--ghost" disabled={busy} onClick={() => setCandidates(null)}>Corrigir o nome</button>
            <button type="button" className="btn btn--primary" disabled={busy} onClick={() => save(true)}>
              {busy ? <Spinner /> : null} É outra pessoa, cadastrar
            </button>
          </div>
        </div>
      )}

      {!candidates && (
        <div className="enr-new__actions">
          {onCancel && <button type="button" className="btn btn--ghost" disabled={busy} onClick={onCancel}>Voltar</button>}
          <button type="submit" className="btn btn--primary" disabled={busy || form.name.trim().length < 2}>
            {busy ? <Spinner /> : null} {submitLabel}
          </button>
        </div>
      )}
    </form>
  )
}
