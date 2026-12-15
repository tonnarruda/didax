import { useCallback, useState } from 'react'

import * as team from '../api/team.js'
import { useSession } from '../app/session.jsx'
import { useResource } from '../app/useResource.js'
import { PageHeader } from '../components/shell/PageHeader.jsx'
import { Badge, Banner, Button, Confirm, CopyField, DataTable, Field, Menu, Modal, PanelState, Tabs } from '../components/ui'
import { describeError } from '../lib/errors.js'
import { absoluteLink } from '../lib/links.js'
import { roleLabel } from '../lib/session.js'
import { actionDone, actionLabel, actionPatch, memberActions, memberStatusLabel, memberStatusTone, seatsText, sortMembers, usesSeat } from '../lib/team.js'
import './TeamPage.css'

const loadMembers = (api, signal) => team.listMembers(api, {}, { signal })
const loadInvites = (api, signal) => team.listInvites(api, { signal })
const loadSeats = (api, signal) => team.seats(api, { signal })

const dateBR = (iso) => new Date(iso).toLocaleDateString('pt-BR', { timeZone: 'America/Sao_Paulo' })

/**
 * Equipe (SPEC-005 FR-85): membros, convites pendentes e vagas. Coordenação e
 * direção convidam professor; só a direção suspende, reativa e troca papel.
 */
export default function TeamPage() {
  const s = useSession()
  const allowed = s.role === 'SCHOOL_ADMIN' || s.role === 'COORDINATOR'
  const members = useResource(loadMembers, allowed)
  const invites = useResource(loadInvites, allowed)
  const seats = useResource(loadSeats, allowed)
  const [tab, setTab] = useState('membros')
  const [inviting, setInviting] = useState(null) // null | {name, email} (vazio = novo)
  const [notice, setNotice] = useState(null)

  const { retry: retryMembers } = members
  const { retry: retryInvites } = invites
  const { retry: retrySeats } = seats
  const refreshAll = useCallback(() => {
    retryMembers()
    retryInvites()
    retrySeats()
  }, [retryMembers, retryInvites, retrySeats])

  if (!allowed) {
    return <PanelState kind="forbidden" title="Sem permissão">A equipe é gerida pela coordenação e pela direção.</PanelState>
  }

  const full = seats.data && seats.data.available <= 0
  return (
    <>
      <PageHeader
        title="Equipe"
        subtitle={seats.data ? seatsText(seats.data) : ' '}
        actions={
          <Button variant="primary" icon="plus" onClick={() => setInviting({ name: '', email: '' })}>
            Convidar professor
          </Button>
        }
      />
      {full && (
        <div className="team__notice">
          <Banner tone="warning" title="Todas as vagas de professor estão ocupadas.">
            Para convidar, suspenda um professor ou peça mais vagas à equipe Didax.
          </Banner>
        </div>
      )}
      {notice && (
        <div className="team__notice">
          <Banner tone={notice.tone} title={notice.title} action={<Button size="sm" variant="ghost" onClick={() => setNotice(null)}>Fechar</Button>}>
            {notice.message}
          </Banner>
        </div>
      )}
      <Tabs
        label="Equipe"
        active={tab}
        onChange={setTab}
        tabs={[
          { id: 'membros', label: `Membros${members.data ? ` (${members.data.items.length})` : ''}` },
          { id: 'convites', label: `Convites pendentes${invites.data ? ` (${invites.data.items.length})` : ''}` },
        ]}
      >
        {tab === 'membros' ? (
          <Members resource={members} onChanged={refreshAll} onNotice={setNotice} />
        ) : (
          <Invites resource={invites} onChanged={refreshAll} onReinvite={(i) => setInviting({ name: i.name, email: i.email })} onNotice={setNotice} />
        )}
      </Tabs>
      <InviteModal
        initial={inviting}
        onClose={() => setInviting(null)}
        onInvited={() => {
          refreshAll()
          setTab('convites')
        }}
      />
    </>
  )
}

