import { useMemo, useState, type FormEvent } from 'react'
import { organizationsApi } from '@/api/organizations'
import { settingsApi, type FeatureFlag, type FlagMode } from '@/api/settings'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { ApiError, errorMessage } from '@/services/errors'
import { Badge, Button, DataTable, Field, FormGrid, matches, Modal, SearchInput, useToast, type Column, type Tone } from '@/ui'
import { formatDateTime } from '@/utils/format'

export const FLAG_MODE_LABELS: Record<FlagMode, string> = {
  desligado: 'Desligada',
  todos: 'Todas as organizações',
  organizacoes: 'Organizações escolhidas',
}

const FLAG_MODE_TONES: Record<FlagMode, Tone> = { desligado: 'neutral', todos: 'ok', organizacoes: 'info' }

const KEY_RE = /^[a-z0-9_.-]{1,60}$/

/** Feature flags (RF-012, D-20): cadastro com liberação por organização. */
export function FlagsTab() {
  const canEdit = useCan('configuracoes.editar')
  const canOrgs = useCan('organizacoes.ler')
  const state = useAsync(() => settingsApi.flags().then((r) => r.items ?? []), [])
  const orgs = useAsync(() => (canOrgs ? organizationsApi.list().then((r) => r.items ?? []) : Promise.resolve([])), [canOrgs])
  const orgName = useMemo(() => new Map((orgs.data ?? []).map((o) => [o.id, o.name])), [orgs.data])
  const [q, setQ] = useState('')
  const [editing, setEditing] = useState<FeatureFlag | 'new' | null>(null)

  const rows = useMemo(() => state.data?.filter((f) => matches(q, f.key, f.name, f.description)), [state.data, q])

  const columns: Column<FeatureFlag>[] = [
    {
      key: 'name', header: 'Flag', primary: true, sort: (f) => f.key, csv: (f) => `${f.name} (${f.key})`,
      render: (f) => (
        <>
          <span className="cell-title">{f.name || f.key}</span>
          <span className="cell-sub mono">{f.key}</span>
          {f.description && <span className="cell-sub">{f.description}</span>}
        </>
      ),
    },
    { key: 'mode', header: 'Liberação', sort: (f) => f.mode, csv: (f) => FLAG_MODE_LABELS[f.mode] ?? f.mode, render: (f) => <Badge tone={FLAG_MODE_TONES[f.mode] ?? 'neutral'}>{FLAG_MODE_LABELS[f.mode] ?? f.mode}</Badge> },
    {
      key: 'orgs', header: 'Organizações', csv: (f) => (f.mode === 'organizacoes' ? f.organizations.map((id) => orgName.get(id) ?? id).join('; ') : ''),
      render: (f) => (f.mode === 'organizacoes' ? f.organizations.map((id) => orgName.get(id) ?? id).join(', ') || '—' : <span className="muted">—</span>),
    },
    { key: 'updated', header: 'Atualizada', hideOnMobile: true, sort: (f) => f.updated_at, csv: (f) => `${formatDateTime(f.updated_at)} ${f.updated_by}`, render: (f) => (
      <>
        <span>{formatDateTime(f.updated_at)}</span>
        <span className="cell-sub">{f.updated_by || '—'}</span>
      </>
    ) },
  ]
  if (canEdit) {
    columns.push({
      key: 'actions', header: 'Ações',
      render: (f) => (
        <Button size="sm" variant="ghost" onClick={() => setEditing(f)} aria-label={`Editar ${f.name || f.key}`}>
          Editar
        </Button>
      ),
    })
  }

  return (
    <div className="stack">
      <p className="notice notice--warn">
        Nesta versão as flags são só cadastro: o app da escola ainda não lê nenhuma. Ligar uma flag aqui não muda nada para as escolas até a funcionalidade correspondente passar a consultá-la.
      </p>
      <DataTable
        columns={columns}
        rows={rows}
        rowKey={(f) => f.key}
        loading={state.loading}
        error={state.error}
        onRetry={state.reload}
        exportName="feature-flags"
        emptyTitle={q ? 'Nenhuma flag com essa busca' : 'Nenhuma flag cadastrada'}
        toolbar={
          <>
            <SearchInput value={q} onChange={setQ} placeholder="Chave, nome ou descrição" />
            {canEdit && (
              <Button variant="primary" size="sm" onClick={() => setEditing('new')}>
                Nova flag
              </Button>
            )}
          </>
        }
      />
      {editing && (
        <FlagForm
          initial={editing === 'new' ? undefined : editing}
          existing={(state.data ?? []).map((f) => f.key)}
          orgs={(orgs.data ?? []).map((o) => ({ id: o.id, name: o.name }))}
          onClose={() => setEditing(null)}
          onSaved={(f) => {
            const list = state.data ?? []
            state.setData(list.some((x) => x.key === f.key) ? list.map((x) => (x.key === f.key ? f : x)) : [...list, f])
            setEditing(null)
          }}
        />
      )}
    </div>
  )
}

