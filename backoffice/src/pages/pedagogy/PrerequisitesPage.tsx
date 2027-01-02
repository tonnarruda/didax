import { useMemo, useState } from 'react'
import { pedagogyApi, type LinkStatus, type LinkType, type SkillLink } from '@/api/pedagogy'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { errorMessage } from '@/services/errors'
import { Badge, Button, DataTable, Field, matches, Modal, PageHeader, SearchInput, SelectFilter, useToast, type Column, type Tone } from '@/ui'
import { formatDate } from '@/utils/format'

const STATUS: Record<LinkStatus, { label: string; tone: Tone }> = {
  suggested: { label: 'A revisar', tone: 'warn' },
  approved: { label: 'Aprovada', tone: 'ok' },
  rejected: { label: 'Recusada', tone: 'neutral' },
}
const TYPES: Record<LinkType, string> = { prerequisite: 'Pré-requisito', related: 'Relacionada' }
const ORIGIN: Record<SkillLink['origin'], string> = { seed: 'Rascunho inicial', ai: 'Sugestão da IA', person: 'Cadastrada por pessoa' }
const CODE = /^EF\d{2}[A-Z]{2}\d{2}$/

/**
 * Pré-requisitos entre habilidades da BNCC (Radar). A BNCC não traz essa
 * ordem: o rascunho e a IA só sugerem, e uma pessoa da área pedagógica decide.
 * Só ligação aprovada, do tipo pré-requisito, chega às escolas.
 */
export function PrerequisitesPage() {
  const canEdit = useCan('pedagogico.editar')
  const toast = useToast()
  const [status, setStatus] = useState<string>('suggested')
  const [year, setYear] = useState('')
  const [text, setText] = useState('')
  const [open, setOpen] = useState<SkillLink | null>(null)
  const [adding, setAdding] = useState<'person' | 'ai' | null>(null)
  const state = useAsync(() => pedagogyApi.links().then((r) => r.items ?? []), [])
  const all = state.data ?? []
  const count = (s: LinkStatus) => all.filter((l) => l.status === s).length

  const rows = useMemo(
    () => state.data?.filter((l) => (!status || l.status === status) && (!year || l.skill.slice(2, 4) === year) &&
      matches(text, l.skill, l.requires, l.skill_description, l.requires_description)),
    [state.data, status, year, text],
  )
  const years = [...new Set(all.map((l) => l.skill.slice(2, 4)))].sort()

  const columns: Column<SkillLink>[] = [
    {
      key: 'skill', header: 'Habilidade', primary: true, sort: (l) => l.skill, csv: (l) => l.skill,
      render: (l) => (<><span className="cell-title">{l.skill}</span><span className="cell-sub">{l.skill_description}</span></>),
    },
    {
      key: 'requires', header: 'Precisa antes de', sort: (l) => l.requires, csv: (l) => l.requires,
      render: (l) => (<><span className="cell-title">{l.requires}</span><span className="cell-sub">{l.requires_description}</span></>),
    },
    { key: 'why', header: 'Justificativa', csv: (l) => l.justification, render: (l) => l.justification || <span className="muted">—</span> },
    { key: 'type', header: 'Tipo', hideOnMobile: true, sort: (l) => TYPES[l.type], csv: (l) => TYPES[l.type], render: (l) => TYPES[l.type] },
    {
      key: 'status', header: 'Situação', sort: (l) => STATUS[l.status].label, csv: (l) => STATUS[l.status].label,
      render: (l) => (
        <>
          <Badge tone={STATUS[l.status].tone}>{STATUS[l.status].label}</Badge>
          <span className="cell-sub">{l.reviewed_by && l.reviewed_at ? `${l.reviewed_by}, ${formatDate(l.reviewed_at)}` : ORIGIN[l.origin]}</span>
        </>
      ),
    },
    {
      key: 'act', header: 'Ação',
      render: (l) => (
        <Button size="sm" onClick={() => setOpen(l)} aria-label={`${canEdit ? 'Revisar' : 'Ver'} ${l.skill} e ${l.requires}`}>
          {canEdit ? 'Revisar' : 'Ver'}
        </Button>
      ),
    },
  ]

  return (
    <div className="stack">
      <PageHeader
        title="Pré-requisitos BNCC"
        subtitle="O que o aluno precisa saber antes de cada habilidade. As escolas só veem o que for aprovado aqui, sempre como possível causa."
        actions={canEdit && (
          <>
            <Button onClick={() => setAdding('ai')}>Pedir sugestão à IA</Button>
            <Button variant="primary" onClick={() => setAdding('person')}>Nova ligação</Button>
          </>
        )}
      />
      {state.data && (
        <p className="muted small" data-testid="links-summary">
          {count('approved')} {count('approved') === 1 ? 'aprovada' : 'aprovadas'} · {count('suggested')} a revisar · {count('rejected')} {count('rejected') === 1 ? 'recusada' : 'recusadas'}
        </p>
      )}
      <DataTable
        columns={columns}
        rows={rows}
        rowKey={(l) => l.id}
        loading={state.loading}
        error={state.error}
        onRetry={state.reload}
        exportName="pre-requisitos-bncc"
        emptyTitle={status === 'suggested' ? 'Nada para revisar com esses filtros' : 'Nenhuma ligação com esses filtros'}
        toolbar={
          <>
            <SelectFilter label="Situação" value={status} onChange={setStatus} allLabel="Todas" options={Object.entries(STATUS).map(([value, s]) => ({ value, label: s.label }))} />
            <SelectFilter label="Ano" value={year} onChange={setYear} options={years.map((y) => ({ value: y, label: `${Number(y)}º ano` }))} />
            <SearchInput value={text} onChange={setText} label="Buscar habilidade" placeholder="Código ou palavra" />
          </>
        }
      />
      {open && (
        <ReviewModal link={open} canEdit={canEdit} onClose={() => setOpen(null)}
          onDone={(l) => { setOpen(null); toast.success(l.status === 'approved' ? 'Ligação aprovada.' : 'Ligação recusada.'); state.reload() }} />
      )}
      {adding === 'person' && <NewLinkModal onClose={() => setAdding(null)} onDone={() => { setAdding(null); setStatus('suggested'); toast.success('Ligação criada. Falta aprovar.'); state.reload() }} />}
      {adding === 'ai' && (
        <SuggestModal onClose={() => setAdding(null)}
          onDone={(n) => { setAdding(null); setStatus('suggested'); toast.success(n > 0 ? `${n} ${n === 1 ? 'sugestão nova' : 'sugestões novas'} para revisar.` : 'A IA não trouxe nada novo.'); state.reload() }} />
      )}
    </div>
  )
}

