import { useState, type FormEvent } from 'react'
import { Navigate, useLocation } from 'react-router-dom'
import { Button, FormField } from '@/components'
import { errorMessage } from '@/services/errors'
import { useAuth } from './AuthProvider'

/** Login exclusivo para pessoas da DIDAX (§6). Conta de escola não entra aqui. */
export function LoginPage() {
  const { operator, login } = useAuth()
  const location = useLocation()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState<string>()
  const [busy, setBusy] = useState(false)

  if (operator) {
    const from = (location.state as { from?: string } | null)?.from ?? '/'
    return <Navigate to={from} replace />
  }

  async function submit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError(undefined)
    try {
      await login(email.trim(), password)
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="login">
      <form className="login__card" onSubmit={submit} noValidate>
        <img src="/didax-logo.png" alt="DIDAX" className="login__logo" />
        <h1 className="login__title">Backoffice</h1>
        <p className="login__subtitle">Acesso restrito à equipe DIDAX.</p>
        <FormField label="E-mail" required>
          <input className="input" type="email" autoComplete="username" value={email} onChange={(e) => setEmail(e.target.value)} />
        </FormField>
        <FormField label="Senha" required>
          <input className="input" type="password" autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} />
        </FormField>
        {error && (
          <p className="field__error" role="alert">
            {error}
          </p>
        )}
        <Button type="submit" variant="primary" busy={busy} disabled={!email || !password}>
          Entrar
        </Button>
      </form>
    </div>
  )
}
