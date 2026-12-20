import { useState, type FormEvent } from 'react'
import { Button, Card, FormField } from '@/components'
import { ApiError, errorMessage } from '@/services/errors'
import { schoolsApi } from '../services/api'
import type { InviteLink, School } from '../types'
import { ROLE_LABEL, STAFF_ROLES } from '../utils/labels'

/**
 * Cadastro de uma pessoa da gestão da escola (SPEC-025 BO-02). Professores e
 * alunos são cadastrados pela própria escola.
 */
export function AddUserForm({ school, onAdded, onCancel }: { school: School; onAdded: (i: InviteLink) => void; onCancel: () => void }) {
  const [role, setRole] = useState('administrador')
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const canUseContact = Boolean(school.contact?.name && school.contact?.email)

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (!name.trim()) return setError('Informe o nome.')
    if (!email.trim()) return setError('Informe o e-mail.')
    setBusy(true)
    setError('')
    try {
      onAdded(await schoolsApi.addUser(school.id, { role, name: name.trim(), email: email.trim() }))
    } catch (err) {
      setError(err instanceof ApiError && err.isConflict ? 'Esta pessoa já está cadastrada. Gere o convite pela lista.' : errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Card
      title="Adicionar pessoa da gestão"
      actions={
        canUseContact && (
          <Button
            variant="ghost"
            onClick={() => {
              setRole('administrador')
              setName(school.contact.name)
              setEmail(school.contact.email)
            }}
          >
            Usar dados do responsável
          </Button>
        )
      }
    >
      <form onSubmit={submit} noValidate aria-label="Adicionar pessoa">
        <p className="muted">Aqui entra só a gestão da escola. Ela convida os professores e cadastra os alunos. O link de convite aparece ao salvar.</p>
        {error && (
          <p className="notice" role="alert">
            {error}
          </p>
        )}
        <div className="form-grid">
          <FormField label="Papel">
            <select className="input" value={role} onChange={(e) => setRole(e.target.value)}>
              {STAFF_ROLES.map((r) => (
                <option key={r} value={r}>
                  {ROLE_LABEL[r]}
                </option>
              ))}
            </select>
          </FormField>
          <FormField label="Nome" required hint="O usuário de acesso é gerado como nome.sobrenome.">
            <input className="input" value={name} maxLength={120} onChange={(e) => setName(e.target.value)} />
          </FormField>
          <FormField label="E-mail" required>
            <input className="input" type="email" value={email} onChange={(e) => setEmail(e.target.value)} />
          </FormField>
        </div>
        <div className="form-actions">
          <Button variant="ghost" onClick={onCancel} disabled={busy}>
            Cancelar
          </Button>
          <Button variant="primary" type="submit" busy={busy}>
            Salvar e gerar convite
          </Button>
        </div>
      </form>
    </Card>
  )
}
