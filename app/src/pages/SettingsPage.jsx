import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { request } from '../api/client.js'
import { Tabs } from '../components/Tabs.jsx'
import { Banner } from '../components/ui.jsx'
import TermPage from './TermPage.jsx'
import CreditsPanel from './CreditsPanel.jsx'
import GuardiansPanel from './GuardiansPanel.jsx'
import PrivacyPanel from './PrivacyPanel.jsx'
import { canSeeCredits } from '../lib/credits.js'
import { canManageGuardians, canSeePrivacy } from '../lib/guardians.js'

function settingsTabs({ role, support }) {
  const tabs = [
    { id: 'perfil', label: 'Perfil', intro: 'Seu nome no Didax, o idioma e os avisos que você recebe.' },
  ]
  if (support || role === 'coordenador' || role === 'administrador' || role === 'diretor') {
    tabs.push({
      id: 'ano-letivo',
      label: 'Ano letivo',
      intro: 'Períodos do boletim e os mínimos de nota e frequência para aprovação.',
    })
  }
  if (canSeeCredits(role, support)) {
    tabs.push({
      id: 'creditos',
      label: 'Créditos de IA',
      intro: role === 'diretor' ? 'Consumo da escola e de cada professor.' : 'Franquia, teto por professor e consumo da escola.',
    })
  }
  if (canManageGuardians(role, support) || role === 'diretor') {
    tabs.push({
      id: 'responsaveis',
      label: 'Portal dos responsáveis',
      intro: 'O que os responsáveis veem sobre os alunos e quem é responsável por quem.',
    })
  }
  if (canSeePrivacy(role, support)) {
    tabs.push({
      id: 'dados-alunos',
      label: 'Dados de alunos',
      intro: 'Pedidos de acesso e de exclusão de dados de alunos (LGPD), e a finalidade de cada dado.',
    })
  }
  return tabs
}

function ProfilePanel({ userName }) {
  const [pref, setPref] = useState({ display_name: userName, locale: 'pt-BR', notify_events: true, notify_grades: true, avatar: '' })
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')

  useEffect(() => {
    request('/v1/me/settings')
      .then((data) => setPref({
        display_name: data.display_name || userName,
        locale: data.locale || 'pt-BR',
        notify_events: data.notify_events !== false,
        notify_grades: data.notify_grades !== false,
        avatar: data.avatar || '',
      }))
      .catch((err) => setError(err.message))
  }, [userName])

  async function save(event) {
    event.preventDefault()
    try {
      const saved = await request('/v1/me/settings', { method: 'PUT', body: pref })
      setPref(saved)
      setNotice('Preferências salvas.')
      setError('')
    } catch (err) {
      setError(err.message)
    }
  }

  return (
    <form className="card module-card settings-card" onSubmit={save}>
      {error ? <Banner tone="error">{error}</Banner> : null}
      {notice ? <Banner>{notice}</Banner> : null}
      <section className="settings-group" aria-labelledby="settings-identity">
        <h2 id="settings-identity" className="settings-group__title">Como você aparece</h2>
        <label className="pe-field" htmlFor="display-name">
          <span className="pe-field__label">Nome de exibição</span>
          <input id="display-name" className="module-input" value={pref.display_name} onChange={(event) => setPref({ ...pref, display_name: event.target.value })} />
        </label>
        <label className="pe-field" htmlFor="avatar">
          <span className="pe-field__label">Avatar</span>
          <input id="avatar" className="module-input" value={pref.avatar} onChange={(event) => setPref({ ...pref, avatar: event.target.value })} placeholder="URL da foto" />
        </label>
      </section>
      <section className="settings-group" aria-labelledby="settings-language">
        <h2 id="settings-language" className="settings-group__title">Idioma</h2>
        <label className="pe-field" htmlFor="locale">
          <span className="pe-field__label">Idioma do aplicativo</span>
          <select id="locale" className="module-select settings-group__narrow" value={pref.locale} onChange={(event) => setPref({ ...pref, locale: event.target.value })}>
            <option value="pt-BR">Português (Brasil)</option>
            <option value="en-US">English (United States)</option>
          </select>
        </label>
      </section>
      <fieldset className="settings-group">
        <legend className="settings-group__title">Notificações</legend>
        <label className="module-check">
          <input type="checkbox" checked={pref.notify_events} onChange={(event) => setPref({ ...pref, notify_events: event.target.checked })} />
          Notificar sobre eventos
        </label>
        <label className="module-check">
          <input type="checkbox" checked={pref.notify_grades} onChange={(event) => setPref({ ...pref, notify_grades: event.target.checked })} />
          Notificar sobre notas
        </label>
      </fieldset>
      <button type="submit" className="pe-btn pe-btn--primary">Salvar preferências</button>
    </form>
  )
}

export default function SettingsPage({ role, support, userName }) {
  const [params, setParams] = useSearchParams()
  const tabs = settingsTabs({ role, support })
  const active = tabs.find((tab) => tab.id === params.get('aba')) ?? tabs[0]

  return (
    <div className="module-page settings-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Configurações</h1>
          <p className="page-head__subtitle">
            {role === 'coordenador' || role === 'administrador' || support ? 'Seu perfil e as regras da escola.' : 'Seu perfil e suas preferências.'}
          </p>
        </div>
      </header>
      {tabs.length > 1 ? (
        <Tabs
          tabs={tabs}
          active={active.id}
          onChange={(id) => setParams(id === 'perfil' ? {} : { aba: id }, { replace: true })}
          idPrefix="settings"
          label="Seções das configurações"
        />
      ) : null}
      <div
        className="settings-panel"
        role={tabs.length > 1 ? 'tabpanel' : undefined}
        id={`settings-panel-${active.id}`}
        aria-labelledby={tabs.length > 1 ? `settings-tab-${active.id}` : undefined}
      >
        <p className="settings-panel__intro">{active.intro}</p>
        {active.id === 'ano-letivo' ? <TermPage role={role} support={support} /> : null}
        {active.id === 'creditos' ? <CreditsPanel role={role} support={support} /> : null}
        {active.id === 'responsaveis' ? <GuardiansPanel role={role} support={support} /> : null}
        {active.id === 'dados-alunos' ? <PrivacyPanel /> : null}
        {active.id === 'perfil' ? <ProfilePanel userName={userName} /> : null}
      </div>
    </div>
  )
}
