import { useMemo, useState } from 'react'
import { schoolOpsApi, type InviteLink, type SchoolUser } from '@/api/schoolOps'
import type { School } from '@/api/schools'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { ApiError, errorMessage } from '@/services/errors'
import { Button, DataTable, Field, FormGrid, matches, Modal, SearchInput, SelectFilter, type Column } from '@/ui'
import { formatDate } from '@/utils/format'
import { ROLE_LABELS, roleLabel, STAFF_ROLES, USER_STATUS_LABELS, UserStatusBadge, userStatusLabel } from '../../users/labels'
import { InviteLinkModal, UserActions } from '../../users/UserActions'

/** Aba Usuários: pessoas da escola, convite da gestão, desativar/reativar. */
export function UsersTab({ school }: { school: School }) {
  const canEdit = useCan('usuarios.editar')
  const state = useAsync(() => schoolOpsApi.users(school.id), [school.id])
  const [q, setQ] = useState('')
  const [role, setRole] = useState('')
  const [status, setStatus] = useState('')
  const [adding, setAdding] = useState(false)
  const [invite, setInvite] = useState<InviteLink>()

  const rows = useMemo(
    () => state.data?.filter((u) => (!role || u.role === role) && (!status || u.status === status) && matches(q, u.name, u.email, u.username, u.login)),
    [state.data, q, role, status],
  )

  function patch(id: string, st: string) {
    if (state.data) state.setData(state.data.map((u) => (u.id === id ? { ...u, status: st } : u)))
  }

  const columns: Column<SchoolUser>[] = [
    {
      key: 'name', header: 'Nome', primary: true, sort: (u) => u.name.toLowerCase(), csv: (u) => u.name,
      render: (u) => <span className="cell-title">{u.name}</span>,
    },
    { key: 'email', header: 'E-mail ou usuário', sort: (u) => u.email || u.login, csv: (u) => u.email || u.username || u.login, render: (u) => <span className="ellipsis">{u.email || u.username || u.login}</span> },
    { key: 'role', header: 'Perfil', sort: (u) => u.role, csv: (u) => roleLabel(u.role), render: (u) => roleLabel(u.role) },
    { key: 'status', header: 'Situação', sort: (u) => u.status, csv: (u) => userStatusLabel(u.status), render: (u) => <UserStatusBadge status={u.status} /> },
    {
      key: 'classes', header: 'Turmas', hideOnMobile: true, csv: (u) => u.classes.map((c) => c.name).join(', '),
      render: (u) => (u.classes.length ? <span className="ellipsis" title={u.classes.map((c) => c.name).join(', ')}>{u.classes.length}</span> : '—'),
    },
    { key: 'created', header: 'Cadastrado em', hideOnMobile: true, sort: (u) => u.created_at, csv: (u) => u.created_at, render: (u) => formatDate(u.created_at) },
  ]
  if (canEdit) columns.push({ key: 'actions', header: 'Ações', render: (u) => <UserActions user={u} onChanged={(st) => patch(u.id, st)} /> })

  return (
    <div className="stack">
      <DataTable
        columns={columns}
        rows={rows}
        rowKey={(u) => u.id}
        loading={state.loading}
        error={state.error}
        onRetry={state.reload}
        exportName={`usuarios-${school.id}`}
        caption={`Pessoas de ${school.name}`}
        emptyTitle={q || role || status ? 'Ninguém com esses filtros' : 'Nenhuma pessoa cadastrada'}
        emptyMessage={!(q || role || status) && canEdit ? 'Comece pela direção: “Adicionar pessoa” gera o link de convite.' : undefined}
        toolbar={
          <>
            <SearchInput value={q} onChange={setQ} placeholder="Nome ou e-mail" label="Buscar pessoa" />
            <SelectFilter label="Perfil" value={role} onChange={setRole} options={Object.entries(ROLE_LABELS).map(([value, label]) => ({ value, label }))} />
            <SelectFilter label="Situação" value={status} onChange={setStatus} options={Object.entries(USER_STATUS_LABELS).map(([value, label]) => ({ value, label }))} />
            {canEdit && (
              <Button variant="primary" onClick={() => setAdding(true)}>
                Adicionar pessoa
              </Button>
            )}
          </>
        }
      />
      <p className="muted small">Professores são convidados pela própria escola e alunos são cadastrados pela coordenação. Senhas nunca aparecem aqui.</p>
      {adding && (
        <AddUserDialog
          school={school}
          onClose={() => setAdding(false)}
          onAdded={(inv) => {
            setAdding(false)
            setInvite(inv)
            state.reload()
          }}
        />
      )}
      {invite && <InviteLinkModal invite={invite} onClose={() => setInvite(undefined)} />}
    </div>
  )
}

/** Cadastro de uma pessoa da gestão (SPEC-025 BO-02); devolve o link de convite. */
function AddUserDialog({ school, onClose, onAdded }: { school: School; onClose: () => void; onAdded: (i: InviteLink) => void }) {
  const [role, setRole] = useState('diretor')
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [formError, setFormError] = useState<string>()
  const [busy, setBusy] = useState(false)
  const hasContact = !!(school.contact?.name && school.contact?.email)

  async function submit() {
    const e: Record<string, string> = {}
    if (!name.trim()) e.name = 'Informe o nome.'
    if (!/^[^\s@,;]+@[^\s@,;]+$/.test(email.trim())) e.email = 'E-mail inválido.'
    setErrors(e)
    if (Object.keys(e).length) return
    setBusy(true)
    setFormError(undefined)
    try {
      onAdded(await schoolOpsApi.addUser(school.id, { role, name: name.trim(), email: email.trim() }))
    } catch (err) {
      if (err instanceof ApiError && err.details.length) setErrors(Object.fromEntries(err.details.map((d) => [d.field, d.reason === 'required' ? 'Obrigatório.' : 'Valor inválido.'])))
      setFormError(err instanceof ApiError && err.isConflict ? 'Esta pessoa já está cadastrada. Gere um novo convite pela lista.' : errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      title="Adicionar pessoa da gestão"
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          <Button variant="primary" busy={busy} onClick={() => void submit()}>
            Salvar e gerar convite
          </Button>
        </>
      }
    >
      <form
        className="stack"
        noValidate
        aria-label="Adicionar pessoa"
        onSubmit={(ev) => {
          ev.preventDefault()
          void submit()
        }}
      >
        <p className="muted">Aqui entra só a gestão da escola. O link de convite aparece ao salvar, para você copiar e enviar.</p>
        {formError && (
          <p className="notice notice--danger" role="alert">
            {formError}
          </p>
        )}
        <FormGrid>
          <Field label="Perfil" error={errors.role}>
            <select className="input" value={role} onChange={(ev) => setRole(ev.target.value)}>
              {STAFF_ROLES.map((r) => (
                <option key={r} value={r}>
                  {ROLE_LABELS[r]}
                </option>
              ))}
            </select>
          </Field>
          <Field label="Nome" required error={errors.name}>
            <input className="input" value={name} maxLength={120} onChange={(ev) => setName(ev.target.value)} />
          </Field>
          <Field label="E-mail" required error={errors.email} wide>
            <input className="input" type="email" value={email} onChange={(ev) => setEmail(ev.target.value)} />
          </Field>
        </FormGrid>
        {hasContact && (
          <div>
            <Button
              size="sm"
              variant="ghost"
              onClick={() => {
                setName(school.contact.name)
                setEmail(school.contact.email)
              }}
            >
              Usar dados do responsável pelo cadastro
            </Button>
          </div>
        )}
        <button type="submit" hidden />
      </form>
    </Modal>
  )
}
