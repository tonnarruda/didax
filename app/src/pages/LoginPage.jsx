import { useState } from 'react'
import AuthLayout from '../components/AuthLayout.jsx'
import { IconAlert, IconEye, IconEyeOff } from '../components/icons/Icons.jsx'
import { request } from '../api/client.js'
import { loginErrorMessage } from '../lib/loginError.js'

function IconInfo() {
  return (
    <svg viewBox="0 0 20 20" width="16" height="16" fill="none" stroke="currentColor" strokeWidth="1.6" aria-hidden="true">
      <circle cx="10" cy="10" r="7.5" />
      <path d="M10 9v4.5M10 6.5v.01" strokeLinecap="round" />
    </svg>
  )
}

export default function LoginPage({ host, onLogged, notice }) {
  const [login, setLogin] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [showPassword, setShowPassword] = useState(false)
  const schoolName = host.school?.name
  const isAdmin = host.kind === 'admin'
  const invited = new URLSearchParams(window.location.search).get('convite') === 'ok'

  async function submit(event) {
    event.preventDefault()
    setBusy(true)
    setError('')
    try {
      await request('/v1/auth/login', { method: 'POST', body: { login, password } })
      await onLogged()
    } catch (err) {
      setError(loginErrorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <AuthLayout>
      <form className="login__form" onSubmit={submit}>
        <h1 className="login__title">{isAdmin ? 'Suporte Didax' : 'Entrar no Didax'}</h1>
        <p className="login__lead">
          {isAdmin
            ? 'Entre com a conta da equipe Didax para analisar uma escola.'
            : schoolName
              ? `Acesse ${schoolName} com o e-mail ou usuário fornecido pela escola.`
              : 'Acesse com o e-mail ou usuário fornecido pela sua escola.'}
        </p>
        {invited ? <p className="login__notice" role="status">Senha criada. Entre com o seu login.</p> : null}
        {notice ? (
          <p className="login__error" role="alert">
            <IconAlert aria-hidden="true" />
            <span>{notice}</span>
          </p>
        ) : null}
        {error ? (
          <p className="login__error" role="alert">
            <IconAlert aria-hidden="true" />
            <span>{error}</span>
          </p>
        ) : null}
        <label className="login__field" htmlFor="login">
          E-mail ou usuário
          <input
            id="login"
            type="text"
            autoCapitalize="none"
            autoCorrect="off"
            spellCheck={false}
            autoComplete="username"
            placeholder="seu.nome@escola.com.br"
            value={login}
            onChange={(event) => setLogin(event.target.value)}
            required
          />
        </label>
        <div className="login__field">
          <label htmlFor="password">Senha</label>
          <div className="login__password">
            <input
              id="password"
              type={showPassword ? 'text' : 'password'}
              autoComplete="current-password"
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              required
            />
            <button
              type="button"
              className="login__reveal"
              onClick={() => setShowPassword((value) => !value)}
              aria-label={showPassword ? 'Ocultar senha' : 'Mostrar senha'}
              aria-pressed={showPassword}
            >
              {showPassword ? <IconEyeOff /> : <IconEye />}
            </button>
          </div>
        </div>
        <button className="btn btn--primary login__submit" type="submit" disabled={busy}>
          {busy ? <span className="login__spinner" aria-hidden="true" /> : null}
          {busy ? 'Entrando…' : 'Entrar'}
        </button>
        <p className="login__help">
          <IconInfo />
          <span>Não recebeu o acesso? Fale com a coordenação da sua escola.</span>
        </p>
      </form>
    </AuthLayout>
  )
}
