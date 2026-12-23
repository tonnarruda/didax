import { useMemo, useState, type FormEvent } from 'react'
import { SETTING_CATEGORY_LABELS, settingsApi, type Setting } from '@/api/settings'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { errorMessage } from '@/services/errors'
import { Async, Badge, Button, Card, Field, Modal, useToast } from '@/ui'
import { formatDateTime, formatNumber } from '@/utils/format'

type Weights = { professores: number; frequencia: number; diversidade: number; evolucao: number }

const WEIGHT_FIELDS: { key: keyof Weights; label: string }[] = [
  { key: 'professores', label: 'Professores ativos' },
  { key: 'frequencia', label: 'Frequência de utilização' },
  { key: 'diversidade', label: 'Diversidade de funcionalidades' },
  { key: 'evolucao', label: 'Evolução da utilização' },
]

const CATEGORY_ORDER = ['geral', 'comercial', 'rentabilidade', 'analytics', 'ia', 'tecnica', 'notificacoes']

function asWeights(v: unknown): Weights {
  const o = (v && typeof v === 'object' ? v : {}) as Partial<Record<keyof Weights, unknown>>
  return {
    professores: Number(o.professores ?? 0),
    frequencia: Number(o.frequencia ?? 0),
    diversidade: Number(o.diversidade ?? 0),
    evolucao: Number(o.evolucao ?? 0),
  }
}

/** Valor legível de uma configuração (também para o histórico, que vem em JSON). */
export function formatSettingValue(s: Pick<Setting, 'type'>, v: unknown): string {
  if (v === null || v === undefined || v === '') return '(vazio)'
  switch (s.type) {
    case 'booleano':
      return v === true || v === 'true' ? 'Ligado' : 'Desligado'
    case 'numero':
      return typeof v === 'number' ? formatNumber(v) : String(v)
    case 'pesos': {
      const w = asWeights(v)
      return WEIGHT_FIELDS.map((f) => `${f.label} ${w[f.key]}%`).join(' · ')
    }
    default:
      return String(v)
  }
}

/** Parâmetros globais (RF-012), agrupados por categoria. */
export function ParametersTab() {
  const state = useAsync(() => settingsApi.list().then((r) => r.items ?? []), [])
  const canAll = useCan('configuracoes.editar')
  const canTech = useCan('configuracoes.tecnicas')
  const [editing, setEditing] = useState<Setting | null>(null)

  const groups = useMemo(() => {
    const by = new Map<string, Setting[]>()
    for (const s of state.data ?? []) by.set(s.category, [...(by.get(s.category) ?? []), s])
    const cats = [...by.keys()].sort((a, b) => {
      const ia = CATEGORY_ORDER.indexOf(a)
      const ib = CATEGORY_ORDER.indexOf(b)
      return (ia < 0 ? 99 : ia) - (ib < 0 ? 99 : ib) || a.localeCompare(b)
    })
    return cats.map((c) => ({ category: c, items: by.get(c)! }))
  }, [state.data])

  const canEdit = (s: Setting) => canAll || (canTech && s.technical)
  const replace = (s: Setting) => state.setData((state.data ?? []).map((x) => (x.key === s.key ? s : x)))

  return (
    <div className="stack">
      {!canAll && canTech && <p className="notice">Seu perfil altera só as configurações marcadas como técnicas. As demais ficam com o Super Admin.</p>}
      {!canAll && !canTech && <p className="notice">Seu perfil consulta as configurações, sem alterar.</p>}
      <p className="muted small">Mudar uma configuração não altera registros já feitos: vale daqui para a frente e fica no histórico e na auditoria. Segredos (chaves de API) não ficam aqui.</p>
      <Async state={state} empty={(d) => d.length === 0}>
        {() =>
          groups.map((g) => (
            <Card key={g.category} title={SETTING_CATEGORY_LABELS[g.category] ?? g.category}>
              <ul className="settings-list">
                {g.items.map((s) => (
                  <SettingRow key={s.key} setting={s} editable={canEdit(s)} onEdit={() => setEditing(s)} />
                ))}
              </ul>
            </Card>
          ))
        }
      </Async>
      {editing && (
        <SettingEditor
          setting={editing}
          onClose={() => setEditing(null)}
          onSaved={(s) => {
            replace(s)
            setEditing(null)
          }}
        />
      )}
    </div>
  )
}

function SettingRow({ setting: s, editable, onEdit }: { setting: Setting; editable: boolean; onEdit: () => void }) {
  const [showHistory, setShowHistory] = useState(false)
  return (
    <li className="settings-item">
      <div className="settings-item__head">
        <div className="settings-item__text">
          <span className="row">
            <span className="strong">{s.label}</span>
            {s.technical && <Badge tone="info">Técnica</Badge>}
            {s.changed ? <Badge tone="warn">Alterada</Badge> : <Badge>Padrão</Badge>}
          </span>
          {s.description && <span className="muted small">{s.description}</span>}
          <span className="mono muted small">{s.key}</span>
        </div>
        {editable && (
          <Button size="sm" onClick={onEdit} aria-label={`Editar ${s.label}`}>
            Editar
          </Button>
        )}
      </div>
      <dl className="dl settings-item__values">
        <dt>Valor atual</dt>
        <dd className="settings-item__value">{formatSettingValue(s, s.value)}</dd>
        <dt>Padrão</dt>
        <dd>{formatSettingValue(s, s.default)}</dd>
        {s.type === 'numero' && s.max > s.min && (
          <>
            <dt>Faixa aceita</dt>
            <dd>
              {formatNumber(s.min)} a {formatNumber(s.max)}
            </dd>
          </>
        )}
        {s.updated_at && (
          <>
            <dt>Última alteração</dt>
            <dd>
              {formatDateTime(s.updated_at)} por {s.updated_by || 'sistema'}
            </dd>
          </>
        )}
      </dl>
      {s.history?.length > 0 && (
        <div>
          <Button size="sm" variant="ghost" aria-expanded={showHistory} onClick={() => setShowHistory((v) => !v)}>
            {showHistory ? 'Ocultar histórico' : `Ver histórico (${s.history.length})`}
          </Button>
          {showHistory && (
            <ol className="timeline settings-item__history">
              {s.history.map((h, i) => (
                <li key={`${h.at}-${i}`}>
                  <span>
                    {formatSettingValue(s, h.before)} → <span className="strong">{formatSettingValue(s, h.after)}</span>
                  </span>
                  <span className="muted small">
                    {formatDateTime(h.at)} · {h.by || 'sistema'}
                  </span>
                </li>
              ))}
            </ol>
          )}
        </div>
      )}
    </li>
  )
}

