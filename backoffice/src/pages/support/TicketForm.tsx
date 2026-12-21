import { useId, useMemo, useState, type FormEvent } from 'react'
import { TICKET_CATEGORY_LABELS, TICKET_PRIORITY_LABELS, type Ticket, type TicketInput, type TicketPriority } from '@/api/support'
import { useAuth } from '@/auth/AuthProvider'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { ApiError, errorMessage } from '@/services/errors'
import { Button, Field, FormGrid, Modal } from '@/ui'
import { schoolUsers, type Directory } from './directory'
import { categoryLabel, PRIORITY_ORDER } from './ticketLabels'

const FIELD_MESSAGES: Record<string, string> = {
  title: 'Informe um título de até 160 caracteres.',
  description: 'Descrição longa demais.',
  category: 'Escolha uma categoria.',
  priority: 'Prioridade inválida.',
  organization_id: 'Organização não encontrada.',
  school_id: 'Escola não encontrada.',
  user_id: 'Usuário não pertence à escola escolhida.',
  assignee: 'Nenhum administrador com este e-mail.',
}

/**
 * Novo chamado ou edição dos dados (RF-009). Na edição, prioridade e
 * responsável ficam fora: mudam pelo painel de andamento, com histórico.
 */
export function TicketForm({ initial, categories, dir, onClose, onSave }: {
  initial?: Ticket
  categories: string[]
  dir: Directory
  onClose: () => void
  onSave: (t: TicketInput) => Promise<void>
}) {
  const { operator } = useAuth()
  const canUsers = useCan('usuarios.ler')
  const listId = useId()
  const editing = !!initial
  const [f, setF] = useState<TicketInput>(() => ({
    title: initial?.title ?? '',
    description: initial?.description ?? '',
    category: initial?.category ?? '',
    organization_id: initial?.organization_id ?? '',
    school_id: initial?.school_id ?? '',
    user_id: initial?.user_id ?? '',
    assignee: initial?.assignee ?? '',
    priority: initial?.priority ?? 'medium',
  }))
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [formError, setFormError] = useState('')
  const [busy, setBusy] = useState(false)
  const set = <K extends keyof TicketInput>(k: K, v: TicketInput[K]) => setF((p) => ({ ...p, [k]: v }))

  const schoolOptions = useMemo(
    () => dir.schools.filter((s) => !f.organization_id || s.organization_id === f.organization_id).sort((a, b) => a.name.localeCompare(b.name)),
    [dir.schools, f.organization_id],
  )
  const users = useAsync(() => (canUsers && f.school_id ? schoolUsers(f.school_id) : Promise.resolve([])), [canUsers, f.school_id])
  const cats = categories.length ? categories : Object.keys(TICKET_CATEGORY_LABELS)

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    const errs: Record<string, string> = {}
    if (!f.title.trim()) errs.title = 'Informe o título.'
    else if (f.title.trim().length > 160) errs.title = FIELD_MESSAGES.title
    if (!f.category) errs.category = FIELD_MESSAGES.category
    if (f.assignee.trim() && !/^\S+@\S+\.\S+$/.test(f.assignee.trim())) errs.assignee = 'Informe um e-mail válido.'
    setErrors(errs)
    setFormError('')
    if (Object.keys(errs).length) return
    setBusy(true)
    try {
      await onSave({ ...f, title: f.title.trim(), description: f.description.trim(), assignee: f.assignee.trim().toLowerCase() })
      onClose()
    } catch (err) {
      if (err instanceof ApiError && err.details.length) {
        setErrors(Object.fromEntries(err.details.map((d) => [d.field, FIELD_MESSAGES[d.field] ?? d.reason])))
      }
      setFormError(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      wide
      title={editing ? `Editar chamado nº ${initial.number}` : 'Novo chamado'}
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          <Button variant="primary" type="submit" form="ticket-form" busy={busy}>
            {editing ? 'Salvar alterações' : 'Abrir chamado'}
          </Button>
        </>
      }
    >
      <form id="ticket-form" onSubmit={submit} noValidate className="stack">
        {formError && (
          <p className="notice notice--danger" role="alert">
            {formError}
          </p>
        )}
        <FormGrid>
          <Field label="Título" required error={errors.title} wide>
            <input className="input" value={f.title} maxLength={160} onChange={(e) => set('title', e.target.value)} />
          </Field>
          <Field label="Descrição" error={errors.description} wide hint="O que aconteceu, quem foi afetado e o que já foi tentado.">
            <textarea className="input" rows={5} value={f.description} maxLength={10000} onChange={(e) => set('description', e.target.value)} />
          </Field>
          <Field label="Categoria" required error={errors.category}>
            <select className="input" value={f.category} onChange={(e) => set('category', e.target.value)}>
              <option value="">Escolha…</option>
              {cats.map((c) => (
                <option key={c} value={c}>
                  {categoryLabel(c)}
                </option>
              ))}
            </select>
          </Field>
          {!editing && (
            <Field label="Prioridade" error={errors.priority}>
              <select className="input" value={f.priority} onChange={(e) => set('priority', e.target.value as TicketPriority)}>
                {PRIORITY_ORDER.map((p) => (
                  <option key={p} value={p}>
                    {TICKET_PRIORITY_LABELS[p]}
                  </option>
                ))}
              </select>
            </Field>
          )}
          <h3 className="form-section">Vínculos</h3>
          <Field label="Organização" error={errors.organization_id} hint="Ao escolher só a escola, a organização dela é usada.">
            <select
              className="input"
              value={f.organization_id}
              onChange={(e) => setF((p) => ({ ...p, organization_id: e.target.value, school_id: '', user_id: '' }))}
            >
              <option value="">Nenhuma</option>
              {dir.orgs.map((o) => (
                <option key={o.id} value={o.id}>
                  {o.name}
                </option>
              ))}
            </select>
          </Field>
          <Field label="Escola" error={errors.school_id}>
            <select className="input" value={f.school_id} onChange={(e) => setF((p) => ({ ...p, school_id: e.target.value, user_id: '' }))}>
              <option value="">Nenhuma</option>
              {schoolOptions.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.name}
                </option>
              ))}
            </select>
          </Field>
          {canUsers && (
            <Field
              label="Usuário da escola"
              error={errors.user_id}
              hint={!f.school_id ? 'Escolha a escola para listar os usuários.' : users.error ? `Não foi possível listar: ${users.error}` : undefined}
            >
              <select className="input" value={f.user_id} disabled={!f.school_id || users.loading} onChange={(e) => set('user_id', e.target.value)}>
                <option value="">{users.loading && f.school_id ? 'Carregando…' : 'Nenhum'}</option>
                {(users.data ?? []).map((u) => (
                  <option key={u.id} value={u.id}>
                    {u.name}
                    {u.login ? ` (${u.login})` : ''}
                  </option>
                ))}
              </select>
            </Field>
          )}
          {!editing && (
            <Field label="Responsável" error={errors.assignee} hint="E-mail de um administrador do backoffice. Pode ficar em branco.">
              <input
                className="input"
                type="email"
                list={listId}
                value={f.assignee}
                placeholder={operator?.email}
                onChange={(e) => set('assignee', e.target.value)}
              />
            </Field>
          )}
        </FormGrid>
        {!editing && operator?.email && (
          <datalist id={listId}>
            <option value={operator.email} />
          </datalist>
        )}
      </form>
    </Modal>
  )
}
