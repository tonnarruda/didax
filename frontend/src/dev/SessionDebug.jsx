// Diagnóstico da sessão (SPEC-005 T-02), só no desenvolvimento: /_sessao.
// Prova, contra a API local, o login, o cookie de refresh pelo proxy, o
// refresh ao recarregar e a repetição depois de um 401.
import { useState } from 'react'

import { useSession } from '../app/session.jsx'
import { Banner, Button, Field } from '../components/ui'
import { describeError } from '../lib/errors.js'
import './Showcase.css'

export default function SessionDebug() {
  const s = useSession()
  const [form, setForm] = useState({ login: '', password: '' })
  const [out, setOut] = useState(null)
  const [error, setError] = useState(null)

  const run = (fn) => async () => {
    setError(null)
    try {
      setOut(await fn())
    } catch (e) {
      setError(describeError(e))
      setOut({ status: e.status, code: e.code, message: e.message })
    }
  }

  return (
    <main className="showcase">
      <header className="showcase__head">
        <h1>Sessão</h1>
        <p>Diagnóstico do desenvolvimento (SPEC-005 T-02).</p>
      </header>
      <section className="showcase__section">
        <div className="showcase__body">
          <pre data-testid="state">
            {JSON.stringify(
              { status: s.status, expired: s.expired, user: s.user?.username, admin: s.user?.isPlatformAdmin, schoolId: s.schoolId, role: s.role, memberships: s.memberships.length, schoolNames: s.schoolNames },
              null,
              2,
            )}
          </pre>
          {error && <Banner tone={error.tone} title={error.title}>{error.message}</Banner>}
          {s.status === 'anonymous' && (
            <form
              className="showcase__grid"
              onSubmit={(e) => {
                e.preventDefault()
                run(() => s.login(form.login, form.password))()
              }}
            >
              <Field label="E-mail ou usuário" autoComplete="username" value={form.login} onChange={(e) => setForm({ ...form, login: e.target.value })} />
              <Field label="Senha" type="password" autoComplete="current-password" value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} />
              <Button type="submit" variant="primary">
                Entrar
              </Button>
            </form>
          )}
          {s.status !== 'anonymous' && s.status !== 'loading' && (
            <div className="showcase__row">
              <Button onClick={run(() => s.api.get('/auth/me'))}>GET /auth/me</Button>
              <Button onClick={run(() => s.api.get('/ai/wallet'))}>GET /ai/wallet</Button>
              <Button onClick={() => s.debug?.breakToken()}>Estragar o token</Button>
              {s.memberships.map((m) => (
                <Button key={m.schoolId} onClick={run(() => s.chooseSchool(m.schoolId))}>
                  Escolher {s.schoolNames[m.schoolId] ?? m.schoolId}
                </Button>
              ))}
              <Button variant="danger" onClick={run(() => s.logout())}>
                Sair
              </Button>
            </div>
          )}
          <pre data-testid="out">{JSON.stringify(out, null, 2)}</pre>
        </div>
      </section>
    </main>
  )
}
