import { useMemo, useState } from 'react'
import { Button, ConfirmDialog, DataTable, FilterBar, SearchInput, SelectFilter, StatusBadge, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { useMutation } from '@/hooks/useMutation'
import { formatDate } from '@/utils/format'
import { schoolsApi } from '../services/api'
import type { InviteLink, School, SchoolUser } from '../types'
import { ROLE_LABEL, USER_STATUS, lookup } from '../utils/labels'
import { AddUserForm } from './AddUserForm'
import { InviteBox } from './InviteBox'

type Pending = { kind: 'invite' | 'status'; user: SchoolUser } | null

/** Aba Usuários: pessoas da escola, convite e ativar/desativar (§3.2, §3.3). */
export function UsersTab({ school }: { school: School }) {
  const list = useAsync(() => schoolsApi.users(school.id), [school.id])
  const [text, setText] = useState('')
  const [role, setRole] = useState('')
  const [status, setStatus] = useState('')
  const [adding, setAdding] = useState(false)
  const [invite, setInvite] = useState<InviteLink | null>(null)
  const [pending, setPending] = useState<Pending>(null)

  const rows = useMemo(() => {
    const q = text.trim().toLowerCase()
    return list.data?.filter(
      (u) =>
        (!role || u.role === role) &&
        (!status || u.status === status) &&
        (!q || [u.name, u.login, u.email, u.username].some((v) => (v ?? '').toLowerCase().includes(q))),
    )
  }, [list.data, text, role, status])

  const issue = useMutation((u: SchoolUser) => schoolsApi.invite(u.id), {
    onDone: (i) => {
      setInvite(i)
      setPending(null)
      list.reload()
    },
  })
  const toggle = useMutation((u: SchoolUser) => (u.status === 'disabled' ? schoolsApi.enableUser(u.id) : schoolsApi.disableUser(u.id)), {
    success: 'Situação do usuário atualizada.',
    onDone: () => {
      setPending(null)
      list.reload()
    },
  })

  const columns: Column<SchoolUser>[] = [
    {
      key: 'name',
      header: 'Nome',
      sortValue: (u) => u.name.toLowerCase(),
      render: (u) => (
        <>
          {u.name}
          <div className="cell-sub">{u.email || u.username || u.login}</div>
        </>
      ),
    },
    { key: 'role', header: 'Tipo', sortValue: (u) => u.role, render: (u) => ROLE_LABEL[u.role] ?? u.role },
    {
      key: 'status',
      header: 'Situação',
      sortValue: (u) => u.status,
      render: (u) => {
        const st = lookup(USER_STATUS, u.status)
        return <StatusBadge tone={st.tone}>{st.label}</StatusBadge>
      },
    },
    { key: 'created', header: 'Cadastro', sortValue: (u) => u.created_at, render: (u) => formatDate(u.created_at) },
    {
      key: 'actions',
      header: 'Ações',
      align: 'right',
      render: (u) => (
        <span style={{ display: 'inline-flex', gap: 6 }}>
          {u.status !== 'disabled' && (
            <Button variant="ghost" onClick={() => setPending({ kind: 'invite', user: u })}>
              {u.status === 'active' ? 'Link de senha' : 'Convite'}
            </Button>
          )}
          <Button variant={u.status === 'disabled' ? 'secondary' : 'danger'} onClick={() => setPending({ kind: 'status', user: u })}>
            {u.status === 'disabled' ? 'Reativar' : 'Desativar'}
          </Button>
        </span>
      ),
    },
  ]

  const u = pending?.user
  const dialog =
    pending?.kind === 'invite'
      ? u?.status === 'active'
        ? { title: 'Gerar link de redefinição', message: `${u.name} já tem senha. O link novo permite definir outra, e os links anteriores deixam de valer.`, label: 'Gerar link', danger: false }
        : { title: 'Gerar convite', message: `Um link novo será criado para ${u?.name}. Os links anteriores deixam de valer.`, label: 'Gerar convite', danger: false }
      : u?.status === 'disabled'
        ? { title: 'Reativar usuário', message: `${u.name} volta a ter acesso. Se ainda não definiu a senha, gere um convite.`, label: 'Reativar', danger: false }
        : { title: 'Desativar usuário', message: `${u?.name} não consegue mais entrar, e os convites dessa pessoa deixam de valer. Nenhum dado é excluído.`, label: 'Desativar', danger: true }

  return (
    <>
      {invite && <InviteBox invite={invite} onClose={() => setInvite(null)} />}
      {adding ? (
        <AddUserForm
          school={school}
          onCancel={() => setAdding(false)}
          onAdded={(i) => {
            setInvite(i)
            setAdding(false)
            list.reload()
          }}
        />
      ) : null}
      <FilterBar actions={!adding && <Button variant="primary" onClick={() => setAdding(true)}>Adicionar pessoa</Button>}>
        <SearchInput value={text} onChange={setText} placeholder="Nome, e-mail ou usuário" label="Buscar usuário da escola" />
        <SelectFilter label="Tipo" value={role} onChange={setRole} options={Object.entries(ROLE_LABEL).map(([value, l]) => ({ value, label: l }))} />
        <SelectFilter label="Situação" value={status} onChange={setStatus} options={Object.entries(USER_STATUS).map(([value, s]) => ({ value, label: s.label }))} />
      </FilterBar>
      <DataTable
        columns={columns}
        rows={rows}
        rowKey={(x) => x.id}
        loading={list.loading}
        error={list.error}
        onRetry={list.reload}
        empty={list.data?.length ? 'Nenhum usuário com esses filtros.' : 'Nenhum usuário cadastrado nesta escola.'}
      />
      <ConfirmDialog
        open={!!pending}
        title={dialog.title}
        message={dialog.message}
        confirmLabel={dialog.label}
        danger={dialog.danger}
        busy={issue.busy || toggle.busy}
        onConfirm={() => {
          if (!pending) return
          void (pending.kind === 'invite' ? issue.run(pending.user) : toggle.run(pending.user))
        }}
        onCancel={() => setPending(null)}
      />
    </>
  )
}
