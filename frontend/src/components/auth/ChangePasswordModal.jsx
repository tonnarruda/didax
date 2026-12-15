import { useState } from 'react'

import * as auth from '../../api/auth.js'
import { useSession } from '../../app/session.jsx'
import { describeError } from '../../lib/errors.js'
import { confirmError, passwordError } from '../../lib/password.js'
import { Banner, Button, Modal } from '../ui'
import { PasswordField } from './PasswordField.jsx'

/** Trocar senha (SPEC-002 FR-18): as outras sessões do usuário caem; esta continua. */
export function ChangePasswordModal({ open, onClose }) {
  const session = useSession()
  const empty = { current: '', next: '', confirm: '' }
  const [form, setForm] = useState(empty)
  const [touched, setTouched] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)
  const [done, setDone] = useState(false)

  const errors = {
    current: form.current ? '' : 'Informe a senha atual.',
    next: passwordError(form.next, session.user?.email),
    confirm: confirmError(form.next, form.confirm),
  }
  // Campos marcados pelo 422 do backend (senha atual incorreta, senha fraca).
  const server = error?.fields ?? {}
  const shown = {
    current: (touched && errors.current) || server.currentPassword || '',
    next: (touched && errors.next) || server.newPassword || '',
    confirm: touched ? errors.confirm : '',
  }

  const close = () => {
    setForm(empty)
    setTouched(false)
    setError(null)
    setDone(false)
    onClose()
  }

  const submit = async (e) => {
    e.preventDefault()
    setTouched(true)
    if (errors.current || errors.next || errors.confirm) return
    setBusy(true)
    setError(null)
    try {
      await auth.changePassword(session.api, form.current, form.next)
      setDone(true)
      setForm(empty)
      setTouched(false)
    } catch (err) {
      setError(describeError(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      open={open}
      title="Trocar senha"
      description="Os outros aparelhos em que você entrou vão pedir a senha nova."
      onClose={close}
      size="sm"
      dismissable={!busy}
      footer={
        done ? (
          <Button variant="primary" onClick={close}>
            Fechar
          </Button>
        ) : (
          <>
            <Button onClick={close} disabled={busy}>
              Cancelar
            </Button>
            <Button variant="primary" type="submit" form="change-password" loading={busy}>
              Trocar senha
            </Button>
          </>
        )
      }
    >
      {done ? (
        <Banner tone="success" title="Senha trocada." />
      ) : (
        <form id="change-password" className="auth__form" onSubmit={submit} noValidate>
          {error && error.kind !== 'invalid' && <Banner tone={error.tone} title={error.title}>{error.message}</Banner>}
          <PasswordField label="Senha atual" autoComplete="current-password" value={form.current} error={shown.current} onChange={(e) => (setForm({ ...form, current: e.target.value }), setError(null))} />
          <PasswordField label="Senha nova" autoComplete="new-password" hint="Pelo menos 8 caracteres. Não use o seu e-mail." value={form.next} error={shown.next} onChange={(e) => (setForm({ ...form, next: e.target.value }), setError(null))} />
          <PasswordField label="Repita a senha nova" autoComplete="new-password" value={form.confirm} error={shown.confirm} onChange={(e) => setForm({ ...form, confirm: e.target.value })} />
        </form>
      )}
    </Modal>
  )
}