function Loaded({ resource, empty, children }) {
  if (resource.loading && !resource.data) return <PanelState kind="loading" title="Carregando" />
  if (resource.error) {
    const d = describeError(resource.error)
    return (
      <PanelState kind={d.kind === 'forbidden' ? 'forbidden' : 'error'} title="Não deu para carregar." action={<Button onClick={resource.retry}>Tentar de novo</Button>}>
        {d.title}
      </PanelState>
    )
  }
  if (!resource.data?.items?.length) return empty
  return children(resource.data.items)
}

function Members({ resource, onChanged, onNotice }) {
  const s = useSession()
  const [pending, setPending] = useState(null) // {member, action}
  const [busy, setBusy] = useState(false)

  const run = async (member, action) => {
    setBusy(true)
    try {
      await team.changeMember(s.api, member.userId, actionPatch[action])
      onNotice({ tone: 'success', title: actionDone(action, member.name) })
      onChanged()
    } catch (err) {
      const d = describeError(err)
      onNotice({ tone: d.tone, title: d.title, message: d.message })
    } finally {
      setBusy(false)
      setPending(null)
    }
  }

  const canAct = s.role === 'SCHOOL_ADMIN'
  const columns = [
    {
      key: 'name',
      label: 'Nome',
      primary: true,
      render: (m) => (
        <span className="team__person">
          <span>{m.name}</span>
          <span className="team__username">{m.username}</span>
        </span>
      ),
    },
    { key: 'email', label: 'E-mail', render: (m) => <span className="team__email">{m.email}</span> },
    { key: 'role', label: 'Papel', render: (m) => roleLabel[m.role] ?? m.role },
    { key: 'status', label: 'Situação', render: (m) => <Badge tone={memberStatusTone[m.status]}>{memberStatusLabel[m.status] ?? m.status}</Badge> },
  ]
  if (canAct) {
    columns.push({
      key: 'actions',
      label: '',
      align: 'end',
      render: (m) => {
        const actions = memberActions(m, s.role, s.user?.id)
        if (!actions.length) return null
        return (
          <Menu
            label={`Ações para ${m.name}`}
            items={actions.map((a) => ({
              label: actionLabel[a],
              danger: a === 'suspend',
              onSelect: () => (a === 'suspend' || usesSeat(a, m) ? setPending({ member: m, action: a }) : run(m, a)),
            }))}
          />
        )
      },
    })
  }

  return (
    <Loaded
      resource={resource}
      empty={<PanelState kind="empty" title="Ninguém na equipe ainda">Convide o primeiro professor.</PanelState>}
    >
      {(items) => (
        <>
          <DataTable caption="Membros da escola" columns={columns} rows={sortMembers(items)} rowKey={(m) => m.userId} />
          <Confirm
            open={Boolean(pending)}
            title={pending?.action === 'suspend' ? `Suspender ${pending?.member.name}?` : `${actionLabel[pending?.action] ?? ''}?`}
            confirmLabel={pending ? actionLabel[pending.action] : ''}
            danger={pending?.action === 'suspend'}
            busy={busy}
            onCancel={() => setPending(null)}
            onConfirm={() => run(pending.member, pending.action)}
          >
            {pending?.action === 'suspend'
              ? 'A pessoa perde o acesso a esta escola na hora e a vaga dela fica livre. Os planos dela continuam na escola. Dá para reativar depois.'
              : 'Esta pessoa passa a ocupar uma vaga de professor.'}
          </Confirm>
        </>
      )}
    </Loaded>
  )
}

