import { useState } from 'react'
import { Navigate, useLocation, useNavigate } from 'react-router-dom'

import { useSession } from '../app/session.jsx'
import { AuthLayout } from '../components/auth/AuthLayout.jsx'
import { PasswordField } from '../components/auth/PasswordField.jsx'
import { Banner, Button, Field } from '../components/ui'
import { waitText } from '../lib/errors.js'
import { safeReturnTo } from '../lib/session.js'

/**
 * Entrar (SPEC-005 FR-77, FR-93): e-mail ou usuário e senha. Os erros do login
 * vêm escritos para o usuário (SPEC-002 FR-10, FR-12, FR-19): a tela mostra a
 * mensagem do backend e, no bloqueio, o tempo.
 */
export default function LoginPage({ backoffice = false }) {
  const session = useSession()
  const navigate = useNavigate()
  const location = useLocation()
  const returnTo = safeReturnTo(new URLSearchParams(location.search).get('volta'))
  const [form, setForm] = useState({ login: '', password: '' })
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)

  if (session.status === 'ready' || session.status === 'choosing') {
    return <Navigate to={session.status === 'choosing' && !backoffice ? `/escolas?volta=${encodeURIComponent(returnTo)}` : returnTo} replace />
  }

  const submit = async (e) => {
    e.preventDefault()
    if (!form.login.trim() || !form.password) {
      setError({ message: 'Preencha o login e a senha.' })
      return
    }
    setBusy(true)
    setError(null)
    try {
      await session.login(form.login, form.password)
      navigate(returnTo, { replace: true })
    } catch (err) {
      const wait = err.code === 'RATE_LIMITED' ? waitText(err.retryAfter) : ''
      setError({ message: err.message, detail: wait ? `Faltam cerca de ${wait}.` : '' })
      setForm((f) => ({ ...f, password: '' }))
    } finally {
      setBusy(false)
    }
  }

  return (
    <AuthLayout
      title={backoffice ? 'Backoffice Didax' : 'Entrar no Didax'}
      subtitle={backoffice ? 'Acesso da equipe Didax.' : 'Use o e-mail ou o usuário que a sua escola enviou.'}
      footer={backoffice ? null : 'Não recebeu o acesso? Fale com a coordenação da sua escola.'}
    >
      <form className="auth__form" onSubmit={submit} noValidate>
        {session.expired && !error && (
          <Banner tone="info" title="Sua sessão terminou.">
            Entre de novo para continuar de onde parou.
          </Banner>
        )}
        {error && (
          <Banner tone="danger" title={error.message}>
            {error.detail}
          </Banner>
        )}
        <Field
          label="E-mail ou usuário"
          name="username"
          autoComplete="username"
          autoCapitalize="none"
          spellCheck={false}
          value={form.login}
          onChange={(e) => setForm({ ...form, login: e.target.value })}
        />
        <PasswordField
          name="password"
          autoComplete="current-password"
          value={form.password}
          onChange={(e) => setForm({ ...form, password: e.target.value })}
        />
        <Button type="submit" variant="primary" block loading={busy}>
          {busy ? 'Entrando…' : 'Entrar'}
        </Button>
      </form>
    </AuthLayout>
  )
}
