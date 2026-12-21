import { useMemo, useState, type FormEvent } from 'react'
import { operatorsApi, OPERATOR_STATUS_LABELS, type AdminOperator, type CreatedOperator, type OperatorInput } from '@/api/operators'
import { useAuth } from '@/auth/AuthProvider'
import { useAsync } from '@/hooks/useAsync'
import { ApiError, errorMessage } from '@/services/errors'
import { ROLE_LABELS, type Role } from '@/types/auth'
import { Badge, Button, ConfirmDialog, DataTable, Field, FormGrid, matches, Modal, SearchInput, SelectFilter, useToast, type Column } from '@/ui'
import { formatDateTime } from '@/utils/format'

const ROLES = Object.keys(ROLE_LABELS) as Role[]

const ROLE_HINTS: Record<Role, string> = {
  super_admin: 'Acesso total, inclusive administradores e configurações.',
  operacional: 'Organizações, escolas, usuários e suporte.',
  financeiro: 'Contratos, cobranças e indicadores financeiros.',
  tecnico: 'IA, provedores, monitoramento e configurações técnicas.',
}

/** Administradores do backoffice (RF-011): cadastro, perfil e acesso. */
export function AdministratorsTab() {
  const { operator: me } = useAuth()
  const toast = useToast()
  const state = useAsync(() => operatorsApi.list(), [])
  const [q, setQ] = useState('')
  const [role, setRole] = useState('')
  const [status, setStatus] = useState('')
  const [creating, setCreating] = useState(false)
  const [created, setCreated] = useState<CreatedOperator | null>(null)
  const [changingRole, setChangingRole] = useState<AdminOperator | null>(null)
  const [toggling, setToggling] = useState<AdminOperator | null>(null)
  const [busy, setBusy] = useState(false)

  const rows = useMemo(
    () => state.data?.filter((o) => (!role || o.role === role) && (!status || o.status === status) && matches(q, o.name, o.email)),
    [state.data, q, role, status],
  )
  const replace = (o: AdminOperator) => state.setData((state.data ?? []).map((x) => (x.id === o.id ? o : x)))

  const columns: Column<AdminOperator>[] = [
    {
      key: 'name', header: 'Administrador', primary: true, sort: (o) => (o.name || o.email).toLowerCase(), csv: (o) => `${o.name} <${o.email}>`,
      render: (o) => (
        <>
          <span className="cell-title">
            {o.name || o.email}
            {o.id === me?.id && <span className="muted small"> (você)</span>}
          </span>
          <span className="cell-sub">{o.email}</span>
        </>
      ),
    },
    { key: 'role', header: 'Perfil', sort: (o) => ROLE_LABELS[o.role] ?? o.role, csv: (o) => ROLE_LABELS[o.role] ?? o.role, render: (o) => ROLE_LABELS[o.role] ?? o.role },
    {
      key: 'status', header: 'Situação', sort: (o) => o.status, csv: (o) => OPERATOR_STATUS_LABELS[o.status] ?? o.status,
      render: (o) => <Badge tone={o.status === 'active' ? 'ok' : 'neutral'}>{OPERATOR_STATUS_LABELS[o.status] ?? o.status}</Badge>,
    },
    { key: 'created', header: 'Cadastrado em', hideOnMobile: true, sort: (o) => o.created_at, csv: (o) => formatDateTime(o.created_at), render: (o) => formatDateTime(o.created_at) },
    { key: 'last', header: 'Último acesso', sort: (o) => o.last_login_at ?? '', csv: (o) => formatDateTime(o.last_login_at), render: (o) => (o.last_login_at ? formatDateTime(o.last_login_at) : <span className="muted">Nunca entrou</span>) },
    {
      key: 'actions', header: 'Ações',
      render: (o) =>
        o.id === me?.id ? (
          <span className="muted small">Sua conta</span>
        ) : (
          <div className="row">
            <Button size="sm" variant="ghost" onClick={() => setChangingRole(o)} disabled={o.status !== 'active'}>
              Trocar perfil
            </Button>
            <Button size="sm" variant={o.status === 'active' ? 'ghost' : 'secondary'} onClick={() => setToggling(o)}>
              {o.status === 'active' ? 'Desativar' : 'Reativar'}
            </Button>
          </div>
        ),
    },
  ]
  return (
    <div className="stack">
      <div className="row row--between">
        <p className="muted small">Quem desativa perde o acesso na hora. Ninguém desativa a própria conta, e sempre fica pelo menos um Super Admin ativo.</p>
        <Button variant="primary" onClick={() => setCreating(true)}>
          Novo administrador
        </Button>
      </div>
      <DataTable
        columns={columns}
        rows={rows}
        rowKey={(o) => o.id}
        loading={state.loading}
        error={state.error}
        onRetry={state.reload}
        exportName="administradores"
        emptyTitle={q || role || status ? 'Nenhum administrador com esses filtros' : 'Nenhum administrador'}
        toolbar={
          <>
            <SearchInput value={q} onChange={setQ} placeholder="Nome ou e-mail" />
            <SelectFilter label="Perfil" value={role} onChange={setRole} options={ROLES.map((r) => ({ value: r, label: ROLE_LABELS[r] }))} />
            <SelectFilter label="Situação" value={status} onChange={setStatus} options={Object.entries(OPERATOR_STATUS_LABELS).map(([value, label]) => ({ value, label }))} />
          </>
        }
      />
      {creating && (
        <CreateOperator
          onClose={() => setCreating(false)}
          onCreated={(r) => {
            setCreating(false)
            setCreated(r)
            state.setData([...(state.data ?? []), r.operator])
          }}
        />
      )}
      {created && <TemporaryPassword result={created} onClose={() => setCreated(null)} />}
      {changingRole && (
        <RoleDialog
          operator={changingRole}
          onClose={() => setChangingRole(null)}
          onDone={(o) => {
            replace(o)
            setChangingRole(null)
          }}
        />
      )}
      {toggling && (
        <ConfirmDialog
          danger={toggling.status === 'active'}
          title={toggling.status === 'active' ? 'Desativar administrador' : 'Reativar administrador'}
          message={
            toggling.status === 'active'
              ? `${toggling.name || toggling.email} perde o acesso ao backoffice imediatamente. Dá para reativar depois.`
              : `${toggling.name || toggling.email} volta a entrar no backoffice com o perfil ${ROLE_LABELS[toggling.role] ?? toggling.role}.`
          }
          confirmLabel={toggling.status === 'active' ? 'Desativar' : 'Reativar'}
          busy={busy}
          onClose={() => setToggling(null)}
          onConfirm={async () => {
            setBusy(true)
            try {
              const o = toggling.status === 'active' ? await operatorsApi.disable(toggling.id) : await operatorsApi.enable(toggling.id)
              replace(o)
              toast.success(o.status === 'active' ? 'Administrador reativado.' : 'Administrador desativado.')
              setToggling(null)
            } catch (e) {
              toast.error(errorMessage(e))
            } finally {
              setBusy(false)
            }
          }}
        />
      )}
    </div>
  )
}

