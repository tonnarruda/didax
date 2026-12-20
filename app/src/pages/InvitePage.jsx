import { useEffect, useState } from 'react'
import AuthLayout from '../components/AuthLayout.jsx'
import { Banner, Button, Field } from '../components/ui.jsx'
import { request } from '../api/client.js'
import {
  INVALID_INVITE_MESSAGE,
  LOGIN_AFTER_INVITE,
  MIN_PASSWORD_LENGTH,
  parseInviteToken,
  validateNewPassword,
} from '../lib/invite.js'

export default function InvitePage({ host }) {
  const token = parseInviteToken(window.location.hash)
  const [state, setState] = useState(token ? 'loading' : 'invalid')
  const [invite, setInvite] = useState(null)
  const [password, setPassword] = useState('')
  const [confirm, setConfirm] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const schoolName = host?.school?.name

  useEffect(() => {
    if (!token) return undefined
    let cancelled = false
    request('/v1/auth/invites/inspect', { method: 'POST', body: { token } })
      .then((data) => {
        if (cancelled) return
        setInvite(data)
        setState('ready')
      })
      .catch((err) => {
        if (cancelled) return
        if (err.status === 404) {
          setState('invalid')
          return
        }
        setError(err.message || 'Não foi possível abrir o convite.')
        setState('error')
      })
    return () => {
      cancelled = true
    }
  }, [token])

  async function submit(event) {
    event.preventDefault()
    const problem = validateNewPassword(password, confirm)
    if (problem) {
      setError(problem)
      return
    }
    setBusy(true)
    setError('')
    try {
      await request('/v1/auth/invites/accept', { method: 'POST', body: { token, password } })
      try {
        await request('/v1/auth/logout', { method: 'POST', body: {} })
      } catch {
        void 0
      }
      window.location.assign(LOGIN_AFTER_INVITE)
    } catch (err) {
      if (err.status === 404) {
        setState('invalid')
      } else {
        setError(err.message || 'Não foi possível definir a senha.')
      }
    } finally {
      setBusy(false)
    }
  }

  return (
    <AuthLayout>
        {state === 'loading' ? <p className="login__lead">Abrindo o convite…</p> : null}
        {state === 'invalid' || state === 'error' ? (
          <>
            <h1 className="login__title">Convite</h1>
            <Banner tone="error">{state === 'invalid' ? INVALID_INVITE_MESSAGE : error}</Banner>
            <p className="lead">
              <a href="/">Ir para o login</a>
            </p>
          </>
        ) : null}
        {state === 'ready' ? (
          <>
            <h1 className="login__title">Crie sua senha</h1>
            <p className="login__lead">
              Olá, {invite.name}
              {invite.school_name || schoolName ? ` — ${invite.school_name || schoolName}` : ''}.
            </p>
            <p className="invite-login">
              <span>Seu login de acesso</span>
              <code>{invite.login}</code>
            </p>
            {error ? <Banner tone="error">{error}</Banner> : null}
            <form onSubmit={submit}>
              <Field
                id="invite-password"
                label="Nova senha"
                type="password"
                autoComplete="new-password"
                minLength={MIN_PASSWORD_LENGTH}
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                required
              />
              <Field
                id="invite-confirm"
                label="Repita a senha"
                type="password"
                autoComplete="new-password"
                value={confirm}
                onChange={(event) => setConfirm(event.target.value)}
                required
              />
              <p className="login__lead">Pelo menos {MIN_PASSWORD_LENGTH} caracteres.</p>
              <Button type="submit" block disabled={busy}>
                {busy ? 'Salvando…' : 'Salvar senha'}
              </Button>
            </form>
          </>
        ) : null}
    </AuthLayout>
  )
}
