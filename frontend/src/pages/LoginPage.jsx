import { useState } from 'react'
import { Navigate, useLocation, useNavigate } from 'react-router-dom'

import { login } from '../api/auth.js'
import { ErrorCode } from '../api/client.js'
import Logo from '../components/Logo.jsx'
import { useAuth } from '../hooks/useAuth.jsx'
import { areaAllowedForRole, homePathForRole } from '../lib/session.js'
import '../components/ui.css'
import './LoginPage.css'

/** Tela de entrada. Papel e tenant vêm do diretório, não da URL. */
export default function LoginPage() {
  const { user, ready, refreshUser } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const [email, setEmail] = useState('ana@escola.didax')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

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
      setError(
        err.code === ErrorCode.rateLimited
          ? 'Muitas tentativas com senha errada. Aguarde alguns minutos e tente de novo.'
          : err.userMessage || 'Não foi possível entrar.',
      )
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="login">
      <form className="login__card" onSubmit={submit}>
        <Logo />
        <h1 className="login__title">Entrar no Didax</h1>
        <p className="login__lead">
          Use a conta da escola. O papel (professor, coordenador ou aluno) vem do
          diretório, não da barra de endereço.
        </p>
        {error && (
          <p className="login__error" role="alert">
            {error}
          </p>
        )}
        <label className="login__field" htmlFor="login-email">
          E-mail
          <input
            id="login-email"
            type="email"
            autoComplete="username"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            required
          />
        </label>
        <label className="login__field" htmlFor="login-password">
          Senha
          <input
            id="login-password"
            type="password"
            autoComplete="current-password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
          />
        </label>
        <button className="btn btn--primary login__submit" type="submit" disabled={busy}>
          {busy ? 'Entrando…' : 'Entrar'}
        </button>
        {/* Só no ambiente local: em produção a senha demo é outra e não pode
            aparecer na tela de quem abre o login. */}
        {import.meta.env.DEV && (
          <p className="login__hint">
            Piloto: ana@escola.didax, celia@escola.didax ou ana.beatriz@aluno.didax
            — senha <code>Didax!demo</code>.
          </p>
        )}
      </form>
    </div>
  )
}