function CreateOperator({ onClose, onCreated }: { onClose: () => void; onCreated: (r: CreatedOperator) => void }) {
  const [f, setF] = useState<OperatorInput>({ name: '', email: '', role: 'operacional' })
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [formError, setFormError] = useState('')
  const [busy, setBusy] = useState(false)

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    const errs: Record<string, string> = {}
    if (!f.name.trim()) errs.name = 'Informe o nome.'
    if (!/^\S+@\S+\.\S+$/.test(f.email.trim())) errs.email = 'Informe um e-mail válido.'
    setErrors(errs)
    setFormError('')
    if (Object.keys(errs).length) return
    setBusy(true)
    try {
      onCreated(await operatorsApi.create({ name: f.name.trim(), email: f.email.trim().toLowerCase(), role: f.role }))
    } catch (err) {
      if (err instanceof ApiError && err.details.length) setErrors(Object.fromEntries(err.details.map((d) => [d.field, d.field === 'email' ? 'E-mail inválido ou já cadastrado.' : d.reason])))
      setFormError(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      title="Novo administrador"
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          <Button variant="primary" type="submit" form="operator-form" busy={busy}>
            Cadastrar
          </Button>
        </>
      }
    >
      <form id="operator-form" className="stack" onSubmit={submit} noValidate>
        {formError && (
          <p className="notice notice--danger" role="alert">
            {formError}
          </p>
        )}
        <FormGrid>
          <Field label="Nome" required error={errors.name} wide>
            <input className="input" value={f.name} maxLength={120} onChange={(e) => setF({ ...f, name: e.target.value })} />
          </Field>
          <Field label="E-mail" required error={errors.email} wide>
            <input className="input" type="email" value={f.email} onChange={(e) => setF({ ...f, email: e.target.value })} />
          </Field>
          <Field label="Perfil" required hint={ROLE_HINTS[f.role]} wide>
            <select className="input" value={f.role} onChange={(e) => setF({ ...f, role: e.target.value as Role })}>
              {ROLES.map((r) => (
                <option key={r} value={r}>
                  {ROLE_LABELS[r]}
                </option>
              ))}
            </select>
          </Field>
        </FormGrid>
        <p className="muted small">O sistema gera uma senha provisória, mostrada uma única vez na próxima tela.</p>
      </form>
    </Modal>
  )
}