function ReviewModal({ link, canEdit, onClose, onDone }: { link: SkillLink; canEdit: boolean; onClose: () => void; onDone: (l: SkillLink) => void }) {
  const [type, setType] = useState<LinkType>(link.type)
  const [why, setWhy] = useState(link.justification)
  const [busy, setBusy] = useState<LinkStatus | ''>('')
  const [error, setError] = useState('')
  const send = async (status: LinkStatus) => {
    setBusy(status)
    setError('')
    try {
      onDone(await pedagogyApi.review(link.id, { status, type, justification: why.trim() }))
    } catch (e) {
      setError(errorMessage(e))
      setBusy('')
    }
  }
  return (
    <Modal
      title={`${link.skill} precisa de ${link.requires}?`}
      onClose={onClose}
      footer={canEdit ? (
        <>
          <Button variant="ghost" onClick={onClose}>Cancelar</Button>
          <Button busy={busy === 'rejected'} disabled={!!busy} onClick={() => send('rejected')}>Recusar</Button>
          <Button variant="primary" busy={busy === 'approved'} disabled={!!busy || !why.trim()} onClick={() => send('approved')}>Aprovar</Button>
        </>
      ) : <Button onClick={onClose}>Fechar</Button>}
    >
      <div className="stack">
        {error && <p className="notice notice--warn" role="alert">{error}</p>}
        <p><strong>{link.skill}</strong> · {link.skill_description}</p>
        <p><strong>{link.requires}</strong> · {link.requires_description}</p>
        <Field label="Tipo" hint="Só “Pré-requisito” é usado para apontar uma possível causa.">
          <select className="input" value={type} disabled={!canEdit} onChange={(e) => setType(e.target.value as LinkType)}>
            {Object.entries(TYPES).map(([v, l]) => <option key={v} value={v}>{l}</option>)}
          </select>
        </Field>
        <Field label="Justificativa" hint="Aparece para o professor junto da possível causa.">
          <textarea className="input" rows={3} maxLength={300} value={why} disabled={!canEdit} onChange={(e) => setWhy(e.target.value)} />
        </Field>
        <p className="muted small">{ORIGIN[link.origin]} · versão {link.version}</p>
      </div>
    </Modal>
  )
}

