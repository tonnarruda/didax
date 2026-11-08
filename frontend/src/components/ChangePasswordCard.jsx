import { useState } from 'react'

import { changePassword } from '../api/auth.js'
import { Banner, Field, Spinner } from './ui.jsx'

const EMPTY = { current: '', next: '', confirm: '' }
const MIN = 8

/**
 * Troca da própria senha (BACKLOG P0-7). Vale para todos os papéis, inclusive
 * aluno e coordenação, que veem o resto das Configurações em leitura.
 */
export default function ChangePasswordCard() {
  const [form, setForm] = useState(EMPTY)
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)

  const tooShort = form.next.length > 0 && form.next.length < MIN
  const mismatch = form.confirm.length > 0 && form.confirm !== form.next
  const canSubmit = form.current && form.next.length >= MIN && form.confirm === form.next && !busy

  const set = (key) => (e) => setForm((f) => ({ ...f, [key]: e.target.value }))

  const submit = async (event) => {
    event.preventDefault()
    if (!canSubmit) return
    setBusy(true)
    setFeedback(null)
    try {
      await changePassword(form.current, form.next)
      setForm(EMPTY)
      setFeedback({ tone: 'success', text: 'Senha alterada. Os outros aparelhos conectados foram desconectados.' })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  return (
    <form className="card module-card module-form settings-form" onSubmit={submit} aria-label="Alterar senha">
      <h2 className="settings-form__title">Alterar senha</h2>
      {feedback && (
        <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>
          {feedback.text}
        </Banner>
      )}
      <Field label="Senha atual" htmlFor="pwd-current">
        <input id="pwd-current" type="password" className="module-input" autoComplete="current-password" value={form.current} onChange={set('current')} />
      </Field>
      <Field label="Nova senha" htmlFor="pwd-next" hint="Pelo menos 8 caracteres" error={tooShort ? 'A senha precisa ter pelo menos 8 caracteres.' : undefined}>
        <input id="pwd-next" type="password" className="module-input" autoComplete="new-password" value={form.next} onChange={set('next')} />
      </Field>
      <Field label="Confirmar nova senha" htmlFor="pwd-confirm" error={mismatch ? 'As senhas não conferem.' : undefined}>
        <input id="pwd-confirm" type="password" className="module-input" autoComplete="new-password" value={form.confirm} onChange={set('confirm')} />
      </Field>
      <div>
        <button type="submit" className="btn btn--primary" disabled={!canSubmit}>
          {busy ? <Spinner /> : null} Alterar senha
        </button>
      </div>
    </form>
  )
}