function SettingEditor({ setting: s, onClose, onSaved }: { setting: Setting; onClose: () => void; onSaved: (s: Setting) => void }) {
  const toast = useToast()
  const [text, setText] = useState(() => (s.type === 'texto' ? String(s.value ?? '') : s.type === 'numero' ? String(s.value ?? '') : ''))
  const [bool, setBool] = useState(() => s.value === true)
  const [weights, setWeights] = useState<Weights>(() => asWeights(s.value))
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const sum = WEIGHT_FIELDS.reduce((acc, f) => acc + (Number.isFinite(weights[f.key]) ? weights[f.key] : 0), 0)

  const resetDefault = () => {
    if (s.type === 'booleano') setBool(s.default === true)
    else if (s.type === 'pesos') setWeights(asWeights(s.default))
    else setText(String(s.default ?? ''))
  }

  const build = (): { value?: unknown; error?: string } => {
    switch (s.type) {
      case 'booleano':
        return { value: bool }
      case 'numero': {
        if (text.trim() === '') return { error: 'Informe um número.' }
        const n = Number(text.replace(',', '.'))
        if (!Number.isFinite(n)) return { error: 'Informe um número válido.' }
        if (s.max > s.min && (n < s.min || n > s.max)) return { error: `Use um valor entre ${formatNumber(s.min)} e ${formatNumber(s.max)}.` }
        return { value: n }
      }
      case 'pesos': {
        const bad = WEIGHT_FIELDS.find((f) => !Number.isInteger(weights[f.key]) || weights[f.key] < 0 || weights[f.key] > 100)
        if (bad) return { error: `${bad.label}: use um número inteiro de 0 a 100.` }
        if (sum !== 100) return { error: `Os pesos somam ${sum}%. A soma precisa dar 100%.` }
        return { value: weights }
      }
      default:
        if (text.length > 500) return { error: 'Texto longo demais (até 500 caracteres).' }
        return { value: text.trim() }
    }
  }

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    const r = build()
    if (r.error) {
      setError(r.error)
      return
    }
    setError('')
    setBusy(true)
    try {
      const saved = await settingsApi.set(s.key, r.value)
      toast.success('Configuração salva.')
      onSaved(saved)
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      title={s.label}
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={resetDefault}>
            Usar o padrão
          </Button>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          <Button variant="primary" type="submit" form="setting-form" busy={busy}>
            Salvar
          </Button>
        </>
      }
    >
      <form id="setting-form" className="stack" onSubmit={submit} noValidate>
        {s.description && <p className="muted">{s.description}</p>}
        {s.type === 'texto' && (
          <Field label="Valor" error={error || undefined} hint={`Padrão: ${formatSettingValue(s, s.default)}`}>
            <input className="input" value={text} maxLength={500} onChange={(e) => setText(e.target.value)} />
          </Field>
        )}
        {s.type === 'numero' && (
          <Field label="Valor" error={error || undefined} hint={s.max > s.min ? `Entre ${formatNumber(s.min)} e ${formatNumber(s.max)}. Padrão: ${formatSettingValue(s, s.default)}` : `Padrão: ${formatSettingValue(s, s.default)}`}>
            <input className="input" type="number" inputMode="decimal" value={text} min={s.max > s.min ? s.min : undefined} max={s.max > s.min ? s.max : undefined} onChange={(e) => setText(e.target.value)} />
          </Field>
        )}
        {s.type === 'booleano' && (
          <>
            <label className="check">
              <input type="checkbox" checked={bool} onChange={(e) => setBool(e.target.checked)} />
              <span>{bool ? 'Ligado' : 'Desligado'}</span>
            </label>
            {error && (
              <p className="notice notice--danger" role="alert">
                {error}
              </p>
            )}
          </>
        )}
        {s.type === 'pesos' && (
          <>
            <div className="weights-grid">
              {WEIGHT_FIELDS.map((f) => (
                <Field key={f.key} label={`${f.label} (%)`}>
                  <input
                    className="input"
                    type="number"
                    min={0}
                    max={100}
                    step={1}
                    value={Number.isFinite(weights[f.key]) ? weights[f.key] : ''}
                    onChange={(e) => setWeights((w) => ({ ...w, [f.key]: e.target.value === '' ? NaN : Number(e.target.value) }))}
                  />
                </Field>
              ))}
            </div>
            <p className={`weights-sum ${sum === 100 ? 'weights-sum--ok' : 'weights-sum--bad'}`} aria-live="polite">
              Soma: {sum}% {sum === 100 ? '' : '(precisa dar 100%)'}
            </p>
            {error && (
              <p className="notice notice--danger" role="alert">
                {error}
              </p>
            )}
          </>
        )}
        <p className="muted small">A mudança vale daqui para a frente e entra na auditoria.</p>
      </form>
    </Modal>
  )
}
