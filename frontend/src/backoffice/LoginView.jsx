import { useState } from 'react'
import { useNavigate } from 'react-router-dom'

import Logo from '../components/Logo.jsx'
import { login } from './api.js'
import '../pages/LoginPage.css'

/** Login do operador (BO-02). Conta criada pela CLI: didax-admin operator create. */
export default function LoginView() {
  const navigate = useNavigate()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const submit = async (event) => {
    event.preventDefault()
    setBusy(true)
    setError('')
    try {
      await login(email, password)
      // Todo login cai no Painel, venha de onde vier (BO-15).
      navigate('/backoffice/painel', { replace: true })
    } catch (err) {
      setError(err.status === 401 ? 'E-mail ou senha inválidos.' : err.message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="login">
      <form className="login__card" onSubmit={submit}>
        <Logo />
        <h1 className="login__title">Backoffice Didax</h1>
        <p className="login__lead">Acesso restrito à equipe Didax. As ações ficam registradas na auditoria.</p>
        {error && (
          <p className="login__error" role="alert">
            {error}
          </p>
        )}
        <label className="login__field" htmlFor="bo-email">
          E-mail
          <input id="bo-email" type="email" autoComplete="username" value={email} onChange={(e) => setEmail(e.target.value)} required />
        </label>
        <label className="login__field" htmlFor="bo-password">
          Senha
          <input
            id="bo-password"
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
      </form>
    </div>
  )
}
