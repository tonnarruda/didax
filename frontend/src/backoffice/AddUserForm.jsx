import { useEffect, useId, useState } from 'react'

import { addUser, listClasses } from './api.js'
import { ROLE_LABEL } from './format.js'

/**
 * Cadastro de uma pessoa na escola, sem CSV (BO-16). Diretora entra como
 * coordenadora: é o papel com área própria no app.
 */
export default function AddUserForm({ school, onAdded, onCancel }) {
  const uid = useId()
  const [role, setRole] = useState('coordenador')
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [username, setUsername] = useState('')
  const [classIds, setClassIds] = useState([])
  const [classes, setClasses] = useState(null)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    listClasses(school.id)
      .then(setClasses)
      .catch(() => setClasses([]))
  }, [school.id])

  const needsClass = role === 'aluno'
  const canUseContact = Boolean(school.contact?.name && school.contact?.email)

  const toggleClass = (id) => setClassIds((cur) => (cur.includes(id) ? cur.filter((x) => x !== id) : [...cur, id]))

  const submit = async (event) => {
    event.preventDefault()
    if (!name.trim()) return setError('Informe o nome.')
    if (!needsClass && !email.trim() && !username.trim()) return setError('Informe o e-mail (ou um usuário).')
    if (needsClass && classIds.length === 0) return setError('Escolha pelo menos uma turma para o aluno.')
    setBusy(true)
    setError('')
    try {
      const invite = await addUser(school.id, {
        role,
        name: name.trim(),
        email: email.trim(),
        username: username.trim(),
        class_ids: classIds,
      })
      onAdded(invite)
    } catch (err) {
      setError(err.code === 'conflict' ? 'Esta pessoa já está cadastrada. Gere o convite pela lista abaixo.' : err.message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <form className="bo__card bo__adduser" onSubmit={submit} noValidate aria-label="Adicionar usuário">
      <div className="bo__panel-head">
        <h2 className="bo__panel-title">Adicionar usuário</h2>
        {canUseContact && (
          <button
            type="button"
            className="btn btn--ghost"
            onClick={() => {
              setRole('coordenador')
              setName(school.contact.name)
              setEmail(school.contact.email)
            }}
          >
            Usar dados do responsável
          </button>
        )}
      </div>
      <p className="bo__muted">
        Diretora ou coordenadora: use o papel Coordenador. O link de convite aparece ao salvar.
      </p>
      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}
      <div className="bo__grid">
        <div className="field">
          <label className="field__label" htmlFor={`${uid}-role`}>
            Papel
          </label>
          <select id={`${uid}-role`} className="select" value={role} onChange={(e) => setRole(e.target.value)}>
            {['coordenador', 'professor', 'administrador', 'aluno'].map((r) => (
              <option key={r} value={r}>
                {ROLE_LABEL[r]}
              </option>
            ))}
          </select>
        </div>
        <div className="field">
          <label className="field__label" htmlFor={`${uid}-name`}>
            Nome
          </label>
          <input id={`${uid}-name`} className="input" value={name} maxLength={120} onChange={(e) => setName(e.target.value)} />
        </div>
        <div className="field">
          <label className="field__label" htmlFor={`${uid}-email`}>
            E-mail{needsClass ? ' (opcional)' : ''}
          </label>
          <input id={`${uid}-email`} className="input" type="email" value={email} onChange={(e) => setEmail(e.target.value)} />
        </div>
        <div className="field">
          <label className="field__label" htmlFor={`${uid}-user`}>
            Usuário (opcional)
          </label>
          <input
            id={`${uid}-user`}
            className="input bo__mono"
            value={username}
            onChange={(e) => setUsername(e.target.value.toLowerCase())}
            aria-describedby={`${uid}-user-hint`}
          />
          <span id={`${uid}-user-hint`} className="field__hint">
            {needsClass ? 'Sem e-mail nem usuário, o sistema gera um pelo nome e turma.' : 'Para quem não usa e-mail.'}
          </span>
        </div>
        {(needsClass || role === 'professor') && (
          <fieldset className="bo__wide bo__classpick">
            <legend className="field__label">Turmas{needsClass ? '' : ' (opcional)'}</legend>
            {classes === null && <span className="bo__muted">Carregando turmas…</span>}
            {classes?.length === 0 && <span className="bo__muted">Esta escola ainda não tem turmas.</span>}
            {classes?.map((c) => (
              <label key={c.id} className="bo__check">
                <input type="checkbox" checked={classIds.includes(c.id)} onChange={() => toggleClass(c.id)} />
                {c.subject ? `${c.name} · ${c.subject}` : c.name}
              </label>
            ))}
          </fieldset>
        )}
      </div>
      <div className="bo__formactions">
        <button className="btn btn--primary" type="submit" disabled={busy}>
          {busy ? 'Salvando…' : 'Salvar e gerar convite'}
        </button>
        <button className="btn btn--ghost" type="button" onClick={onCancel} disabled={busy}>
          Cancelar
        </button>
      </div>
    </form>
  )
}
