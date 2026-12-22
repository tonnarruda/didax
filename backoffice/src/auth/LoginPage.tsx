import { useState, type FormEvent } from 'react'
import { Navigate, useLocation } from 'react-router-dom'
import { Button, Field } from '@/ui'
import { errorMessage } from '@/services/errors'
import { LayoutDashboardIcon, LockKeyholeIcon, ShieldCheckIcon, SparklesIcon } from '@/ui/icons'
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
      <section className="login__story" aria-label="Sobre o backoffice Didax">
        <div className="login__brand">
          <img src="/didax-logo.png" alt="DIDAX" className="login__brand-logo" />
          <span className="login__brand-tag">Backoffice</span>
        </div>
        <div className="login__pitch">
          <span className="login__eyebrow">
            <SparklesIcon /> Gestão inteligente
          </span>
          <h2>
            Tudo sob controle.
            <br />
            Decisões mais simples.
          </h2>
          <p>Uma visão clara da operação, dos negócios e da tecnologia para cuidar da plataforma com confiança.</p>
          <ul className="login__benefits">
            <li>
              <span className="login__benefit-icon">
                <LayoutDashboardIcon />
              </span>
              Indicadores e informações reunidos em um só lugar.
            </li>
            <li>
              <span className="login__benefit-icon">
                <ShieldCheckIcon />
              </span>
              Mais clareza para acompanhar cada operação.
            </li>
          </ul>
        </div>
        <p className="login__footer">Didax · Gestão da plataforma educacional</p>
      </section>
      <div className="login__panel">
        <form className="login__card" onSubmit={submit} noValidate aria-label="Acesso ao backoffice">
          <div className="login__mobile-brand">
            <img src="/didax-logo.png" alt="DIDAX" className="login__mobile-logo" />
          </div>
          <div className="login__heading">
            <span className="login__welcome">Portal administrativo</span>
            <h1 className="login__title">Bem-vindo de volta</h1>
            <p className="muted">Acesse o backoffice com seu e-mail e senha.</p>
          </div>
          <Field label="E-mail" required>
            <input className="input" type="email" autoComplete="username" value={email} onChange={(e) => setEmail(e.target.value)} />
          </Field>
          <Field label="Senha" required>
            <input className="input" type="password" autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} />
          </Field>
          {error && (
            <p className="field__error" role="alert">
              {error}
            </p>
          )}
          <Button type="submit" variant="primary" busy={busy} disabled={!email || !password}>
            Entrar
          </Button>
          <p className="login__privacy">
            <LockKeyholeIcon /> Acesso restrito à equipe DIDAX.
          </p>
        </form>
      </div>
    </div>
  )
}
