import { useEffect, useState } from 'react'

import { getSettings, updateSettings } from '../api/settings.js'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Field, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import TermSettings from '../components/TermSettings.jsx'
import './ModulePages.css'
import './SettingsPage.css'
import AICreditsCard from '../components/AICreditsCard.jsx'
import TeacherCreditsCard from '../components/TeacherCreditsCard.jsx'
import { useAuth } from '../hooks/useAuth.jsx'
import { tryRefreshSession } from '../api/client.js'

export default function SettingsPage() {
  const { readOnly, isCoordinator } = useRole()
  const { user, refreshUser } = useAuth()
  // SPEC-018 CR-12: a coordenação e a administração acompanham os créditos de IA.
  const canSeeCredits = isCoordinator || user?.role === 'administrador'
  const { data, error, loading, reload, setData } = useAsync((signal) => getSettings(signal))
  const [form, setForm] = useState(null)
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)

  useEffect(() => {
    if (data) {
      setForm({
        display_name: data.display_name ?? '',
        locale: data.locale ?? 'pt-BR',
        notify_events: Boolean(data.notify_events),
        notify_grades: Boolean(data.notify_grades),
      })
    }
  }, [data])

  const save = async (event) => {
    event.preventDefault()
    if (readOnly) return
    setBusy(true)
    try {
      const updated = await updateSettings(form)
      setData(updated)
      setFeedback({ tone: 'success', text: 'Configurações salvas.' })
      // A sessão leva o nome de exibição: renova para o novo nome aparecer
      // já (barra lateral, saudação). Falhar aqui não desfaz o que foi salvo.
      if ((updated?.display_name ?? '') !== (data?.display_name ?? '')) {
        try {
          await tryRefreshSession()
          refreshUser()
        } catch {
          /* o nome novo aparece no próximo refresh da sessão */
        }
      }
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Configurações</h1>
          <p className="page-head__subtitle">
            {readOnly
              ? 'Consulte o perfil e as preferências (somente leitura).'
              : 'Ajuste seu perfil e suas notificações.'}
          </p>
        </div>
      </header>

      {feedback && (
        <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>
          {feedback.text}
        </Banner>
      )}
      {loading && <section className="card module-card"><PanelLoading rows={4} /></section>}
      {!loading && error && <section className="card module-card"><PanelError error={error} onRetry={reload} /></section>}
      {!loading && !error && form && (
        <form className="card module-card module-form settings-form" onSubmit={save}>
          <Field label="Nome de exibição" htmlFor="display-name">
            <input
              id="display-name"
              className="module-input"
              value={form.display_name}
              onChange={(e) => setForm((value) => ({ ...value, display_name: e.target.value }))}
              required
              readOnly={readOnly}
              disabled={readOnly}
            />
          </Field>
          <Field label="Idioma" htmlFor="locale">
            <select
              id="locale"
              className="module-select"
              value={form.locale}
              onChange={(e) => setForm((value) => ({ ...value, locale: e.target.value }))}
              disabled={readOnly}
            >
              <option value="pt-BR">Português (Brasil)</option>
              <option value="en-US">English (United States)</option>
            </select>
          </Field>
          <label className="module-check">
            <input
              type="checkbox"
              checked={form.notify_events}
              onChange={(e) => setForm((value) => ({ ...value, notify_events: e.target.checked }))}
              disabled={readOnly}
            />
            Notificar sobre eventos
          </label>
          <label className="module-check">
            <input
              type="checkbox"
              checked={form.notify_grades}
              onChange={(e) => setForm((value) => ({ ...value, notify_grades: e.target.checked }))}
              disabled={readOnly}
            />
            Notificar sobre notas
          </label>
          {!readOnly && (
            <div>
              <button type="submit" className="btn btn--primary" disabled={busy || !form.display_name.trim()}>
                {busy ? <Spinner /> : null} Salvar
              </button>
            </div>
          )}
        </form>
      )}
      {canSeeCredits && <AICreditsCard />}
      {user?.role === 'professor' && <TeacherCreditsCard />}
      {isCoordinator && <TermSettings />}
    </div>
  )
}
