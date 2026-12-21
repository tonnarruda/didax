import { useCallback, useMemo, useState } from 'react'
import { aiApi, POLICY_SCOPE_LABELS, type AIPolicy, type PolicyStatus } from '@/api/ai'
import { commercialApi } from '@/api/commercial'
import { organizationsApi } from '@/api/organizations'
import { useAuth } from '@/auth/AuthProvider'
import { useAsync } from '@/hooks/useAsync'
import { useMutation } from '@/hooks/useMutation'
import { can } from '@/permissions/permissions'
import { errorMessage } from '@/services/errors'
import { useCan } from '@/permissions/RequirePermission'
import { Badge, Button, Card, ConfirmDialog, DataTable, Meter, useToast, type Column, type Tone } from '@/ui'
import { formatCents, formatNumber } from '@/utils/format'
import { featureLabel } from './aiFormat'
import { PolicyForm, type PolicyInput } from './PolicyForm'
import { ReserveParamsCard } from './ReserveParamsCard'

const LEVEL: Record<PolicyStatus['level'], { label: string; tone: Tone; meter: 'ok' | 'warn' | 'danger' }> = {
  ok: { label: 'Dentro do limite', tone: 'ok', meter: 'ok' },
  alerta: { label: 'Alerta', tone: 'warn', meter: 'warn' },
  excedido: { label: 'Excedido', tone: 'danger', meter: 'danger' },
}

function limitText(ops: number, cents: number): string {
  const parts = [ops ? `${formatNumber(ops)} operações` : '', cents ? formatCents(cents) : ''].filter(Boolean)
  return parts.join(' e ') || '—'
}

