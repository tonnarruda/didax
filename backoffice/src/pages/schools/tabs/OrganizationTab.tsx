import { useState } from 'react'
import { Link } from 'react-router-dom'
import { organizationsApi } from '@/api/organizations'
import type { School } from '@/api/schools'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { errorMessage } from '@/services/errors'
import { Async, Button, Card, DataTable, Field, Modal, useToast } from '@/ui'
import { formatDateTime } from '@/utils/format'

/** Aba Organização: vínculo vigente, histórico de vínculos e transferência (D-08). */
export function OrganizationTab({ school, onChanged }: { school: School; onChanged: () => void }) {
  const canEdit = useCan('organizacoes.editar')
  const links = useAsync(() => organizationsApi.schoolLinks(school.id).then((r) => r.items ?? []), [school.id])
  const [moving, setMoving] = useState(false)

  return (
    <div className="stack">
      <Card
        title="Organização vigente"
        actions={
          canEdit && (
            <Button size="sm" variant="primary" onClick={() => setMoving(true)}>
              Transferir
            </Button>
          )
        }
      >
        {school.organization_id ? (
          <p>
            <Link to={`/organizacoes/${encodeURIComponent(school.organization_id)}`} className="strong">
              {school.organization_name || school.organization_id}
            </Link>
          </p>
        ) : (
          <p className="muted">Escola sem organização vinculada. Use “Transferir” para vincular.</p>
        )}
      </Card>
      <Card title="Histórico de vínculos" subtitle="O vínculo anterior é encerrado a cada transferência; nada é apagado.">
        <Async state={links}>
          {(items) => (
            <DataTable
              rows={[...items].sort((a, b) => b.started_at.localeCompare(a.started_at))}
              rowKey={(l) => `${l.organization_id}-${l.started_at}`}
              emptyTitle="Sem vínculos registrados"
              columns={[
                {
                  key: 'org', header: 'Organização', primary: true,
                  render: (l) => <Link to={`/organizacoes/${encodeURIComponent(l.organization_id)}`}>{l.organization_name || l.organization_id}</Link>,
                },
                { key: 'start', header: 'Início', render: (l) => formatDateTime(l.started_at) },
                { key: 'end', header: 'Fim', render: (l) => (l.ended_at ? formatDateTime(l.ended_at) : 'Vigente') },
                { key: 'by', header: 'Por', hideOnMobile: true, render: (l) => l.by || '—' },
                { key: 'reason', header: 'Motivo', render: (l) => <span className="pre">{l.reason || '—'}</span> },
              ]}
            />
          )}
        </Async>
      </Card>
      {moving && (
        <TransferDialog
          school={school}
          onClose={() => setMoving(false)}
          onDone={() => {
            setMoving(false)
            links.reload()
            onChanged()
          }}
        />
      )}
    </div>
  )
}

function TransferDialog({ school, onClose, onDone }: { school: School; onClose: () => void; onDone: () => void }) {
  const toast = useToast()
  const orgs = useAsync(
    () => organizationsApi.list().then((r) => r.items.filter((o) => o.id !== school.organization_id && o.status !== 'canceled').sort((a, b) => a.name.localeCompare(b.name, 'pt-BR'))),
    [school.organization_id],
  )
  const [to, setTo] = useState('')
  const [reason, setReason] = useState('')
  const [busy, setBusy] = useState(false)
  const target = orgs.data?.find((o) => o.id === to)

  async function submit() {
    setBusy(true)
    try {
      await organizationsApi.transferSchool(school.id, to, reason.trim())
      toast.success(`Escola transferida para ${target?.name ?? 'a nova organização'}.`)
      onDone()
    } catch (e) {
      toast.error(errorMessage(e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      title="Transferir escola"
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          <Button variant="primary" busy={busy} disabled={!to || !reason.trim()} onClick={() => void submit()}>
            Transferir
          </Button>
        </>
      }
    >
      <div className="stack">
        <p>
          Hoje: <strong className="strong">{school.organization_name || 'sem organização'}</strong>. O vínculo atual é encerrado e o novo começa agora. O
          contrato e os dados da escola não mudam.
        </p>
        <Async state={orgs}>
          {(list) =>
            list.length ? (
              <Field label="Nova organização" required>
                <select className="input" value={to} onChange={(e) => setTo(e.target.value)}>
                  <option value="">Escolha</option>
                  {list.map((o) => (
                    <option key={o.id} value={o.id}>
                      {o.name}
                    </option>
                  ))}
                </select>
              </Field>
            ) : (
              <p className="notice notice--warn">Não há outra organização ativa. Cadastre uma em Organizações.</p>
            )
          }
        </Async>
        <Field label="Motivo" required hint="Vai para a auditoria.">
          <textarea className="input" rows={3} maxLength={500} value={reason} onChange={(e) => setReason(e.target.value)} />
        </Field>
      </div>
    </Modal>
  )
}