function FlagForm({ initial, existing, orgs, onClose, onSaved }: {
  initial?: FeatureFlag
  existing: string[]
  orgs: { id: string; name: string }[]
  onClose: () => void
  onSaved: (f: FeatureFlag) => void
}) {
  const toast = useToast()
  const [key, setKey] = useState(initial?.key ?? '')
  const [name, setName] = useState(initial?.name ?? '')
  const [description, setDescription] = useState(initial?.description ?? '')
  const [mode, setMode] = useState<FlagMode>(initial?.mode ?? 'desligado')
  const [selected, setSelected] = useState<string[]>(initial?.organizations ?? [])
  const [orgQ, setOrgQ] = useState('')
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [formError, setFormError] = useState('')
  const [busy, setBusy] = useState(false)

  const visibleOrgs = orgs.filter((o) => matches(orgQ, o.name))
  const unknown = selected.filter((id) => !orgs.some((o) => o.id === id))

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    const k = key.trim().toLowerCase()
    const errs: Record<string, string> = {}
    if (!initial) {
      if (!KEY_RE.test(k)) errs.key = 'Use até 60 caracteres: letras minúsculas, números, ponto, hífen ou sublinhado.'
      else if (existing.includes(k)) errs.key = 'Já existe uma flag com esta chave.'
    }
    if (!name.trim()) errs.name = 'Informe o nome.'
    if (mode === 'organizacoes' && selected.length === 0) errs.organizations = 'Escolha pelo menos uma organização.'
    setErrors(errs)
    setFormError('')
    if (Object.keys(errs).length) return
    setBusy(true)
    try {
      const f = await settingsApi.saveFlag(initial?.key ?? k, {
        name: name.trim(),
        description: description.trim(),
        mode,
        organizations: mode === 'organizacoes' ? selected : [],
      })
      toast.success('Flag salva.')
      onSaved(f)
    } catch (err) {
      if (err instanceof ApiError && err.details.length) setErrors(Object.fromEntries(err.details.map((d) => [d.field, d.reason === 'invalid' ? 'Valor inválido.' : d.reason])))
      setFormError(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      wide
      title={initial ? `Editar flag ${initial.key}` : 'Nova feature flag'}
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          <Button variant="primary" type="submit" form="flag-form" busy={busy}>
            Salvar
          </Button>
        </>
      }
    >
      <form id="flag-form" className="stack" onSubmit={submit} noValidate>
        {formError && (
          <p className="notice notice--danger" role="alert">
            {formError}
          </p>
        )}
        <FormGrid>
          <Field label="Chave" required error={errors.key} hint={initial ? 'A chave não muda depois de criada.' : 'Ex.: ia.correcao_v2'}>
            <input className="input mono" value={key} disabled={!!initial} maxLength={60} onChange={(e) => setKey(e.target.value)} />
          </Field>
          <Field label="Nome" required error={errors.name}>
            <input className="input" value={name} maxLength={120} onChange={(e) => setName(e.target.value)} />
          </Field>
          <Field label="Descrição" wide>
            <textarea className="input" rows={3} value={description} maxLength={1000} onChange={(e) => setDescription(e.target.value)} />
          </Field>
        </FormGrid>
        <fieldset className="flag-mode">
          <legend className="field__label">Liberação</legend>
          {(Object.keys(FLAG_MODE_LABELS) as FlagMode[]).map((m) => (
            <label key={m} className="check">
              <input type="radio" name="flag-mode" value={m} checked={mode === m} onChange={() => setMode(m)} />
              <span>{FLAG_MODE_LABELS[m]}</span>
            </label>
          ))}
        </fieldset>
        {mode === 'organizacoes' && (
          <fieldset className="flag-orgs">
            <legend className="field__label">Organizações liberadas ({selected.length})</legend>
            {orgs.length > 6 && <SearchInput value={orgQ} onChange={setOrgQ} placeholder="Buscar organização" label="Buscar organização" />}
            {orgs.length === 0 ? (
              <p className="muted small">Nenhuma organização disponível para o seu perfil.</p>
            ) : (
              <div className="flag-orgs__list">
                {visibleOrgs.map((o) => (
                  <label key={o.id} className="check">
                    <input
                      type="checkbox"
                      checked={selected.includes(o.id)}
                      onChange={(e) => setSelected((s) => (e.target.checked ? [...s, o.id] : s.filter((x) => x !== o.id)))}
                    />
                    <span>{o.name}</span>
                  </label>
                ))}
                {visibleOrgs.length === 0 && <span className="muted small">Nenhuma organização com essa busca.</span>}
              </div>
            )}
            {unknown.length > 0 && <p className="muted small">Também liberada para {unknown.length} organização(ões) fora da lista (excluídas ou sem acesso).</p>}
            {errors.organizations && (
              <span className="field__error" role="alert">
                {errors.organizations}
              </span>
            )}
          </fieldset>
        )}
      </form>
    </Modal>
  )
}