function Invites({ resource, onChanged, onReinvite, onNotice }) {
  const s = useSession()
  const [revoking, setRevoking] = useState(null)
  const [busy, setBusy] = useState(false)

  const revoke = async () => {
    setBusy(true)
    try {
      await team.revokeInvite(s.api, revoking.inviteId)
      onNotice({ tone: 'success', title: `Convite de ${revoking.name} cancelado.` })
      onChanged()
    } catch (err) {
      const d = describeError(err)
      onNotice({ tone: d.tone, title: d.title, message: d.message })
    } finally {
      setBusy(false)
      setRevoking(null)
    }
  }

  const columns = [
    { key: 'name', label: 'Nome', primary: true, render: (i) => i.name },
    { key: 'email', label: 'E-mail', render: (i) => <span className="team__email">{i.email}</span> },
    { key: 'role', label: 'Papel', render: (i) => roleLabel[i.role] ?? i.role },
    { key: 'expires', label: 'Vale até', render: (i) => dateBR(i.expiresAt) },
    {
      key: 'actions',
      label: '',
      align: 'end',
      render: (i) => (
        <Menu
          label={`Ações para o convite de ${i.name}`}
          items={[
            ...(i.role === 'TEACHER' ? [{ label: 'Gerar novo link', onSelect: () => onReinvite(i) }] : []),
            { label: 'Cancelar convite', danger: true, onSelect: () => setRevoking(i) },
          ]}
        />
      ),
    },
  ]

  return (
    <Loaded
      resource={resource}
      empty={<PanelState kind="empty" title="Nenhum convite pendente">Quem foi convidado e ainda não entrou aparece aqui.</PanelState>}
    >
      {(items) => (
        <>
          <p className="team__hint">O link do convite só aparece quando ele é criado. Perdeu o link? Gere um novo: o anterior deixa de valer.</p>
          <DataTable caption="Convites pendentes" columns={columns} rows={items} rowKey={(i) => i.inviteId} />
          <Confirm
            open={Boolean(revoking)}
            title={`Cancelar o convite de ${revoking?.name}?`}
            confirmLabel="Cancelar convite"
            danger
            busy={busy}
            onCancel={() => setRevoking(null)}
            onConfirm={revoke}
          >
            O link deixa de funcionar e a vaga fica livre.
          </Confirm>
        </>
      )}
    </Loaded>
  )
}

/** Convidar professor (SPEC-002 FR-21): o link sai na hora e é entregue fora do sistema. */
function InviteModal({ initial, onClose, onInvited }) {
  const s = useSession()
  const open = initial !== null
  const [form, setForm] = useState({ name: '', email: '' })
  const [result, setResult] = useState(null)
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)
  const [lastInitial, setLastInitial] = useState(null)

  // Abriu (ou reabriu para "gerar novo link"): começa do pedido recebido.
  if (initial !== lastInitial) {
    setLastInitial(initial)
    if (initial) {
      setForm(initial)
      setResult(null)
      setError(null)
    }
  }

  const close = () => {
    onClose()
  }

  const submit = async (e) => {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      const r = await team.inviteTeacher(s.api, form.name, form.email)
      setResult({ ...r, name: form.name.trim() })
      onInvited()
    } catch (err) {
      setError(describeError(err))
    } finally {
      setBusy(false)
    }
  }

  const fields = error?.fields ?? {}
  return (
    <Modal
      open={open}
      title={result ? 'Convite criado' : 'Convidar professor'}
      description={result ? null : 'O professor recebe um link para criar a senha e entrar.'}
      onClose={close}
      dismissable={!busy}
      footer={
        result ? (
          <>
            <Button onClick={() => (setResult(null), setForm({ name: '', email: '' }))}>Convidar outro</Button>
            <Button variant="primary" onClick={close}>
              Concluir
            </Button>
          </>
        ) : (
          <>
            <Button onClick={close} disabled={busy}>
              Cancelar
            </Button>
            <Button variant="primary" type="submit" form="invite-form" loading={busy}>
              Criar convite
            </Button>
          </>
        )
      }
    >
      {result ? (
        <div className="team__result">
          <CopyField label={`Link de ${result.name}`} value={absoluteLink(result.link, window.location.origin)} />
          <p className="team__hint">
            Envie por WhatsApp ou e-mail. O link vale até {dateBR(result.expiresAt)} e só pode ser usado uma vez.
          </p>
        </div>
      ) : (
        <form id="invite-form" className="team__form" onSubmit={submit} noValidate>
          {error && error.kind !== 'invalid' && (
            <Banner tone={error.tone} title={error.title}>
              {error.message}
            </Banner>
          )}
          <Field label="Nome" autoComplete="off" required value={form.name} error={fields.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
          <Field label="E-mail" type="email" autoComplete="off" required value={form.email} error={fields.email} onChange={(e) => setForm({ ...form, email: e.target.value })} />
        </form>
      )}
    </Modal>
  )
}