/** Senha provisória: aparece só aqui, uma vez. Ao fechar, não há como ver de novo. */
function TemporaryPassword({ result, onClose }: { result: CreatedOperator; onClose: () => void }) {
  const [copied, setCopied] = useState(false)
  const toast = useToast()
  return (
    <Modal
      title="Administrador cadastrado"
      onClose={onClose}
      footer={
        <Button variant="primary" onClick={onClose}>
          Já anotei, fechar
        </Button>
      }
    >
      <div className="stack">
        <p>
          Envie a senha provisória a <strong>{result.operator.name || result.operator.email}</strong> por um canal seguro. Ela não aparece de novo.
        </p>
        <div className="password-box">
          <code className="password-box__value" aria-label="Senha provisória">
            {result.temporary_password}
          </code>
          <Button
            size="sm"
            onClick={async () => {
              try {
                await navigator.clipboard.writeText(result.temporary_password)
                setCopied(true)
              } catch {
                toast.error('Não foi possível copiar. Selecione a senha e copie manualmente.')
              }
            }}
          >
            {copied ? 'Copiada' : 'Copiar senha'}
          </Button>
        </div>
        <p className="notice notice--warn">Ao fechar esta janela a senha some. Se perder, desative e cadastre de novo.</p>
      </div>
    </Modal>
  )
}

function RoleDialog({ operator: o, onClose, onDone }: { operator: AdminOperator; onClose: () => void; onDone: (o: AdminOperator) => void }) {
  const toast = useToast()
  const [role, setRole] = useState<Role>(o.role)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  return (
    <Modal
      title={`Trocar perfil de ${o.name || o.email}`}
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          <Button
            variant="primary"
            busy={busy}
            disabled={role === o.role}
            onClick={async () => {
              setBusy(true)
              setError('')
              try {
                const r = await operatorsApi.setRole(o.id, role)
                toast.success(`Perfil alterado para ${ROLE_LABELS[r.role] ?? r.role}.`)
                onDone(r)
              } catch (e) {
                setError(errorMessage(e))
              } finally {
                setBusy(false)
              }
            }}
          >
            Trocar perfil
          </Button>
        </>
      }
    >
      <div className="stack">
        {error && (
          <p className="notice notice--danger" role="alert">
            {error}
          </p>
        )}
        <p className="muted">
          Perfil atual: <strong>{ROLE_LABELS[o.role] ?? o.role}</strong>. A troca fica registrada na auditoria.
        </p>
        <Field label="Novo perfil" hint={ROLE_HINTS[role]}>
          <select className="input" value={role} onChange={(e) => setRole(e.target.value as Role)}>
            {ROLES.map((r) => (
              <option key={r} value={r}>
                {ROLE_LABELS[r]}
              </option>
            ))}
          </select>
        </Field>
      </div>
    </Modal>
  )
}
