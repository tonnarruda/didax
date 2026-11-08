import { useState } from 'react'
import { Navigate, useLocation, useNavigate } from 'react-router-dom'

import { login } from '../api/auth.js'
import Logo from '../components/Logo.jsx'
import { useAuth } from '../hooks/useAuth.jsx'
import { areaAllowedForRole, homePathForRole } from '../lib/session.js'
import { loginErrorMessage } from '../lib/loginError.js'
import '../components/ui.css'
import './LoginPage.css'

/** Credenciais de demonstração só no build de desenvolvimento (SPEC-015 LG-04). */
const SHOW_DEMO = import.meta.env.DEV === true

/** Tela de entrada. Papel e tenant vêm do diretório, não da URL. */
export default function LoginPage() {
  const { user, ready, refreshUser } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const fromInvite = new URLSearchParams(location.search).get('convite') === 'ok'
  const [email, setEmail] = useState(
    () => location.state?.login ?? (SHOW_DEMO && !fromInvite ? 'ana@escola.didax' : ''),
  )
  const [password, setPassword] = useState('')
  const [forgotOpen, setForgotOpen] = useState(false)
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
      setError(loginErrorMessage(err))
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
        {fromInvite && (
          <p className="login__notice" role="status">
            Senha criada. Agora entre com seu login e a nova senha.
          </p>
        )}
        {error && (
          <p className="login__error" role="alert">
            {error}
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
        {/* BACKLOG P0-7: sem e-mail no piloto, o caminho é o novo link de acesso. */}
        <button
          type="button"
          className="login__forgot"
          aria-expanded={forgotOpen}
          aria-controls="login-forgot-help"
          onClick={() => setForgotOpen((v) => !v)}
        >
          Esqueci minha senha
        </button>
        {forgotOpen && (
          <p id="login-forgot-help" className="login__notice" role="status">
            Fale com a coordenação da sua escola. Ela gera um novo link de acesso,
            e por ele você cria uma senha nova.
          </p>
        )}
        {SHOW_DEMO && (
          <p className="login__hint">
            Demonstração: ana@escola.didax, celia@escola.didax ou ana.beatriz@aluno.didax
            — senha <code>Didax!demo</code>.
          </p>
        )}
      </form>
    </div>
  )
}
