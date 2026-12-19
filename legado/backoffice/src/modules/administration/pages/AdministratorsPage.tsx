import { useCallback, useState } from 'react'
import { Link } from 'react-router-dom'
import { useAuth } from '@/auth/AuthProvider'
import { Button, ConfirmDialog, DataTable, PageHeader, StatusBadge, type Column } from '@/components'
import { useMutation } from '@/hooks/useMutation'
import { formatDateTime } from '@/utils/format'
import { ROLE_LABELS, type Role } from '@/types/auth'
import { CreateOperatorForm } from '../components/CreateOperatorForm'
import { RoleSelect } from '../components/RoleSelect'
import { TemporaryPasswordPanel } from '../components/TemporaryPasswordPanel'
import { useOperators } from '../hooks/useOperators'
import { administrationApi } from '../services/api'
import { STATUS_LABELS, type AdminOperator, type CreateOperatorInput } from '../types'

interface Created {
  name: string
  email: string
  password: string
}

/** Administradores (§3.7): cadastrar, trocar perfil, ativar/desativar, último acesso e atividades. */
export function AdministratorsPage() {
  const { operator: me } = useAuth()
  const list = useOperators()
  const [creating, setCreating] = useState(false)
  const [created, setCreated] = useState<Created | null>(null)
  const [roleTarget, setRoleTarget] = useState<{ op: AdminOperator; role: Role } | null>(null)
  const [statusTarget, setStatusTarget] = useState<AdminOperator | null>(null)

  const create = useMutation(useCallback((input: CreateOperatorInput) => administrationApi.createOperator(input), []), {
    success: 'Administrador cadastrado.',
  })
  const changeRole = useMutation(useCallback((id: string, role: Role) => administrationApi.setRole(id, role), []), { success: 'Perfil atualizado.' })
  const changeStatus = useMutation(
    useCallback((op: AdminOperator) => (op.status === 'active' ? administrationApi.disable(op.id) : administrationApi.enable(op.id)), []),
  )

  async function submitCreate(input: CreateOperatorInput) {
    const res = await create.run(input)
    if (!res) return
    setCreating(false)
    setCreated({ name: res.operator.name, email: res.operator.email, password: res.temporary_password })
    list.reload()
  }

  async function confirmRole() {
    if (!roleTarget) return
    const res = await changeRole.run(roleTarget.op.id, roleTarget.role)
    setRoleTarget(null)
    if (res) list.reload()
  }

  async function confirmStatus() {
    if (!statusTarget) return
    const res = await changeStatus.run(statusTarget)
    setStatusTarget(null)
    if (res) list.reload()
  }

  const isMe = (op: AdminOperator) => op.id === me?.id

  const columns: Column<AdminOperator>[] = [
    {
      key: 'name',
      header: 'Nome',
      sortValue: (o) => o.name.toLowerCase(),
      render: (o) => (
        <>
          {o.name}
          {isMe(o) && <span className="cell-sub">Você</span>}
        </>
      ),
    },
    { key: 'email', header: 'E-mail', sortValue: (o) => o.email, render: (o) => o.email },
    { key: 'role', header: 'Perfil', sortValue: (o) => ROLE_LABELS[o.role] ?? o.role, render: (o) => ROLE_LABELS[o.role] ?? o.role },
    {
      key: 'status',
      header: 'Situação',
      sortValue: (o) => o.status,
      render: (o) => <StatusBadge tone={o.status === 'active' ? 'ok' : 'neutral'}>{STATUS_LABELS[o.status] ?? o.status}</StatusBadge>,
    },
    {
      key: 'last',
      header: 'Último acesso',
      sortValue: (o) => o.last_login_at ?? '',
      render: (o) => (o.last_login_at ? formatDateTime(o.last_login_at) : <span className="muted">Nunca entrou</span>),
    },
    {
      key: 'actions',
      header: 'Ações',
      render: (o) => (
        <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
          <Button variant="ghost" onClick={() => setRoleTarget({ op: o, role: o.role })} aria-label={`Trocar perfil de ${o.name}`}>
            Trocar perfil
          </Button>
          {o.status === 'active' ? (
            <Button
              variant="ghost"
              onClick={() => setStatusTarget(o)}
              disabled={isMe(o)}
              title={isMe(o) ? 'Você não pode desativar a própria conta.' : undefined}
              aria-label={`Desativar ${o.name}`}
            >
              Desativar
            </Button>
          ) : (
            <Button variant="ghost" onClick={() => setStatusTarget(o)} aria-label={`Ativar ${o.name}`}>
              Ativar
            </Button>
          )}
          <Link className="btn btn--ghost" to={`/admin/auditoria?operator_id=${encodeURIComponent(o.id)}`}>
            Atividades
          </Link>
        </div>
      ),
    },
  ]

  const disabling = statusTarget?.status === 'active'

  return (
    <>
      <PageHeader
        title="Administradores"
        subtitle="Pessoas da equipe DIDAX com acesso ao backoffice. As escolas não acessam o backoffice."
        actions={
          !creating && (
            <Button variant="primary" onClick={() => setCreating(true)}>
              Cadastrar administrador
            </Button>
          )
        }
      />

      {created && <TemporaryPasswordPanel {...created} onClose={() => setCreated(null)} />}
      {creating && <CreateOperatorForm busy={create.busy} onSubmit={submitCreate} onCancel={() => setCreating(false)} />}

      <DataTable
        columns={columns}
        rows={list.data}
        rowKey={(o) => o.id}
        loading={list.loading}
        error={list.error}
        onRetry={list.reload}
        empty="Nenhum administrador cadastrado."
      />

      <ConfirmDialog
        open={!!roleTarget}
        title="Trocar perfil"
        message={
          roleTarget && (
            <>
              <p>
                Perfil atual de <strong>{roleTarget.op.name}</strong>: {ROLE_LABELS[roleTarget.op.role]}. A mudança vale na próxima requisição da pessoa.
              </p>
              <RoleSelect value={roleTarget.role} onChange={(role) => setRoleTarget((t) => (t ? { ...t, role } : t))} />
            </>
          )
        }
        confirmLabel="Salvar perfil"
        busy={changeRole.busy}
        onConfirm={() => {
          if (roleTarget && roleTarget.role !== roleTarget.op.role) void confirmRole()
          else setRoleTarget(null)
        }}
        onCancel={() => setRoleTarget(null)}
      />

      <ConfirmDialog
        open={!!statusTarget}
        title={disabling ? 'Desativar administrador' : 'Ativar administrador'}
        message={
          statusTarget &&
          (disabling ? (
            <p>
              <strong>{statusTarget.name}</strong> ({statusTarget.email}) perde o acesso ao backoffice imediatamente.
            </p>
          ) : (
            <p>
              <strong>{statusTarget.name}</strong> ({statusTarget.email}) volta a acessar o backoffice com o perfil {ROLE_LABELS[statusTarget.role]}.
            </p>
          ))
        }
        confirmLabel={disabling ? 'Desativar' : 'Ativar'}
        danger={disabling}
        busy={changeStatus.busy}
        onConfirm={() => void confirmStatus()}
        onCancel={() => setStatusTarget(null)}
      />
    </>
  )
}
