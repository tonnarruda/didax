import { useMemo, useState } from 'react'
import { commercialApi, type Plan, type PlanInput } from '@/api/commercial'
import { ModulePicker } from '@/components/ModulePicker'
import type { CatalogItem } from '@/api/modules'
import { useAsync } from '@/hooks/useAsync'
import { useModuleCatalog } from '@/hooks/useModuleCatalog'
import { useCan } from '@/permissions/RequirePermission'
import { Badge, Button, Card, DataTable, EmptyState, matches, Modal, SearchInput, SelectFilter, useToast, type Column } from '@/ui'
import { formatDateTime, formatNumber } from '@/utils/format'
import { errorMessage } from '@/services/errors'
import { modulesSummary, sameModules } from '@/utils/modules'
import { PERIODICITY_LABELS, priceLabel } from './labels'
import { PlanForm } from './PlanForm'

/** O corpo do PUT de um plano com outra lista de recursos (o resto fica igual). */
export function planInputOf(p: Plan, modules: string[]): PlanInput {
  return {
    name: p.name, description: p.description, modules, kind: p.kind ?? 'principal', package: '', addons: [], features: p.features,
    pricing: p.pricing, price_per_student_cents: p.price_per_student_cents, minimum_cents: p.minimum_cents,
    fixed_cents: p.fixed_cents, periodicity: p.periodicity, student_limit: p.student_limit, status: p.status,
  }
}

/** Planos comerciais versionados (RF-005; D-11). Os recursos de cada plano se escolhem no painel do plano. */
export function PlansPage() {
  const state = useAsync(() => commercialApi.plans().then((r) => r.items), [])
  const cat = useModuleCatalog()
  const catalog = cat.data?.catalog ?? []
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
    { key: 'kind', header: 'Tipo', sort: (p) => p.kind, csv: (p) => (p.kind === 'adicional' ? 'Adicional' : 'Principal'), render: (p) => (p.kind === 'adicional' ? <Badge>Adicional</Badge> : <Badge tone="info">Principal</Badge>) },
    { key: 'modules', header: 'Recursos', csv: (p) => modulesSummary(catalog, p.modules), render: (p) => modulesSummary(catalog, p.modules) },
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
      {open && (
        <PlanDetail
          key={open.id}
          plan={open}
          catalog={catalog}
          canEdit={canEdit}
          onClose={() => setOpen(null)}
          onEdit={() => setEditing(open)}
          onSaveModules={async (mods) => {
            const p = await commercialApi.updatePlan(open.id, planInputOf(open, mods))
            replace(p)
            toast.success('Recursos do plano salvos. Valem para as próximas propostas.')
          }}
        />
      )}
      {creating && (
        <PlanForm
          catalog={catalog}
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
          catalog={catalog}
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

function PlanDetail({
  plan: p,
  catalog,
  canEdit,
  onClose,
  onEdit,
  onSaveModules,
}: {
  plan: Plan
  catalog: CatalogItem[]
  canEdit: boolean
  onClose: () => void
  onEdit: () => void
  onSaveModules: (mods: string[]) => Promise<void>
}) {
  const [mods, setMods] = useState<string[]>(p.modules)
  const [busy, setBusy] = useState(false)
  const [saveError, setSaveError] = useState<string>()
  const changed = !sameModules(mods, p.modules)

  async function saveModules() {
    setBusy(true)
    setSaveError(undefined)
    try {
      await onSaveModules(mods)
    } catch (e) {
      setSaveError(errorMessage(e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      side
      title={p.name}
      onClose={onClose}
      footer={
        canEdit && (
          <>
            <Button onClick={onEdit}>Editar preço e dados</Button>
            <Button variant="primary" busy={busy} disabled={!changed || !mods.length} onClick={() => void saveModules()}>
              Salvar recursos
            </Button>
          </>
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
          <dt>Recursos</dt>
          <dd>{modulesSummary(catalog, p.modules)}</dd>
          <dt>Tipo</dt>
          <dd>{p.kind === 'adicional' ? 'Adicional (soma a um principal na proposta)' : 'Principal'}</dd>
          <dt>Status</dt>
          <dd>{p.status === 'active' ? 'Ativo' : 'Inativo'}</dd>
          <dt>Versão atual</dt>
          <dd>v{p.version}</dd>
        </dl>
        <Card
          title="O que o plano libera"
          subtitle={canEdit ? 'Marque os recursos que a escola recebe. Vale para as próximas propostas; contratos fechados não mudam.' : 'O que a escola acessa com este plano.'}
        >
          <ModulePicker
            catalog={catalog}
            value={mods}
            onChange={setMods}
            disabled={!canEdit || busy}
            error={saveError ?? (canEdit && !mods.length ? 'Escolha ao menos um recurso.' : undefined)}
          />
        </Card>
        <Card title="Texto comercial">
          {p.features.length ? (
            <ul className="plan-features">
              {p.features.map((f) => (
                <li key={f}>{f}</li>
              ))}
            </ul>
          ) : (
            <EmptyState title="Sem texto comercial" />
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
