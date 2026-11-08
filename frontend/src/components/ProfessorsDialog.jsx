import { useState } from 'react'

import { inviteProfessor, reissueAccess } from '../api/classes.js'
import InviteLink from './InviteLink.jsx'
import { Banner, Field, Modal, Spinner } from './ui.jsx'
import { IconLink } from './icons/Icons.jsx'

const EMPTY = { name: '', login: '' }

/**
 * Professores da escola para a coordenação (BACKLOG P2-4): convidar professor
 * novo e reemitir o link de quem ainda não criou senha. Redefinir a senha de
 * professor que já entrou continua com a Didax (evita entrar na conta dele).
 */
export default function ProfessorsDialog({ professors, onClose, onChanged }) {
  const [form, setForm] = useState(EMPTY)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [invite, setInvite] = useState(null)
  const [inviteTitle, setInviteTitle] = useState(null)

  const submit = async (e) => {
    e.preventDefault()
    setBusy(true)
    setError('')
    try {
      const link = await inviteProfessor(form)
      setInvite(link)
      setInviteTitle(
        <>
          Convite criado para <strong>{link.name}</strong>.
        </>,
      )
      setForm(EMPTY)
      await onChanged?.()
    } catch (err) {
      setError(err.userMessage || err.message)
    } finally {
      setBusy(false)
    }
  }

  const reissue = async (p) => {
    setBusy(true)
    setError('')
    try {
      const link = await reissueAccess(p.id)
      setInvite(link)
      setInviteTitle(
        <>
          Link novo para <strong>{link.name}</strong>.
        </>,
      )
    } catch (err) {
      setError(err.userMessage || err.message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      title="Professores"
      onClose={() => !busy && onClose()}
      footer={
        <button type="button" className="btn btn--ghost" disabled={busy} onClick={onClose}>
          Fechar
        </button>
      }
    >
      <div className="professors">
        {error && (
          <Banner tone="error" onClose={() => setError('')}>
            {error}
          </Banner>
        )}
        {invite && <InviteLink invite={invite} title={inviteTitle} hint="Entregue o link só ao professor: ele cria a senha por ali." />}

        <form className="professors__invite" onSubmit={submit} aria-label="Convidar professor">
          <h3 className="professors__title">Convidar professor</h3>
          <div className="professors__fields">
            <Field label="Nome" htmlFor="prof-name">
              <input id="prof-name" className="input" value={form.name} onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))} placeholder="Ex.: Márcia Souza" />
            </Field>
            <Field label="E-mail ou usuário" htmlFor="prof-login">
              <input id="prof-login" className="input" value={form.login} onChange={(e) => setForm((f) => ({ ...f, login: e.target.value }))} placeholder="marcia@escola.com.br" />
            </Field>
          </div>
          <div>
            <button type="submit" className="btn btn--primary" disabled={busy || !form.name.trim() || !form.login.trim()}>
              {busy ? <Spinner /> : null} Convidar
            </button>
          </div>
        </form>

        <h3 className="professors__title">Na escola</h3>
        {professors.length === 0 ? (
          <p className="class-empty__text">Nenhum professor cadastrado ainda.</p>
        ) : (
          <ul className="professors__list">
            {professors.map((p) => (
              <li key={p.id} className="professors__row">
                <span className="professors__info">
                  <strong>{p.name}</strong>
                  <span>{p.login}</span>
                </span>
                {p.status === 'pending' ? (
                  <span className="professors__actions">
                    <span className="badge badge--draft">Aguardando primeiro acesso</span>
                    <span className="ui-tip" data-tip="Gerar link de acesso">
                      <button
                        type="button"
                        className="student-list__action"
                        aria-label={`Gerar link de acesso para ${p.name}`}
                        disabled={busy}
                        onClick={() => reissue(p)}
                      >
                        <IconLink />
                      </button>
                    </span>
                  </span>
                ) : (
                  <span className="badge badge--published">Ativo</span>
                )}
              </li>
            ))}
          </ul>
        )}
        <p className="professors__hint">Professor que já entrou e esqueceu a senha: peça um novo link à Didax.</p>
      </div>
    </Modal>
  )
}