/** Campo de código com o texto da BNCC embaixo, para conferir antes de salvar. */
function useSkill(code: string) {
  const ok = CODE.test(code)
  const state = useAsync(() => (ok ? pedagogyApi.skills(code).then((r) => r.items?.find((s) => s.code === code) ?? null) : Promise.resolve(null)), [code])
  const hint = !code ? 'Ex.: EF06MA03.' : !ok ? 'Código do Ensino Fundamental de um ano só, como EF06MA03.' : state.loading ? 'Procurando…' : state.data?.description ?? 'Habilidade não encontrada na BNCC.'
  return { valid: ok && !!state.data, hint }
}
const clean = (v: string) => v.replace(/\s/g, '').toUpperCase()

function NewLinkModal({ onClose, onDone }: { onClose: () => void; onDone: () => void }) {
  const [skill, setSkill] = useState('')
  const [requires, setRequires] = useState('')
  const [why, setWhy] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const a = useSkill(skill)
  const b = useSkill(requires)
  const save = async () => {
    setBusy(true)
    setError('')
    try {
      await pedagogyApi.create({ skill, requires, type: 'prerequisite', justification: why.trim() })
      onDone()
    } catch (e) {
      setError(errorMessage(e))
      setBusy(false)
    }
  }
  return (
    <Modal title="Nova ligação" onClose={onClose} footer={
      <>
        <Button variant="ghost" onClick={onClose}>Cancelar</Button>
        <Button variant="primary" busy={busy} disabled={!a.valid || !b.valid || !why.trim()} onClick={save}>Criar</Button>
      </>
    }>
      <div className="stack">
        {error && <p className="notice notice--warn" role="alert">{error}</p>}
        <Field label="Habilidade" hint={a.hint} required><input className="input" value={skill} onChange={(e) => setSkill(clean(e.target.value))} /></Field>
        <Field label="Precisa antes de" hint={b.hint} required><input className="input" value={requires} onChange={(e) => setRequires(clean(e.target.value))} /></Field>
        <Field label="Justificativa" required><textarea className="input" rows={3} maxLength={300} value={why} onChange={(e) => setWhy(e.target.value)} /></Field>
      </div>
    </Modal>
  )
}

function SuggestModal({ onClose, onDone }: { onClose: () => void; onDone: (added: number) => void }) {
  const [skill, setSkill] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const s = useSkill(skill)
  const ask = async () => {
    setBusy(true)
    setError('')
    try {
      onDone((await pedagogyApi.suggest(skill)).added)
    } catch (e) {
      setError(errorMessage(e))
      setBusy(false)
    }
  }
  return (
    <Modal title="Pedir sugestão à IA" onClose={onClose} footer={
      <>
        <Button variant="ghost" onClick={onClose}>Cancelar</Button>
        <Button variant="primary" busy={busy} disabled={!s.valid} onClick={ask}>Pedir sugestão</Button>
      </>
    }>
      <div className="stack">
        {error && <p className="notice notice--warn" role="alert">{error}</p>}
        <p>A IA procura, nos anos anteriores, o que vem antes desta habilidade. As sugestões entram como “A revisar” e o custo é da Didax.</p>
        <Field label="Habilidade" hint={s.hint} required><input className="input" value={skill} onChange={(e) => setSkill(clean(e.target.value))} /></Field>
      </div>
    </Modal>
  )
}