/** Limites de uso de IA (RF-007, D-15): política mensal que alerta e não bloqueia. */
export function LimitsTab() {
  const { operator } = useAuth()
  const canEdit = useCan('ia_consumo.editar')
  const toast = useToast()
  const state = useAsync(() => aiApi.policies(), [])
  const features = useAsync(() => aiApi.features().then((r) => r.items), [])
  const plans = useAsync(() => (can(operator, 'contratos.ler') ? commercialApi.plans().then((r) => r.items) : Promise.resolve([])), [])
  const orgs = useAsync(() => (can(operator, 'organizacoes.ler') ? organizationsApi.list().then((r) => r.items) : Promise.resolve([])), [])
  const [editing, setEditing] = useState<AIPolicy | 'new' | null>(null)
  const [removing, setRemoving] = useState<AIPolicy | null>(null)
  // Estável: o Modal refaz o foco quando onClose muda (ex.: lista carregando por trás).
  const closeForm = useCallback(() => setEditing(null), [])
  const closeRemove = useCallback(() => setRemoving(null), [])

  const featureName = useMemo(() => {
    const m = new Map((features.data ?? []).map((f) => [f.key, f.label]))
    return (k: string) => (k ? (m.get(k) ?? featureLabel(k)) : 'Todas')
  }, [features.data])
  const planName = useMemo(() => new Map((plans.data ?? []).map((p) => [p.id, p.name])), [plans.data])
  const orgName = useMemo(() => new Map((orgs.data ?? []).map((o) => [o.id, o.name])), [orgs.data])

  const remove = useMutation((id: string) => aiApi.deletePolicy(id), {
    success: 'Limite removido.',
    onDone: () => {
      setRemoving(null)
      state.reload()
    },
  })

  async function save(p: PolicyInput) {
    try {
      if (editing && editing !== 'new') await aiApi.updatePolicy(editing.id, p)
      else await aiApi.createPolicy(p)
    } catch (e) {
      toast.error(errorMessage(e))
      return
    }
    toast.success(editing === 'new' ? 'Limite criado.' : 'Limite salvo.')
    setEditing(null)
    state.reload()
  }

  const scopeText = (p: AIPolicy) => {
    if (p.scope === 'plano') return `${POLICY_SCOPE_LABELS.plano}: ${planName.get(p.plan_id) ?? p.plan_id}`
    if (p.scope === 'organizacao') return `${orgName.get(p.organization_id) ?? p.organization_id}`
    return POLICY_SCOPE_LABELS[p.scope] ?? p.scope
  }

  const columns: Column<AIPolicy>[] = [
    {
      key: 'name', header: 'Limite', primary: true, sort: (p) => p.name.toLowerCase(), csv: (p) => p.name,
      render: (p) => (
        <>
          <span className="cell-title">{p.name}</span>
          {p.notes && <span className="cell-sub">{p.notes}</span>}
        </>
      ),
    },
    {
      key: 'scope', header: 'Escopo', sort: (p) => p.scope, csv: (p) => scopeText(p),
      render: (p) => (
        <>
          <span>{POLICY_SCOPE_LABELS[p.scope] ?? p.scope}</span>
          {p.scope !== 'global' && <span className="cell-sub">{p.scope === 'plano' ? (planName.get(p.plan_id) ?? p.plan_id) : (orgName.get(p.organization_id) ?? p.organization_id)}</span>}
        </>
      ),
    },
    { key: 'feature', header: 'Funcionalidade', sort: (p) => featureName(p.feature), csv: (p) => featureName(p.feature), render: (p) => featureName(p.feature) },
    { key: 'limit', header: 'Limite mensal', csv: (p) => limitText(p.monthly_ops, p.monthly_cents), render: (p) => limitText(p.monthly_ops, p.monthly_cents) },
    { key: 'alert', header: 'Alerta em', align: 'right', sort: (p) => p.alert_percent, csv: (p) => p.alert_percent, render: (p) => `${p.alert_percent}%`, hideOnMobile: true },
    { key: 'active', header: 'Situação', sort: (p) => (p.active ? 1 : 0), csv: (p) => (p.active ? 'Ativo' : 'Inativo'), render: (p) => (p.active ? <Badge tone="ok">Ativo</Badge> : <Badge>Inativo</Badge>) },
  ]
  if (canEdit) {
    columns.push({
      key: 'actions', header: 'Ações',
      render: (p) => (
        <div className="row">
          <Button size="sm" variant="ghost" onClick={() => setEditing(p)} aria-label={`Editar ${p.name}`}>
            Editar
          </Button>
          <Button size="sm" variant="ghost" onClick={() => setRemoving(p)} aria-label={`Remover ${p.name}`}>
            Remover
          </Button>
        </div>
      ),
    })
  }

  const statusColumns: Column<PolicyStatus>[] = [
    {
      key: 'subject', header: 'Escola ou organização', primary: true, sort: (s) => s.subject_name.toLowerCase(), csv: (s) => s.subject_name,
      render: (s) => (
        <>
          <span className="cell-title">{s.subject_name || s.subject_id}</span>
          <span className="cell-sub">{s.subject_type === 'organizacao' ? 'Organização' : 'Escola'}</span>
        </>
      ),
    },
    { key: 'policy', header: 'Limite', sort: (s) => s.policy_name.toLowerCase(), csv: (s) => s.policy_name, render: (s) => s.policy_name },
    {
      key: 'used', header: 'Uso no mês', csv: (s) => limitText(s.used_ops, s.used_cents),
      render: (s) => (
        <>
          <span>{[s.limit_ops ? `${formatNumber(s.used_ops)} de ${formatNumber(s.limit_ops)} operações` : '', s.limit_cents ? `${formatCents(s.used_cents)} de ${formatCents(s.limit_cents)}` : ''].filter(Boolean).join(' · ')}</span>
        </>
      ),
    },
    {
      key: 'percent', header: 'Percentual', sort: (s) => s.percent, csv: (s) => s.percent,
      render: (s) => (
        <div className="stack stack--sm">
          <Meter value={s.percent} label={`${s.policy_name}: ${s.percent}% de ${s.subject_name}`} tone={LEVEL[s.level]?.meter} />
          <span className="small">{s.percent}%</span>
        </div>
      ),
    },
    { key: 'level', header: 'Situação', sort: (s) => s.percent, csv: (s) => LEVEL[s.level]?.label ?? s.level, render: (s) => <Badge tone={LEVEL[s.level]?.tone ?? 'neutral'}>{LEVEL[s.level]?.label ?? s.level}</Badge> },
  ]

  return (
    <>
      <ReserveParamsCard />
      <p className="notice notice--warn">
        Nesta versão o limite <strong>só alerta</strong> (no dashboard e aqui) e <strong>não bloqueia</strong> o uso. Para impedir o uso, desligue a funcionalidade no módulo da escola.
      </p>
      <Card
        title="Limites cadastrados"
        subtitle="Limite mensal de operações e/ou custo interno, por plano, organização ou funcionalidade."
        actions={
          canEdit && (
            <Button variant="primary" onClick={() => setEditing('new')}>
              Novo limite
            </Button>
          )
        }
      >
        <DataTable
          columns={columns}
          rows={state.data?.items}
          rowKey={(p) => p.id}
          loading={state.loading}
          error={state.error}
          onRetry={state.reload}
          exportName="limites-ia"
          emptyTitle="Nenhum limite cadastrado"
          emptyMessage={canEdit ? 'Crie um limite para receber alerta quando o consumo passar do esperado.' : undefined}
        />
      </Card>
      <Card title="Situação no mês" subtitle="Uso acumulado no mês corrente contra cada limite ativo.">
        <DataTable
          columns={statusColumns}
          rows={state.data?.status}
          rowKey={(s) => `${s.policy_id}:${s.subject_type}:${s.subject_id}`}
          loading={state.loading}
          error={state.error}
          onRetry={state.reload}
          exportName="situacao-limites-ia"
          emptyTitle="Nada a acompanhar"
          emptyMessage="Sem limite ativo ou sem uso no mês."
        />
      </Card>
      {editing && (
        <PolicyForm
          policy={editing === 'new' ? undefined : editing}
          features={(features.data ?? []).map((f) => ({ value: f.key, label: f.label }))}
          plans={(plans.data ?? []).map((p) => ({ value: p.id, label: p.name }))}
          organizations={(orgs.data ?? []).map((o) => ({ value: o.id, label: o.name }))}
          onClose={closeForm}
          onSave={save}
        />
      )}
      {removing && (
        <ConfirmDialog
          title="Remover limite"
          message={
            <>
              O limite <strong>{removing.name}</strong> deixa de gerar alertas. A remoção fica na auditoria.
            </>
          }
          confirmLabel="Remover"
          danger
          busy={remove.busy}
          onClose={closeRemove}
          onConfirm={() => void remove.run(removing.id)}
        />
      )}
    </>
  )
}
