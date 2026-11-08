import { useEffect, useState } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'

import { acceptInvite, inspectInvite } from '../api/invites.js'
import { ErrorCode } from '../api/client.js'
import Logo from '../components/Logo.jsx'
import {
  INVALID_INVITE_MESSAGE,
  LOGIN_AFTER_INVITE,
  MIN_PASSWORD_LENGTH,
  parseInviteToken,
  validateNewPassword,
} from '../lib/invite.js'
import '../components/ui.css'
import './LoginPage.css'

/**
 * Tela do link de convite (SPEC-015 IV-11, IV-12): mostra a quem pertence o
 * convite, pede a senha e leva ao login. O token vem do fragmento da URL.
 *
 * A chave pelo fragmento reinicia a tela quando outro link é aberto na mesma
 * aba: trocar só o `#token=` não desmonta a rota.
 */
export default function InviteAcceptPage() {
  const { hash } = useLocation()
  return <InviteForm key={hash} token={parseInviteToken(hash)} />
}

function InviteForm({ token }) {
  const navigate = useNavigate()
  const [state, setState] = useState(token ? 'loading' : 'invalid')
  const [invite, setInvite] = useState(null)
  const [password, setPassword] = useState('')
  const [confirm, setConfirm] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    if (!token) return undefined
    const controller = new AbortController()
    inspectInvite(token, controller.signal)
      .then((data) => {
        setInvite(data)
        setState('ready')
      })
      .catch((err) => {
        if (err?.name === 'AbortError') return
        if (err?.code === ErrorCode.notFound) {
          setState('invalid')
        } else {
          setError(err?.userMessage || 'Não foi possível abrir o convite.')
          setState('error')
        }
      })
    return () => controller.abort()
  }, [token])

  const submit = async (event) => {
    event.preventDefault()
    const problem = validateNewPassword(password, confirm)
    if (problem) {
      setError(problem)
      return
    }
    setBusy(true)
    setError('')
    try {
      await acceptInvite(token, password)
      navigate(LOGIN_AFTER_INVITE, { replace: true, state: { login: invite?.login } })
    } catch (err) {
      if (err?.code === ErrorCode.notFound) {
        setState('invalid')
      } else {
        setError(err?.userMessage || 'Não foi possível definir a senha.')
      }
    } finally {
      setBusy(false)
    }
  }

  if (state === 'loading') {
    return (
      <div className="login">
        <div className="login__card" aria-busy="true">
          <Logo />
          <p className="login__lead">Abrindo o convite…</p>
        </div>
      </div>
    )
  }

  if (state === 'invalid' || state === 'error') {
    return (
      <div className="login">
        <div className="login__card">
          <Logo />
          <h1 className="login__title">Convite</h1>
          <p className="login__error" role="alert">
            {state === 'invalid' ? INVALID_INVITE_MESSAGE : error}
          </p>
          <Link className="btn btn--ghost login__submit" to="/login">
            Ir para o login
          </Link>
        </div>
      </div>
    )
  }

  return (
    <div className="login">
      <form className="login__card" onSubmit={submit} noValidate>
        <Logo />
        <h1 className="login__title">Crie sua senha</h1>
        <p className="login__lead">
          Olá, <strong className="invite__name">{invite.name}</strong>
          {invite.school_name ? ` — ${invite.school_name}` : ''}.
        </p>
        <div className="invite__login">
          <span>Seu login de acesso</span>
          <code data-testid="invite-login">{invite.login}</code>
          <small>Anote: você vai usar este login para entrar.</small>
        </div>
        {error && (
          <p className="login__error" role="alert">
            {error}
          </p>
        )}
        <label className="login__field" htmlFor="invite-password">
          Nova senha
          <input
            id="invite-password"
            type="password"
            autoComplete="new-password"
            minLength={MIN_PASSWORD_LENGTH}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
          />
        </label>
        <label className="login__field" htmlFor="invite-confirm">
          Repita a senha
          <input
            id="invite-confirm"
            type="password"
            autoComplete="new-password"
            value={confirm}
            onChange={(e) => setConfirm(e.target.value)}
            required
          />
        </label>
        <p className="login__hint">Pelo menos {MIN_PASSWORD_LENGTH} caracteres.</p>
        <button className="btn btn--primary login__submit" type="submit" disabled={busy}>
          {busy ? 'Salvando…' : 'Salvar senha'}
        </button>
      </form>
    </div>
  )
}
