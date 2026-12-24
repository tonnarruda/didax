import { useState } from 'react'

import { operatorLogin } from '../api/admin.js'
import AuthLayout from '../components/AuthLayout.jsx'
import { IconAlert } from '../components/icons/Icons.jsx'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { loginErrorMessage } from '../lib/loginError.js'
import '../pages/LoginPage.css'

/** Entrada do operador: a mesma conta do backoffice. */
export default function AdminLogin({ notice, onEnter }) {
  useDocumentTitle('Admin')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const submit = async (event) => {
    event.preventDefault()
    setBusy(true)
    setError('')
    try {
      onEnter(await operatorLogin(email, password))
    } catch (err) {
      setError(loginErrorMessage(err))
      setBusy(false)
    }
  }

  return (
    <AuthLayout>
      <form className="login__form" onSubmit={submit}>
        <h1 className="login__title">Entrar como administrador</h1>
        <p className="login__lead">Use a mesma conta do backoffice da Didax.</p>
        {notice && !error && <p className="login__notice" role="status">{notice}</p>}
        {error && (
          <p className="login__error" role="alert">
            <IconAlert aria-hidden="true" />
            <span>{error}</span>
          </p>
        )}
        <label className="login__field" htmlFor="admin-email">
          E-mail
          <input id="admin-email" type="email" autoComplete="username" value={email} onChange={(e) => setEmail(e.target.value)} required />
        </label>
        <label className="login__field" htmlFor="admin-password">
          Senha
          <input
            id="admin-password"
            type="password"
            autoComplete="current-password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
          />
        </label>
        <button className="btn btn--primary login__submit" type="submit" disabled={busy}>
          {busy && <span className="login__spinner" aria-hidden="true" />}
          {busy ? 'Entrando…' : 'Entrar'}
        </button>
      </form>
    </AuthLayout>
  )
}
