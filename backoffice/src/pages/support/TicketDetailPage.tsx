import { useEffect, useState } from 'react'
import { useParams } from 'react-router-dom'
import { supportApi, TICKET_PRIORITY_LABELS, TICKET_STATUS_LABELS, type Ticket, type TicketPriority, type TicketStatus, type TicketUpdate } from '@/api/support'
import { useAuth } from '@/auth/AuthProvider'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { errorMessage } from '@/services/errors'
import { Async, Button, Card, ConfirmDialog, EmptyState, Field, PageHeader, useToast } from '@/ui'
import { formatDateTime } from '@/utils/format'
import { useDirectory, type Directory } from './directory'
import { TicketForm } from './TicketForm'
import { categoryLabel, EVENT_LABELS, eventDetail, PRIORITY_ORDER, STATUS_ORDER, TicketPriorityBadge, TicketStatusBadge } from './ticketLabels'
import './support.css'

/** Detalhe do chamado (RF-009): dados, andamento, observação interna e histórico. */
export function TicketDetailPage() {
  const { id = '' } = useParams()
  const state = useAsync(() => supportApi.get(id), [id])
  const cats = useAsync(() => supportApi.list().then((r) => r.categories ?? []), [])
  const dir = useDirectory()
  return (
    <Async state={state}>
      {(t) => <TicketView ticket={t} onChange={state.setData} categories={cats.data ?? []} dir={dir} />}
    </Async>
  )
}

function TicketView({ ticket: t, onChange, categories, dir }: { ticket: Ticket; onChange: (t: Ticket) => void; categories: string[]; dir: Directory }) {
  const canEdit = useCan('suporte.editar')
  const toast = useToast()
  const [editing, setEditing] = useState(false)
  const closed = t.status === 'closed'

  return (
    <>
      <PageHeader
        back={{ to: '/suporte', label: 'Suporte' }}
        title={
          <span className="row">
            <span className="mono">#{t.number}</span> {t.title}
          </span>
        }
        subtitle={
          <span className="row">
            <TicketStatusBadge status={t.status} />
            <TicketPriorityBadge priority={t.priority} />
            <span className="muted small">
              Aberto em {formatDateTime(t.opened_at)} por {t.opened_by || 'sistema'}
            </span>
          </span>
        }
        actions={
          canEdit &&
          !closed && (
            <Button onClick={() => setEditing(true)}>Editar dados</Button>
          )
        }
      />
      <div className="ticket-layout">
        <div className="stack">
          <Card title="Dados do chamado">
            <dl className="dl">
              <dt>Categoria</dt>
              <dd>{categoryLabel(t.category)}</dd>
              <dt>Organização</dt>
              <dd>{dir.orgName(t.organization_id) || '—'}</dd>
              <dt>Escola</dt>
              <dd>{dir.schoolName(t.school_id) || '—'}</dd>
              <dt>Usuário</dt>
              <dd>{t.user_name || '—'}</dd>
              <dt>Responsável</dt>
              <dd>{t.assignee || 'Sem responsável'}</dd>
              <dt>Atualizado em</dt>
              <dd>{formatDateTime(t.updated_at)}</dd>
              {t.resolved_at && (
                <>
                  <dt>Resolvido em</dt>
                  <dd>{formatDateTime(t.resolved_at)}</dd>
                </>
              )}
              <dt>Descrição</dt>
              <dd className="pre">{t.description || '—'}</dd>
            </dl>
          </Card>
          <Card title="Histórico">
            {t.events?.length ? (
              <ol className="timeline">
                {t.events.map((e, i) => (
                  <li key={`${e.at}-${i}`} className={e.kind === 'observacao' ? 'ticket-note' : undefined}>
                    <span className="strong">{EVENT_LABELS[e.kind] ?? e.kind}</span>
                    {e.detail && <span className="pre">{eventDetail(e)}</span>}
                    <span className="muted small">
                      {formatDateTime(e.at)} · {e.by || 'sistema'}
                    </span>
                  </li>
                ))}
              </ol>
            ) : (
              <EmptyState title="Sem eventos registrados" />
            )}
          </Card>
        </div>
        {canEdit && (
          <div className="stack">
            <Progress ticket={t} onChange={onChange} />
            <NoteForm ticket={t} onChange={onChange} />
          </div>
        )}
      </div>
      {editing && (
        <TicketForm
          initial={t}
          categories={categories}
          dir={dir}
          onClose={() => setEditing(false)}
          onSave={async (input) => {
            onChange(await supportApi.update(t.id, { edit: input }))
            toast.success('Chamado atualizado.')
          }}
        />
      )}
    </>
  )
}

