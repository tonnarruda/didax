import { useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { organizationsApi, ORG_STATUS_LABELS, ORG_TRANSITIONS, type Organization, type OrgStatus } from '@/api/organizations'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { errorMessage } from '@/services/errors'
import { Async, Button, Card, ConfirmDialog, DataTable, Field, Kpi, KpiGrid, Modal, PageHeader, Tabs, useToast } from '@/ui'
import { formatCents, formatCNPJ, formatDate, formatDateTime, formatNumber } from '@/utils/format'
import { AuditTimeline } from '../shared/AuditTimeline'
import { FinanceBadge, OrgStatusBadge, SchoolStatusBadge } from '../shared/labels'
import { OrgForm } from './OrgForm'

/** Detalhe da organização: cadastro, escolas, utilização e histórico (RF-002). */
export function OrganizationDetailPage() {
  const { id = '' } = useParams()
  const state = useAsync(() => organizationsApi.get(id), [id])
  const [tab, setTab] = useState('resumo')
  return (
    <Async state={state}>
      {(o) => (
        <>
          <Header org={o} onChange={state.setData} />
          <Tabs
            label="Seções da organização"
            active={tab}
            onChange={setTab}
            items={[
              { key: 'resumo', label: 'Resumo' },
              { key: 'escolas', label: `Escolas (${o.schools.length})` },
              { key: 'historico', label: 'Histórico' },
            ]}
          />
          {tab === 'resumo' && <Summary org={o} />}
          {tab === 'escolas' && <Schools org={o} />}
          {tab === 'historico' && <History id={o.id} />}
        </>
      )}
    </Async>
  )
}

function Header({ org, onChange }: { org: Organization; onChange: (o: Organization) => void }) {
  const canEdit = useCan('organizacoes.editar')
  const toast = useToast()
  const navigate = useNavigate()
  const [editing, setEditing] = useState(false)
  const [moving, setMoving] = useState(false)
  const [removing, setRemoving] = useState(false)
  const [busy, setBusy] = useState(false)

  return (
    <>
      <PageHeader
        back={{ to: '/organizacoes', label: 'Organizações' }}
        title={
          <span className="row">
            {org.name} <OrgStatusBadge status={org.status} />
          </span>
        }
        subtitle={org.cnpj ? `CNPJ ${formatCNPJ(org.cnpj)}` : org.legal_name || undefined}
        actions={
          canEdit && (
            <>
              <Button onClick={() => setEditing(true)}>Editar</Button>
              <Button variant="primary" onClick={() => setMoving(true)}>
                Alterar status
              </Button>
              {org.schools.length === 0 && (
                <Button variant="ghost" onClick={() => setRemoving(true)}>
                  Excluir
                </Button>
              )}
            </>
          )
        }
      />
      {editing && (
        <OrgForm
          initial={org}
          onClose={() => setEditing(false)}
          onSave={async (p) => {
            onChange(await organizationsApi.update(org.id, p))
            toast.success('Organização atualizada.')
          }}
        />
      )}
      {moving && <StatusDialog org={org} onClose={() => setMoving(false)} onDone={onChange} />}
      {removing && (
        <ConfirmDialog
          danger
          title="Excluir organização"
          message="A organização nunca teve escola e será apagada. Organizações com histórico são encerradas, não excluídas."
          confirmLabel="Excluir"
          busy={busy}
          onClose={() => setRemoving(false)}
          onConfirm={async () => {
            setBusy(true)
            try {
              await organizationsApi.remove(org.id)
              toast.success('Organização excluída.')
              navigate('/organizacoes')
            } catch (e) {
              toast.error(errorMessage(e))
            } finally {
              setBusy(false)
            }
          }}
        />
      )}
    </>
  )
}

const STATUS_EFFECT: Partial<Record<OrgStatus, string>> = {
  suspended: 'As escolas ativas da organização serão suspensas: professores, coordenação e alunos perdem o acesso até a reativação.',
  canceled: 'O relacionamento é encerrado e as escolas ativas são suspensas. Nenhum dado é apagado.',
  active: 'Ao reativar uma organização suspensa, voltam só as escolas que a suspensão dela tinha suspendido.',
}

function StatusDialog({ org, onClose, onDone }: { org: Organization; onClose: () => void; onDone: (o: Organization) => void }) {
  const toast = useToast()
  const options = ORG_TRANSITIONS[org.status]
  const [to, setTo] = useState<OrgStatus>(options[0])
  const [reason, setReason] = useState('')
  const [busy, setBusy] = useState(false)
  const needsReason = to === 'suspended' || to === 'canceled'
  return (
    <Modal
      title="Alterar status"
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          <Button
            variant={needsReason ? 'danger' : 'primary'}
            busy={busy}
            disabled={needsReason && !reason.trim()}
            onClick={async () => {
              setBusy(true)
              try {
                onDone(await organizationsApi.setStatus(org.id, to, reason.trim()))
                toast.success(`Status alterado para ${ORG_STATUS_LABELS[to]}.`)
                onClose()
              } catch (e) {
                toast.error(errorMessage(e))
              } finally {
                setBusy(false)
              }
            }}
          >
            Confirmar
          </Button>
        </>
      }
    >
      <div className="stack">
        <p>
          Hoje: <OrgStatusBadge status={org.status} />
        </p>
        <Field label="Novo status">
          <select className="input" value={to} onChange={(e) => setTo(e.target.value as OrgStatus)}>
            {options.map((s) => (
              <option key={s} value={s}>
                {ORG_STATUS_LABELS[s]}
              </option>
            ))}
          </select>
        </Field>
        {STATUS_EFFECT[to] && <p className={`notice ${needsReason ? 'notice--warn' : ''}`}>{STATUS_EFFECT[to]}</p>}
        <Field label="Motivo" required={needsReason} hint="Vai para a auditoria.">
          <textarea className="input" rows={3} value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
        </Field>
      </div>
    </Modal>
  )
}

