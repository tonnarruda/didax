import { useId, useState } from 'react'

import { addUser } from './api.js'
import { ROLE_LABEL } from './format.js'

// O backoffice cadastra só a gestão da escola (SPEC-025 BO-02): professor é
// convidado pela escola, e aluno é cadastrado pela coordenação.
const STAFF_ROLES = ['administrador', 'diretor', 'coordenador']

/**
 * Cadastro de uma pessoa da gestão da escola (BO-16, SPEC-025 BO-02). Ela
 * recebe o convite e, já na escola, convida professores e cadastra alunos.
 */
export default function AddUserForm({ school, onAdded, onCancel }) {
  const uid = useId()
  const [role, setRole] = useState('administrador')
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const canUseContact = Boolean(school.contact?.name && school.contact?.email)

  const submit = async (event) => {
    event.preventDefault()
    if (!name.trim()) return setError('Informe o nome.')
    if (!email.trim()) return setError('Informe o e-mail.')
    setBusy(true)
    setError('')
    try {
      const invite = await addUser(school.id, {
        role,
        name: name.trim(),
        email: email.trim(),
      })
      onAdded(invite)
    } catch (err) {
      setError(err.code === 'conflict' ? 'Esta pessoa já está cadastrada. Gere o convite pela lista abaixo.' : err.message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <form className="bo__card bo__adduser" onSubmit={submit} noValidate aria-label="Adicionar pessoa">
      <div className="bo__panel-head">
        <h2 className="bo__panel-title">Adicionar pessoa</h2>
        {canUseContact && (
          <button
            type="button"
            className="btn btn--ghost"
            onClick={() => {
              setRole('administrador')
              setName(school.contact.name)
              setEmail(school.contact.email)
            }}
          >
            Usar dados do responsável
          </button>
        )}
      </div>
      <p className="bo__muted">
        Aqui entra só a gestão da escola. A administração monta as turmas, convida os professores e cadastra os alunos; a direção acompanha e matricula; a coordenação cuida das turmas dela. O link de convite aparece ao salvar.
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
            {STAFF_ROLES.map((r) => (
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
          <input
            id={`${uid}-name`}
            className="input"
            value={name}
            maxLength={120}
            onChange={(e) => setName(e.target.value)}
            aria-describedby={`${uid}-name-hint`}
          />
          <span id={`${uid}-name-hint`} className="field__hint">
            O usuário de acesso é gerado como nome.sobrenome.
          </span>
        </div>
        <div className="field">
          <label className="field__label" htmlFor={`${uid}-email`}>
            E-mail
          </label>
          <input id={`${uid}-email`} className="input" type="email" value={email} onChange={(e) => setEmail(e.target.value)} />
        </div>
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