/** Status, prioridade e responsável. Fechar pede confirmação; fechado só reabre. */
function Progress({ ticket: t, onChange }: { ticket: Ticket; onChange: (t: Ticket) => void }) {
  const { operator } = useAuth()
  const toast = useToast()
  const [status, setStatus] = useState<TicketStatus>(t.status)
  const [priority, setPriority] = useState<TicketPriority>(t.priority)
  const [assignee, setAssignee] = useState(t.assignee)
  const [busy, setBusy] = useState(false)
  const [confirm, setConfirm] = useState<'close' | 'reopen' | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    setStatus(t.status)
    setPriority(t.priority)
    setAssignee(t.assignee)
  }, [t])

  const save = async (u: TicketUpdate) => {
    setBusy(true)
    setError('')
    try {
      onChange(await supportApi.update(t.id, u))
      toast.success('Chamado atualizado.')
      setConfirm(null)
    } catch (e) {
      setError(errorMessage(e))
      setConfirm(null)
    } finally {
      setBusy(false)
    }
  }

  const diff = (): TicketUpdate => {
    const u: TicketUpdate = {}
    if (status !== t.status) u.status = status
    if (priority !== t.priority) u.priority = priority
    if (assignee.trim().toLowerCase() !== t.assignee) u.assignee = assignee.trim().toLowerCase()
    return u
  }
  const changes = diff()
  const dirty = Object.keys(changes).length > 0

  if (t.status === 'closed') {
    return (
      <Card title="Andamento">
        <div className="stack stack--sm">
          <p className="muted">Chamado fechado. Para mexer de novo, reabra.</p>
          {error && (
            <p className="notice notice--danger" role="alert">
              {error}
            </p>
          )}
          <div>
            <Button variant="primary" onClick={() => setConfirm('reopen')}>
              Reabrir chamado
            </Button>
          </div>
        </div>
        {confirm === 'reopen' && (
          <ConfirmDialog
            title="Reabrir chamado"
            message={`O chamado nº ${t.number} volta para "Aberto".`}
            confirmLabel="Reabrir"
            busy={busy}
            onConfirm={() => save({ status: 'open' })}
            onClose={() => setConfirm(null)}
          />
        )}
      </Card>
    )
  }

  return (
    <Card title="Andamento">
      <form
        className="stack"
        onSubmit={(e) => {
          e.preventDefault()
          if (!dirty) return
          if (changes.status === 'closed') setConfirm('close')
          else void save(changes)
        }}
      >
        {error && (
          <p className="notice notice--danger" role="alert">
            {error}
          </p>
        )}
        <Field label="Status">
          <select className="input" value={status} onChange={(e) => setStatus(e.target.value as TicketStatus)}>
            {STATUS_ORDER.map((s) => (
              <option key={s} value={s}>
                {TICKET_STATUS_LABELS[s]}
              </option>
            ))}
          </select>
        </Field>
        <Field label="Prioridade">
          <select className="input" value={priority} onChange={(e) => setPriority(e.target.value as TicketPriority)}>
            {PRIORITY_ORDER.map((p) => (
              <option key={p} value={p}>
                {TICKET_PRIORITY_LABELS[p]}
              </option>
            ))}
          </select>
        </Field>
        <Field label="Responsável" hint="E-mail de um administrador. Em branco tira o responsável.">
          <input className="input" type="email" value={assignee} placeholder={operator?.email} onChange={(e) => setAssignee(e.target.value)} />
        </Field>
        <div className="row">
          <Button variant="primary" type="submit" busy={busy && !confirm} disabled={!dirty}>
            Salvar andamento
          </Button>
          {operator?.email && assignee.trim().toLowerCase() !== operator.email.toLowerCase() && (
            <Button variant="ghost" size="sm" onClick={() => setAssignee(operator.email)}>
              Assumir
            </Button>
          )}
        </div>
      </form>
      {confirm === 'close' && (
        <ConfirmDialog
          danger
          title="Fechar chamado"
          message="Chamado fechado só pode ser reaberto: não aceita outra mudança de status enquanto estiver fechado."
          confirmLabel="Fechar chamado"
          busy={busy}
          onConfirm={() => save(changes)}
          onClose={() => setConfirm(null)}
        />
      )}
    </Card>
  )
}

/** Observação interna: fica no histórico do chamado e não vai para a escola. */
function NoteForm({ ticket: t, onChange }: { ticket: Ticket; onChange: (t: Ticket) => void }) {
  const toast = useToast()
  const [note, setNote] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  return (
    <Card title="Observação interna" subtitle="Só a equipe DIDAX vê. Não é enviada à escola.">
      <form
        className="stack stack--sm"
        onSubmit={async (e) => {
          e.preventDefault()
          if (!note.trim()) return
          setBusy(true)
          setError('')
          try {
            onChange(await supportApi.update(t.id, { note: note.trim() }))
            setNote('')
            toast.success('Observação registrada.')
          } catch (err) {
            setError(errorMessage(err))
          } finally {
            setBusy(false)
          }
        }}
      >
        <Field label="Observação" error={error || undefined}>
          <textarea className="input" rows={4} maxLength={5000} value={note} onChange={(e) => setNote(e.target.value)} />
        </Field>
        <div>
          <Button type="submit" busy={busy} disabled={!note.trim()}>
            Registrar observação
          </Button>
        </div>
      </form>
    </Card>
  )
}
