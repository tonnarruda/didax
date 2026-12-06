import { useEffect, useMemo, useState } from 'react'

import { listClasses } from '../api/classes.js'
import { createGuardianLink, getGuardiansAdmin, reissueGuardianInvite, revokeGuardianLink, saveGuardianSettings } from '../api/guardians.js'
import { useAsync } from '../hooks/useAsync.js'
import { NEVER_SHOWN, RELATIONSHIPS, SECTIONS, accessLabel, inviteURL, linkErrors, linksSummary } from '../lib/guardians.js'
import { useConfirm } from './Confirm.jsx'
import { PanelEmpty, PanelError, PanelLoading } from './PanelState.jsx'
import { Banner, Field } from './ui.jsx'
import './StudentPrivacy.css'
import './GuardianPortalSettings.css'

const EMPTY = { class_id: '', student_id: '', guardian_name: '', guardian_email: '', relationship: '' }

/**
 * Portal dos responsáveis (F4-02), só para a administração: ligar o portal e
 * escolher as seções, vincular responsáveis a alunos e revogar vínculos.
 * Tudo começa desligado (revisão LGPD).
 */
export default function GuardianPortalSettings() {
  const admin = useAsync((signal) => getGuardiansAdmin(signal), { deps: [] })
  const classes = useAsync((signal) => listClasses(signal), { deps: [] })
  const confirm = useConfirm()
  const [settings, setSettings] = useState(null)
  const [form, setForm] = useState(EMPTY)
  const [errors, setErrors] = useState({})
  const [feedback, setFeedback] = useState(null)
  const [invite, setInvite] = useState(null) // { name, url }
  const [busy, setBusy] = useState('')

  useEffect(() => {
    if (admin.data && !settings) setSettings(admin.data.settings)
  }, [admin.data, settings])

  const classList = classes.data?.items ?? []
  const klass = classList.find((c) => c.id === form.class_id) ?? null
  const students = useMemo(
    () => [...(klass?.students ?? [])].filter((s) => !s.anonymized).sort((a, b) => a.name.localeCompare(b.name, 'pt-BR')),
    [klass],
  )
  const links = admin.data?.links ?? []
  const saved = admin.data?.settings
  const dirty = settings && saved && SECTIONS.concat({ key: 'enabled' }).some((s) => settings[s.key] !== saved[s.key])

  const onSave = async () => {
    setBusy('settings')
    setFeedback(null)
    try {
      const out = await saveGuardianSettings(settings)
      setSettings(out)
      admin.reload()
      setFeedback({ tone: 'success', text: out.enabled ? 'Portal salvo. Os responsáveis vinculados já veem as seções liberadas.' : 'Portal desligado. Nenhum responsável vê dados de alunos.' })
    } catch (err) {
      setFeedback({ tone: 'error', text: err?.userMessage || err?.message || 'Não foi possível salvar.' })
    } finally {
      setBusy('')
    }
  }

  const onLink = async (event) => {
    event.preventDefault()
    const e = linkErrors(form)
    setErrors(e)
    if (Object.keys(e).length) return
    setBusy('link')
    setFeedback(null)
    setInvite(null)
    try {
      const out = await createGuardianLink({ ...form, guardian_email: form.guardian_email.trim(), guardian_name: form.guardian_name.trim() })
      admin.reload()
      setForm(EMPTY)
      if (out.invite) {
        setInvite({ name: out.link.guardian_name, login: out.invite.login, url: inviteURL(window.location.origin, out.invite.token) })
      }
      setFeedback({ tone: 'success', text: `${out.link.guardian_name} agora é ${out.link.relationship_label.toLowerCase()} de ${out.link.student_name} no portal.` })
    } catch (err) {
      const field = err?.details?.[0]?.field
      if (field) setErrors({ [field]: err.userMessage || err.message })
      setFeedback({ tone: 'error', text: err?.userMessage || err?.message || 'Não foi possível vincular.' })
    } finally {
      setBusy('')
    }
  }

  const onRevoke = async (l) => {
    const ok = await confirm({
      title: 'Revogar vínculo',
      message: `${l.guardian_name} deixa de ver os dados de ${l.student_name} a partir de agora. Para voltar, é preciso criar um vínculo novo.`,
      confirmLabel: 'Revogar',
      tone: 'danger',
    })
    if (!ok) return
    setBusy(l.id)
    setFeedback(null)
    try {
      await revokeGuardianLink(l.id)
      admin.reload()
      setFeedback({ tone: 'success', text: `Vínculo revogado. ${l.guardian_name} não vê mais ${l.student_name}.` })
    } catch (err) {
      setFeedback({ tone: 'error', text: err?.userMessage || err?.message || 'Não foi possível revogar.' })
    } finally {
      setBusy('')
    }
  }

  const onInvite = async (l) => {
    setBusy(l.id)
    try {
      const out = await reissueGuardianInvite(l.id)
      setInvite({ name: l.guardian_name, login: out.login, url: inviteURL(window.location.origin, out.token) })
    } catch (err) {
      setFeedback({ tone: 'error', text: err?.userMessage || err?.message || 'Não foi possível gerar o convite.' })
    } finally {
      setBusy('')
    }
  }

  if (admin.loading && !admin.data) return <section className="card module-card settings-card"><PanelLoading rows={4} /></section>
  if (admin.error) return <section className="card module-card settings-card"><PanelError error={admin.error} onRetry={admin.reload} /></section>
  if (!settings) return null

  return (
    <div className="privacy guardians">
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)} autoCloseMs={0}>{feedback.text}</Banner>}
      {invite && (
        <section className="guardians__invite" role="status" data-testid="guardian-invite">
          <p>
            <strong>Convite de {invite.name}</strong> (login <code>{invite.login}</code>). Envie o link ao responsável: ele define a senha e entra no portal.
            O link só aparece agora e vale por tempo limitado.
          </p>
          <div className="guardians__invite-row">
            <input className="module-input" readOnly value={invite.url} aria-label="Link do convite" onFocus={(e) => e.target.select()} />
            <button type="button" className="btn btn--ghost" onClick={() => navigator.clipboard?.writeText(invite.url)}>Copiar</button>
            <button type="button" className="btn btn--ghost" onClick={() => setInvite(null)}>Fechar</button>
          </div>
        </section>
      )}

      <section className="settings-group" aria-labelledby="guardians-settings" data-testid="guardian-settings">
        <h2 className="settings-group__title" id="guardians-settings">O que o portal mostra</h2>
        <p className="privacy__hint">
          O portal vem desligado. Ligado, cada responsável vê só os alunos vinculados a ele, e só as seções marcadas.
          {' '}{NEVER_SHOWN}
        </p>
        <label className="guardians__switch">
          <input type="checkbox" checked={settings.enabled} onChange={(e) => setSettings({ ...settings, enabled: e.target.checked })} />
          <span><strong>Portal dos responsáveis ligado</strong></span>
        </label>
        <fieldset className="guardians__sections" disabled={!settings.enabled}>
          <legend className="sr-only">Seções liberadas</legend>
          {SECTIONS.map((s) => (
            <label key={s.key} className="guardians__section">
              <input type="checkbox" checked={settings[s.key]} onChange={(e) => setSettings({ ...settings, [s.key]: e.target.checked })} />
              <span>
                <strong>{s.label}</strong>
                <span className="guardians__section-hint">{s.hint}</span>
              </span>
            </label>
          ))}
        </fieldset>
        <div className="guardians__actions">
          <button type="button" className="btn btn--primary" onClick={onSave} disabled={!dirty || busy === 'settings'}>
            {busy === 'settings' ? 'Salvando…' : 'Salvar'}
          </button>
        </div>
      </section>

      <section className="settings-group" aria-labelledby="guardians-new">
        <h2 className="settings-group__title" id="guardians-new">Vincular responsável</h2>
        <p className="privacy__hint">
          Confira a turma e o aluno antes de vincular: o responsável passa a ver os dados dele. E-mail novo cria a conta do responsável e gera o convite.
          {' '}O e-mail de um professor ou de alguém da equipe não serve: o responsável precisa de um e-mail próprio.
        </p>
        <form className="guardians__form" onSubmit={onLink} noValidate data-testid="guardian-form">
          <Field label="Turma" htmlFor="g-class" error={errors.class_id}>
            <select id="g-class" className="module-select" value={form.class_id} onChange={(e) => setForm({ ...form, class_id: e.target.value, student_id: '' })}>
              <option value="">Escolha a turma</option>
              {classList.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
            </select>
          </Field>
          <Field label="Aluno" htmlFor="g-student" error={errors.student_id}>
            <select id="g-student" className="module-select" value={form.student_id} onChange={(e) => setForm({ ...form, student_id: e.target.value })} disabled={!klass}>
              <option value="">{klass ? 'Escolha o aluno' : 'Escolha a turma antes'}</option>
              {students.map((s) => <option key={s.id} value={s.id}>{s.name}</option>)}
            </select>
          </Field>
          <Field label="Nome do responsável" htmlFor="g-name" hint="Só para conta nova." error={errors.guardian_name}>
            <input id="g-name" className="module-input" value={form.guardian_name} onChange={(e) => setForm({ ...form, guardian_name: e.target.value })} autoComplete="off" />
          </Field>
          <Field label="E-mail do responsável" htmlFor="g-email" error={errors.guardian_email}>
            <input id="g-email" type="email" className="module-input" value={form.guardian_email} onChange={(e) => setForm({ ...form, guardian_email: e.target.value })} autoComplete="off" />
          </Field>
          <Field label="Parentesco" htmlFor="g-rel" error={errors.relationship}>
            <select id="g-rel" className="module-select" value={form.relationship} onChange={(e) => setForm({ ...form, relationship: e.target.value })}>
              <option value="">Escolha</option>
              {RELATIONSHIPS.map((r) => <option key={r.value} value={r.value}>{r.label}</option>)}
            </select>
          </Field>
          <div className="guardians__actions guardians__actions--form">
            <button type="submit" className="btn btn--primary" disabled={busy === 'link'}>{busy === 'link' ? 'Vinculando…' : 'Vincular'}</button>
          </div>
        </form>
      </section>

      <section className="settings-group" aria-labelledby="guardians-list">
        <h2 className="settings-group__title" id="guardians-list">Vínculos <span className="guardians__count">{linksSummary(links)}</span></h2>
        {links.length === 0 ? (
          <PanelEmpty message="Nenhum responsável vinculado ainda." />
        ) : (
          <div className="reports-table__wrap">
            <table className="reports-table privacy__table guardians__table" data-testid="guardian-links">
              <thead>
                <tr>
                  <th scope="col">Aluno</th>
                  <th scope="col">Responsável</th>
                  <th scope="col">Parentesco</th>
                  <th scope="col">Acesso</th>
                  <th scope="col"><span className="sr-only">Ações</span></th>
                </tr>
              </thead>
              <tbody>
                {links.map((l) => (
                  <tr key={l.id} className={l.status === 'revoked' ? 'guardians__revoked' : ''} data-testid={`guardian-link-${l.id}`}>
                    <td data-label="Aluno">{l.student_name}<span className="guardians__sub">{l.class_name}</span></td>
                    <td data-label="Responsável">{l.guardian_name}<span className="guardians__sub">{l.guardian_login}</span></td>
                    <td data-label="Parentesco">{l.relationship_label}</td>
                    <td data-label="Acesso">{l.status === 'revoked' ? <span className="privacy__tag">Revogado</span> : accessLabel(l.guardian_access)}</td>
                    <td className="privacy__actions">
                      {l.status === 'active' && l.guardian_access === 'pending' && (
                        <button type="button" className="btn btn--ghost" onClick={() => onInvite(l)} disabled={busy === l.id}>Novo convite</button>
                      )}
                      {l.status === 'active' && (
                        <button type="button" className="btn btn--ghost privacy__danger" onClick={() => onRevoke(l)} disabled={busy === l.id}>Revogar</button>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </div>
  )
}