function Summary({ org }: { org: Organization }) {
  const a = org.address
  const addr = [a.street && `${a.street}, ${a.number}`, a.complement, a.district, a.city && `${a.city}/${a.uf}`, a.cep].filter(Boolean).join(' · ')
  return (
    <div className="stack">
      <KpiGrid>
        <Kpi label="Escolas ativas" value={formatNumber(org.schools_active)} hint={org.schools_suspended ? `${org.schools_suspended} suspensa(s)` : undefined} />
        <Kpi label="Alunos" value={formatNumber(org.students)} />
        <Kpi label="Professores ativos" value={formatNumber(org.teachers)} />
        <Kpi label="Mensalidade" value={formatCents(org.monthly_cents)} to="/contratos" />
        <Kpi label="Em atraso" value={formatCents(org.overdue_cents)} tone={org.overdue_cents > 0 ? 'danger' : undefined} to="/financeiro" />
        <Kpi label="Contrato até" value={formatDate(org.contract_ends_on)} tone={org.expiring ? 'warn' : undefined} hint={org.expiring ? 'Vence em breve' : undefined} />
      </KpiGrid>
      <div className="grid-2">
        <Card title="Cadastro">
          <dl className="dl">
            <dt>Razão social</dt>
            <dd>{org.legal_name || '—'}</dd>
            <dt>CNPJ</dt>
            <dd>{org.cnpj ? formatCNPJ(org.cnpj) : '—'}</dd>
            <dt>E-mail</dt>
            <dd>{org.email || '—'}</dd>
            <dt>Telefone</dt>
            <dd>{org.phone || '—'}</dd>
            <dt>Endereço</dt>
            <dd>{addr || '—'}</dd>
            <dt>Cadastrada em</dt>
            <dd>{formatDateTime(org.created_at)}</dd>
            <dt>Financeiro</dt>
            <dd>
              <FinanceBadge value={org.finance} />
            </dd>
          </dl>
        </Card>
        <Card title="Responsáveis">
          <dl className="dl">
            <dt>Comercial</dt>
            <dd>{[org.commercial_contact.name, org.commercial_contact.email, org.commercial_contact.phone].filter(Boolean).join(' · ') || '—'}</dd>
            <dt>Administrativo</dt>
            <dd>{[org.admin_contact.name, org.admin_contact.email, org.admin_contact.phone].filter(Boolean).join(' · ') || '—'}</dd>
            <dt>Observações internas</dt>
            <dd className="pre">{org.notes || '—'}</dd>
          </dl>
        </Card>
      </div>
    </div>
  )
}

function Schools({ org }: { org: Organization }) {
  const navigate = useNavigate()
  return (
    <DataTable
      rows={org.schools}
      rowKey={(s) => s.id}
      onRowClick={(s) => navigate(`/escolas/${s.id}`)}
      exportName={`escolas-${org.name}`}
      emptyTitle="Nenhuma escola vinculada"
      emptyMessage={
        <>
          Cadastre uma escola em <Link to="/escolas">Escolas e unidades</Link> escolhendo esta organização, ou transfira uma escola pela página dela.
        </>
      }
      columns={[
        { key: 'name', header: 'Escola', primary: true, sort: (s) => s.name, csv: (s) => s.name, render: (s) => <span className="cell-title">{s.name}</span> },
        { key: 'status', header: 'Situação', csv: (s) => s.status, render: (s) => <SchoolStatusBadge status={s.status} /> },
        { key: 'students', header: 'Alunos', align: 'right', sort: (s) => s.students, csv: (s) => s.students, render: (s) => formatNumber(s.students) },
        { key: 'teachers', header: 'Professores', align: 'right', sort: (s) => s.teachers, csv: (s) => s.teachers, render: (s) => formatNumber(s.teachers) },
        { key: 'linked', header: 'Vinculada em', sort: (s) => s.linked_at, csv: (s) => s.linked_at, render: (s) => formatDate(s.linked_at) },
      ]}
    />
  )
}

function History({ id }: { id: string }) {
  const state = useAsync(() => organizationsApi.history(id).then((r) => r.items), [id])
  return <Card title="Histórico de alterações">{<Async state={state}>{(items) => <AuditTimeline items={items} />}</Async>}</Card>
}
