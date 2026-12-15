import { useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'

import * as auth from '../api/auth.js'
import { useSession } from '../app/session.jsx'
import { AuthLayout } from '../components/auth/AuthLayout.jsx'
import { PasswordField } from '../components/auth/PasswordField.jsx'
import { Banner, Button, Field, PanelState } from '../components/ui'
import { describeError } from '../lib/errors.js'
import { confirmError, passwordError } from '../lib/password.js'
import { roleInvitePhrase } from '../lib/session.js'
import './InvitePage.css'

/**
 * Aceitar convite (SPEC-005 FR-78; SPEC-002 FR-23, FR-24, FR-30). Pessoa nova
 * define a senha e entra; quem já tem conta entra (se ainda não estiver) e só
 * ativa o vínculo. O convite não traz o nome da escola (lacuna registrada).
 */
export default function InvitePage() {
  const { token } = useParams()
  const session = useSession()
  const navigate = useNavigate()
  const [preview, setPreview] = useState(null)
  const [loadError, setLoadError] = useState(null)
  const [attempt, setAttempt] = useState(0)

  useEffect(() => {
    const ctrl = new AbortController()
    setLoadError(null)
    session.api
      .get(`/auth/invites/${encodeURIComponent(token)}`, { signal: ctrl.signal })
      .then(setPreview)
      .catch((err) => err.code !== 'ABORTED' && setLoadError(err))
    return () => ctrl.abort()
  }, [session.api, token, attempt])

  const finish = async (schoolId) => {
    await session.chooseSchool(schoolId)
    navigate('/', { replace: true })
  }

  if (loadError?.status === 404) {
    return (
      <AuthLayout title="Convite indisponível">
        <PanelState kind="forbidden" title="Este convite não vale mais.">
          Ele pode ter vencido, já ter sido usado ou ter sido cancelado. Peça um convite novo à coordenação da escola.
        </PanelState>
      </AuthLayout>
    )
  }
  if (loadError) {
    const d = describeError(loadError)
    return (
      <AuthLayout title="Convite">
        <PanelState kind="error" title="Não foi possível abrir o convite." action={<Button onClick={() => setAttempt((n) => n + 1)}>Tentar de novo</Button>}>
          {d.title}
        </PanelState>
      </AuthLayout>
    )
  }
  if (!preview || session.status === 'loading') {
    return (
      <AuthLayout title="Convite">
        <PanelState kind="loading" title="Abrindo o convite" />
      </AuthLayout>
    )
  }

  const phrase = roleInvitePhrase[preview.role] ?? ''
  return (
    <AuthLayout title={preview.needsPassword ? 'Crie sua senha' : 'Aceitar convite'} subtitle={`Você foi convidado ${phrase}.`}>
      <div className="invite__login">
        <span className="invite__label">Seu login de acesso</span>
        <strong className="invite__username">{preview.username}</strong>
        <span className="invite__hint">{preview.needsPassword ? 'Anote: você vai usar este login (ou o e-mail) para entrar.' : preview.email}</span>
      </div>
      {preview.needsPassword ? (
        <NewPasswordForm preview={preview} onAccept={async (password, name) => {
          await session.acceptInvite(token, password, name)
          await finish(preview.schoolId)
        }} />
      ) : (
        <ExistingAccount preview={preview} session={session} onAccept={async () => {
          await auth.acceptInvite(session.api, token)
          await session.reloadMe()
          await finish(preview.schoolId)
        }} />
      )}
    </AuthLayout>
  )
}

function useSubmit(action) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)
  const run = async (...args) => {
    setBusy(true)
    setError(null)
    try {
      await action(...args)
    } catch (err) {
      setError(describeError(err))
      setBusy(false)
    }
  }
  return { busy, error, run }
}

function NewPasswordForm({ preview, onAccept }) {
  const [form, setForm] = useState({ name: preview.name ?? '', password: '', confirm: '' })
  const [touched, setTouched] = useState(false)
  const { busy, error, run } = useSubmit(onAccept)
  const errors = {
    name: form.name.trim().length < 2 ? 'Informe seu nome.' : '',
    password: passwordError(form.password, preview.email),
    confirm: confirmError(form.password, form.confirm),
  }
  const submit = (e) => {
    e.preventDefault()
    setTouched(true)
    if (errors.name || errors.password || errors.confirm) return
    run(form.password, form.name.trim())
  }
  return (
    <form className="auth__form" onSubmit={submit} noValidate>
      {error && <Banner tone={error.tone} title={error.title}>{error.message}</Banner>}
      <Field label="Seu nome" autoComplete="name" value={form.name} error={touched ? errors.name : ''} onChange={(e) => setForm({ ...form, name: e.target.value })} />
      <PasswordField
        label="Senha"
        autoComplete="new-password"
        hint="Pelo menos 8 caracteres. Não use o seu e-mail."
        value={form.password}
        error={touched ? errors.password : ''}
        onChange={(e) => setForm({ ...form, password: e.target.value })}
      />
      <PasswordField
        label="Repita a senha"
        autoComplete="new-password"
        value={form.confirm}
        error={touched ? errors.confirm : ''}
        onChange={(e) => setForm({ ...form, confirm: e.target.value })}
      />
      <Button type="submit" variant="primary" block loading={busy}>
        {busy ? 'Salvando…' : 'Salvar senha e entrar'}
      </Button>
    </form>
  )
}

function ExistingAccount({ preview, session, onAccept }) {
  const [form, setForm] = useState({ login: preview.username, password: '' })
  // run() aceita direto; run(fn) roda fn (entrar e aceitar).
  const { busy, error, run } = useSubmit((fn) => (fn ?? onAccept)())
  const logged = session.status === 'ready' || session.status === 'choosing'
  const same = logged && session.user?.email?.toLowerCase() === preview.email.toLowerCase()

  if (logged && !same) {
    return (
      <div className="auth__form">
        <Banner tone="warning" title={`Você está conectado como ${session.user?.username}.`}>
          Este convite é de {preview.username}. Saia e entre com essa conta para aceitar.
        </Banner>
        <Button block onClick={() => session.logout()}>
          Sair
        </Button>
      </div>
    )
  }
  if (same) {
    return (
      <div className="auth__form">
        {error && <Banner tone={error.tone} title={error.title}>{error.message}</Banner>}
        <Button variant="primary" block loading={busy} onClick={() => run()}>
          Aceitar convite
        </Button>
      </div>
    )
  }
  // Ainda não entrou: entra com a própria conta e aceita em seguida.
  const submit = (e) => {
    e.preventDefault()
    run(async () => {
      await session.login(form.login, form.password)
      await onAccept()
    })
  }
  return (
    <form className="auth__form" onSubmit={submit} noValidate>
      <p className="invite__explain">Você já tem uma conta no Didax. Entre com ela para aceitar.</p>
      {error && <Banner tone={error.tone} title={error.title}>{error.message}</Banner>}
      <Field label="E-mail ou usuário" autoComplete="username" autoCapitalize="none" value={form.login} onChange={(e) => setForm({ ...form, login: e.target.value })} />
      <PasswordField autoComplete="current-password" value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} />
      <Button type="submit" variant="primary" block loading={busy}>
        Entrar e aceitar
      </Button>
    </form>
  )
}
