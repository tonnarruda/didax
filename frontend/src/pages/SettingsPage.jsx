import { useEffect, useRef, useState } from 'react'
import { useLocation, useSearchParams } from 'react-router-dom'

import { getSettings, updateSettings } from '../api/settings.js'
import { tryRefreshSession } from '../api/client.js'
import AICreditsCard from '../components/AICreditsCard.jsx'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import TeacherCreditsCard from '../components/TeacherCreditsCard.jsx'
import StudentPrivacy from '../components/StudentPrivacy.jsx'
import GuardianPortalSettings from '../components/GuardianPortalSettings.jsx'
import TermSettings from '../components/TermSettings.jsx'
import { Banner, Field, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { useRole } from '../hooks/useRole.jsx'
import { Tabs } from '../components/Tabs.jsx'
import { Module, enabledModuleLabels, hasModule } from '../lib/modules.js'
import './ModulePages.css'
import './SettingsPage.css'

/**
 * Abas das configurações. Cada uma só aparece para quem a usa; com uma aba
 * só (aluno), a barra de abas some. A aba fica na URL (?aba=) para o link e o
 * "voltar" do navegador funcionarem.
 */
function settingsTabs({ isCoordinator, role, user }) {
  const tabs = [
    { key: 'perfil', label: 'Perfil', intro: 'Seu nome no Didax, o idioma e os avisos que você recebe.' },
  ]
  if (isCoordinator || role === 'administrador') {
    tabs.push({
      key: 'creditos',
      label: 'Créditos de IA',
      intro: 'Quanto a escola usou da IA neste mês e quanto cada professor pode usar.',
    })
  } else if (role === 'professor') {
    tabs.push({ key: 'creditos', label: 'Créditos de IA', intro: 'Quanto você ainda pode usar da IA neste mês.' })
  }
  if (role === 'administrador') {
    tabs.push({
      key: 'dados-alunos',
      label: 'Dados de alunos',
      intro: 'Pedidos de acesso e de exclusão de dados de alunos (LGPD), e a finalidade de cada dado.',
    })
  }
  // Liberar pai e mãe é da administração, da direção e da coordenação (esta,
  // nas turmas dela); ligar o portal, só de administração e direção.
  // Portal dos responsáveis: só com o módulo Família (SPEC-022 MD-34).
  if (['administrador', 'diretor', 'coordenador'].includes(role) && hasModule(user, Module.familia)) {
    tabs.push({
      key: 'responsaveis',
      label: 'Portal dos responsáveis',
      intro: 'O que os responsáveis veem sobre os alunos e quem é responsável por quem.',
    })
  }
  // O que a escola contratou (SPEC-022 MD-35): só leitura, para quem cuida da
  // escola. Quem muda é a Didax, pelo backoffice.
  if (['administrador', 'diretor', 'coordenador'].includes(role)) {
    tabs.push({
      key: 'plano',
      label: 'Plano da escola',
      intro: 'O que está incluído no plano da sua escola. Para mudar, fale com a Didax.',
    })
  }
  if (isCoordinator) {
    tabs.push({
      key: 'ano-letivo',
      label: 'Ano letivo',
      intro: 'Períodos do boletim e os mínimos de nota e frequência para aprovação.',
    })
  }
  return tabs
}

export default function SettingsPage() {
  // O "somente leitura" de coordenação e aluno vale para o conteúdo
  // pedagógico, não para o próprio perfil: todos trocam o nome de exibição.
  const { isCoordinator } = useRole()
  const { user } = useAuth()
  const tabs = settingsTabs({ isCoordinator, role: user?.role, user })
  const [params, setParams] = useSearchParams()
  const { hash } = useLocation()
  // O selo de créditos do topo ainda leva a #creditos-ia: abre a aba certa.
  const wanted = params.get('aba') || (hash === '#creditos-ia' ? 'creditos' : null)
  const active = tabs.find((t) => t.key === wanted) ?? tabs[0]
  const select = (key) => {
    setParams((p) => {
      const next = new URLSearchParams(p)
      if (key === tabs[0].key) next.delete('aba')
      else next.set('aba', key)
      return next
    })
  }

  return (
    <div className="module-page settings-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Configurações</h1>
          <p className="page-head__subtitle">
            {isCoordinator ? 'Seu perfil e as regras da escola.' : 'Seu perfil e suas preferências.'}
          </p>
        </div>
      </header>

      {tabs.length > 1 && (
        <Tabs tabs={tabs.map((t) => ({ id: t.key, label: t.label }))} active={active.key} onChange={select} idPrefix="settings" label="Seções das configurações" />
      )}

      <div
        className="settings-panel"
        role={tabs.length > 1 ? 'tabpanel' : undefined}
        id={`settings-panel-${active.key}`}
        aria-labelledby={tabs.length > 1 ? `settings-tab-${active.key}` : undefined}
      >
        <p className="settings-panel__intro">{active.intro}</p>
        {active.key === 'perfil' && <ProfileSettings />}
        {active.key === 'creditos' && (user?.role === 'professor' ? <TeacherCreditsCard /> : <AICreditsCard />)}
        {active.key === 'ano-letivo' && <TermSettings />}
        {active.key === 'dados-alunos' && <StudentPrivacy />}
        {active.key === 'responsaveis' && <GuardianPortalSettings />}
        {active.key === 'plano' && <SchoolPlan />}
      </div>
    </div>
  )
}

/** Módulos ligados na escola, só leitura (MD-35). O Essencial sempre aparece. */
function SchoolPlan() {
  const { user } = useAuth()
  const modules = enabledModuleLabels(user)
  return (
    <ul className="settings-plan" aria-label="Incluído no plano da escola">
      <li className="settings-plan__item">
        <strong>Essencial</strong>
        <span>Planos de aula, avaliações, correções, turmas, relatórios e Tuco</span>
      </li>
      {modules.map((m) => (
        <li key={m.id} className="settings-plan__item">
          <strong>{m.label}</strong>
          <span>{m.detail}</span>
        </li>
      ))}
    </ul>
  )
}

/** Perfil e preferências pessoais: nome de exibição, idioma e notificações. */
function ProfileSettings() {
  const { user, refreshUser } = useAuth()
  const { data, error, loading, reload, setData } = useAsync((signal) => getSettings(signal))
  const [form, setForm] = useState(null)
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)
  const nameRef = useRef(null)
  // O nome de exibição nunca fica em branco: o padrão é o nome cadastrado.
  const nameError = form && !form.display_name.trim() ? 'O nome de exibição não pode ficar em branco.' : null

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
    if (nameError) {
      nameRef.current?.focus()
      return
    }
    setBusy(true)
    try {
      const updated = await updateSettings(form)
      setData(updated)
      setFeedback({ tone: 'success', text: 'Perfil salvo.' })
      // A sessão leva o nome de exibição: renova para o novo nome aparecer
      // já (saudação). Falhar aqui não desfaz o que foi salvo.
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

  if (loading) return <section className="card module-card settings-card"><PanelLoading rows={4} /></section>
  if (error) return <section className="card module-card settings-card"><PanelError error={error} onRetry={reload} /></section>
  if (!form) return null

  const registered = user?.name ? `No seu perfil, ao lado de “Sair”, continua o nome cadastrado: ${user.name}.` : ''

  return (
    <form className="card module-card settings-card" onSubmit={save} noValidate>
      {feedback && (
        <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>
          {feedback.text}
        </Banner>
      )}

      <section className="settings-group" aria-labelledby="settings-identity">
        <h2 id="settings-identity" className="settings-group__title">
          Como você aparece
        </h2>
        <Field
          label="Nome de exibição"
          htmlFor="display-name"
          error={nameError}
          hint={`Aparece na saudação e para a escola. ${registered}`.trim()}
        >
          <input
            id="display-name"
            ref={nameRef}
            className="module-input"
            value={form.display_name}
            maxLength={120}
            autoComplete="nickname"
            onChange={(e) => setForm((value) => ({ ...value, display_name: e.target.value }))}
            aria-invalid={nameError ? 'true' : undefined}
          />
        </Field>
      </section>

      <section className="settings-group" aria-labelledby="settings-language">
        <h2 id="settings-language" className="settings-group__title">
          Idioma
        </h2>
        <Field label="Idioma do aplicativo" htmlFor="locale">
          <select
            id="locale"
            className="module-select settings-group__narrow"
            value={form.locale}
            onChange={(e) => setForm((value) => ({ ...value, locale: e.target.value }))}
          >
            <option value="pt-BR">Português (Brasil)</option>
            <option value="en-US">English (United States)</option>
          </select>
        </Field>
      </section>

      <fieldset className="settings-group">
        <legend className="settings-group__title">Notificações</legend>
        <label className="module-check">
          <input
            type="checkbox"
            checked={form.notify_events}
            onChange={(e) => setForm((value) => ({ ...value, notify_events: e.target.checked }))}
          />
          Notificar sobre eventos
        </label>
        <label className="module-check">
          <input
            type="checkbox"
            checked={form.notify_grades}
            onChange={(e) => setForm((value) => ({ ...value, notify_grades: e.target.checked }))}
          />
          Notificar sobre notas
        </label>
      </fieldset>

      <div className="settings-actions">
        <button type="submit" className="btn btn--primary" disabled={busy}>
          {busy ? <Spinner /> : null} Salvar perfil
        </button>
      </div>
    </form>
  )
}
