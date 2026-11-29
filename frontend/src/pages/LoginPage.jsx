import { useState } from 'react'
import { Navigate, useLocation, useNavigate } from 'react-router-dom'

import { login } from '../api/auth.js'
import AuthLayout from '../components/AuthLayout.jsx'
import { IconAlert, IconEye, IconEyeOff } from '../components/icons/Icons.jsx'
import { useAuth } from '../hooks/useAuth.jsx'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { areaAllowedForRole, homePathForRole } from '../lib/session.js'
import { loginErrorMessage } from '../lib/loginError.js'
import '../components/ui.css'
import './LoginPage.css'

/** Login de demonstração pré-preenchido só no build de desenvolvimento (SPEC-015 LG-04). */
const SHOW_DEMO = import.meta.env.DEV === true

/** Tela de entrada. Papel e tenant vêm do diretório, não da URL. */
export default function LoginPage() {
  useDocumentTitle('Entrar')
  const { user, ready, refreshUser } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const fromInvite = new URLSearchParams(location.search).get('convite') === 'ok'
  const [email, setEmail] = useState(
    () => location.state?.login ?? (SHOW_DEMO && !fromInvite ? 'ana@escola.didax' : ''),
  )
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [showPassword, setShowPassword] = useState(false)

  if (!ready) return null
  if (user) {
    return <Navigate to={homePathForRole(user.role)} replace />
  }

  const submit = async (event) => {
    event.preventDefault()
    setBusy(true)
    setError('')
    try {
      const data = await login(email, password)
      refreshUser()
      const from = location.state?.from
      const dest = from && areaAllowedForRole(data.user.role, from.pathname)
        ? `${from.pathname}${from.search ?? ''}`
        : homePathForRole(data.user.role)
      navigate(dest, { replace: true })
    } catch (err) {
      setError(loginErrorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <AuthLayout>
      <form className="login__form" onSubmit={submit}>
        <h1 className="login__title">Entrar no Didax</h1>
        <p className="login__lead">Use o login e a senha que a sua escola enviou.</p>
        {fromInvite && (
          <p className="login__notice" role="status">
            Senha criada. Agora entre com seu login e a nova senha.
          </p>
        )}
        {error && (
          <p className="login__error" role="alert">
            <IconAlert aria-hidden="true" />
            <span>{error}</span>
          </p>
        )}
        <label className="login__field" htmlFor="login-email">
          E-mail ou usuário
          <input
            id="login-email"
            type="text"
            autoCapitalize="none"
            autoCorrect="off"
            spellCheck={false}
            autoComplete="username"
            placeholder="seu.nome@escola.com.br"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            required
          />
        </label>
        <div className="login__field">
          <label htmlFor="login-password">Senha</label>
          <div className="login__password">
            <input
              id="login-password"
              type={showPassword ? 'text' : 'password'}
              autoComplete="current-password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
            />
            <button
              type="button"
              className="login__reveal"
              onClick={() => setShowPassword((v) => !v)}
              aria-label={showPassword ? 'Ocultar senha' : 'Mostrar senha'}
              aria-pressed={showPassword}
            >
              {showPassword ? <IconEyeOff /> : <IconEye />}
            </button>
          </div>
        </div>
        <button className="btn btn--primary login__submit" type="submit" disabled={busy}>
          {busy && <span className="login__spinner" aria-hidden="true" />}
          {busy ? 'Entrando…' : 'Entrar'}
        </button>
        <p className="login__help">
          Esqueceu a senha ou não recebeu o acesso? Fale com a coordenação da sua escola.
        </p>
      </form>
    </AuthLayout>
  )
}
