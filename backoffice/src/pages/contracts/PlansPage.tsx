import { useMemo, useState } from 'react'
import { commercialApi, type Plan } from '@/api/commercial'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { Badge, Button, Card, DataTable, EmptyState, matches, Modal, SearchInput, SelectFilter, useToast, type Column } from '@/ui'
import { formatDateTime, formatNumber } from '@/utils/format'
import { ADDON_LETRAMENTO, PERIODICITY_LABELS, planLevelLabel, priceLabel } from './labels'
import { PlanForm } from './PlanForm'

/** Planos comerciais versionados (RF-005; D-11). */
export function PlansPage() {
  const state = useAsync(() => commercialApi.plans().then((r) => r.items), [])
  const canEdit = useCan('contratos.editar')
  const toast = useToast()
  const [q, setQ] = useState('')
  const [status, setStatus] = useState('')
  const [creating, setCreating] = useState(false)
  const [editing, setEditing] = useState<Plan | null>(null)
  const [open, setOpen] = useState<Plan | null>(null)

  const rows = useMemo(() => state.data?.filter((p) => (!status || p.status === status) && matches(q, p.name, p.description, ...p.features)), [state.data, q, status])

  const replace = (p: Plan) => {
    state.setData((state.data ?? []).some((x) => x.id === p.id) ? state.data!.map((x) => (x.id === p.id ? p : x)) : [...(state.data ?? []), p])
    setOpen((o) => (o?.id === p.id ? p : o))
  }

  const columns: Column<Plan>[] = [
    {
      key: 'name', header: 'Plano', primary: true, sort: (p) => p.name.toLowerCase(), csv: (p) => p.name,
      render: (p) => (
        <>
          <span className="cell-title">{p.name}</span>
          {p.description && <span className="cell-sub plan-desc">{p.description}</span>}
        </>
      ),
    },
    { key: 'price', header: 'Preço', csv: (p) => priceLabel(p), render: (p) => priceLabel(p) },
    { key: 'period', header: 'Periodicidade', csv: (p) => PERIODICITY_LABELS[p.periodicity], render: (p) => PERIODICITY_LABELS[p.periodicity] ?? p.periodicity, hideOnMobile: true },
    { key: 'limit', header: 'Limite de alunos', align: 'right', sort: (p) => p.student_limit || Infinity, csv: (p) => p.student_limit || '', render: (p) => (p.student_limit ? formatNumber(p.student_limit) : 'Sem limite'), hideOnMobile: true },
    { key: 'level', header: 'Nível', csv: (p) => planLevelLabel(p.package, p.addons.includes(ADDON_LETRAMENTO)), render: (p) => planLevelLabel(p.package, p.addons.includes(ADDON_LETRAMENTO)) },
    { key: 'features', header: 'Funcionalidades', align: 'right', csv: (p) => p.features.join('; '), render: (p) => formatNumber(p.features.length), hideOnMobile: true },
    { key: 'status', header: 'Status', sort: (p) => p.status, csv: (p) => (p.status === 'active' ? 'Ativo' : 'Inativo'), render: (p) => (p.status === 'active' ? <Badge tone="ok">Ativo</Badge> : <Badge>Inativo</Badge>) },
    { key: 'version', header: 'Versão', align: 'right', sort: (p) => p.version, csv: (p) => p.version, render: (p) => `v${p.version}` },
  ]

  return (
    <>
      <DataTable
        caption="Planos"
        columns={columns}
        rows={rows}
        rowKey={(p) => p.id}
        loading={state.loading}
        error={state.error}
        onRetry={state.reload}
        onRowClick={setOpen}
        exportName="planos"
        emptyTitle={q || status ? 'Nenhum plano com esses filtros' : 'Nenhum plano cadastrado'}
        emptyMessage={!q && !status && canEdit ? 'Cadastre o primeiro plano em "Novo plano".' : undefined}
        toolbar={
          <>
            <SearchInput value={q} onChange={setQ} placeholder="Nome ou funcionalidade" />
            <SelectFilter
              label="Status"
              value={status}
              onChange={setStatus}
              options={[
                { value: 'active', label: 'Ativos' },
                { value: 'inactive', label: 'Inativos' },
              ]}
            />
            {canEdit && (
              <Button variant="primary" onClick={() => setCreating(true)}>
                Novo plano
              </Button>
            )}
          </>
        }
      />
      {open && <PlanDetail plan={open} canEdit={canEdit} onClose={() => setOpen(null)} onEdit={() => setEditing(open)} />}
      {creating && (
        <PlanForm
          onClose={() => setCreating(false)}
          onSave={async (body) => {
            replace(await commercialApi.createPlan(body))
            toast.success('Plano cadastrado.')
          }}
        />
      )}
      {editing && (
        <PlanForm
          initial={editing}
          onClose={() => setEditing(null)}
          onSave={async (body) => {
            const p = await commercialApi.updatePlan(editing.id, body)
            replace(p)
            toast.success(p.version > editing.version ? `Plano salvo: versão ${p.version} criada.` : 'Plano salvo.')
          }}
        />
      )}
    </>
  )
}

function PlanDetail({ plan: p, canEdit, onClose, onEdit }: { plan: Plan; canEdit: boolean; onClose: () => void; onEdit: () => void }) {
  return (
    <Modal
      side
      title={p.name}
      onClose={onClose}
      footer={
        canEdit && (
          <Button variant="primary" onClick={onEdit}>
            Editar plano
          </Button>
        )
      }
    >
      <div className="stack">
        {p.description && <p className="pre">{p.description}</p>}
        <dl className="dl">
          <dt>Preço</dt>
          <dd>{priceLabel(p)}</dd>
          <dt>Periodicidade</dt>
          <dd>{PERIODICITY_LABELS[p.periodicity]}</dd>
          <dt>Limite de alunos</dt>
          <dd>{p.student_limit ? formatNumber(p.student_limit) : 'Sem limite'}</dd>
          <dt>Nível</dt>
          <dd>{planLevelLabel(p.package, p.addons.includes(ADDON_LETRAMENTO))}</dd>
          <dt>Status</dt>
          <dd>{p.status === 'active' ? 'Ativo' : 'Inativo'}</dd>
          <dt>Versão atual</dt>
          <dd>v{p.version}</dd>
        </dl>
        <Card title="Funcionalidades incluídas">
          {p.features.length ? (
            <ul className="plan-features">
              {p.features.map((f) => (
                <li key={f}>{f}</li>
              ))}
            </ul>
          ) : (
            <EmptyState title="Nenhuma funcionalidade listada" />
          )}
        </Card>
        <Card title="Histórico de versões" subtitle="Cada mudança de preço gera uma versão. Contratos ficam na versão que assinaram.">
          {p.versions.length ? (
            <ol className="timeline">
              {p.versions.map((v) => (
                <li key={v.version}>
                  <span className="strong">
                    v{v.version} · {priceLabel(v)} · {PERIODICITY_LABELS[v.periodicity]}
                    {v.student_limit ? ` · até ${formatNumber(v.student_limit)} alunos` : ''}
                  </span>
                  <span className="muted small">
                    {formatDateTime(v.at)} · {v.by || 'sistema'}
                  </span>
                </li>
              ))}
            </ol>
          ) : (
            <EmptyState title="Sem versões anteriores" />
          )}
        </Card>
      </div>
    </Modal>
  )
}
