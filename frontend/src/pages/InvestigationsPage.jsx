import { useId, useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'

import { listClasses } from '../api/classes.js'
import { createKit, listInvestigations, listKits } from '../api/radar.js'
import BnccPicker from '../components/BnccPicker.jsx'
import { IconPlus } from '../components/icons/Icons.jsx'
import Pagination from '../components/Pagination.jsx'
import { Tag } from '../components/planEditor/PlanEditorParts.jsx'
import InvestigationPanel from '../components/radar/InvestigationPanel.jsx'
import RadarFilters from '../components/radar/RadarFilters.jsx'
import StartInvestigationDialog from '../components/radar/StartInvestigationDialog.jsx'
import StudentPreview from '../components/radar/StudentPreview.jsx'
import { Banner, Modal, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { usePagination } from '../hooks/usePagination.js'
import { useRole } from '../hooks/useRole.jsx'
import { downloadCSV } from '../lib/csv.js'
import { subjectTabs } from '../lib/diagnosis.js'
import { CONCLUSION, investigationBoard, investigationRows, kitFor, kitProgress, kitStock } from '../lib/radar.js'
import '../components/radar/Radar.css'
import './DiagnosisPage.css'
import '../components/RecoveryDialog.css'
import './InterventionsPage.css'
import './ModulePages.css'
import './PlanEditorPage.css'
import './PlansListPage.css'

const FILTERS = [
  { id: '', label: 'Todas' },
  { id: 'prep', label: 'Em preparo' },
  { id: 'open', label: 'Em andamento' },
  { id: 'done', label: 'Concluídas' },
]
const day = (iso) => new Date(iso).toLocaleDateString('pt-BR')

/**
 * Investigações do Radar. O cartão é a habilidade numa turma, como o professor
 * pensa nela: em preparo (questões), em andamento e concluída. Os alunos e o
 * caminho de cada um abrem no painel. Só o professor prepara e envia; a
 * coordenação e a direção acompanham.
 */
export default function InvestigationsPage() {
  const { href } = useRole()
  const { user } = useAuth()
  useDocumentTitle('Investigações')
  const isTeacher = user?.role === 'professor'
  const [params, setParams] = useSearchParams()
  const filter = FILTERS.some((f) => f.id === params.get('ver')) ? params.get('ver') ?? '' : ''
  const classId = params.get('turma') ?? ''
  const subject = params.get('disciplina') ?? ''
  const set = (k, v) => {
    const next = new URLSearchParams(params)
    if (v) next.set(k, v)
    else next.delete(k)
    setParams(next, { replace: true })
  }
  const [creating, setCreating] = useState(false)
  const [starting, setStarting] = useState(null)
  const [preview, setPreview] = useState(null)
  const [notice, setNotice] = useState(null)
  const { data, error, loading, reload } = useAsync(async (signal) => {
    const [classes, kits, investigations] = await Promise.all([listClasses(signal), listKits({}, signal), listInvestigations({}, signal)])
    return { classes: classes.items ?? [], kits: kits.items ?? [], investigations: investigations.items ?? [] }
  }, { deps: [] })

  const board = data ? investigationBoard({ ...data, classId, subject }) : []
  const count = (id) => (id ? board.filter((x) => x.status === id).length : board.length)
  const items = filter ? board.filter((x) => x.status === filter) : board
  const pager = usePagination(items, `${filter}|${classId}|${subject}`)
  const group = data ? investigationBoard(data).find((x) => x.kind === 'group' && x.id === params.get('grupo')) : null
  const rooms = data?.classes ?? []
  const filtered = Boolean(classId || subject || filter)
  const send = (kit, klass) => { set('grupo', ''); setStarting({ kit, klass }) }

  return (
    <div className="pe pl rd-board">
      <RadarFilters
        classes={{ value: classId, options: rooms.map((c) => ({ value: c.id, label: c.name })), onChange: (v) => set('turma', v) }}
        subject={{ value: subject, options: subjectTabs(rooms), onChange: (v) => set('disciplina', v) }}
        exporting={{ disabled: items.length === 0, title: 'Baixar esta lista em planilha (CSV)', onExport: () => downloadCSV('investigacoes', investigationRows(items)) }} />
      {notice && <Banner tone={notice.tone} onClose={() => setNotice(null)}>{notice.text}</Banner>}
      {loading && !data && <p role="status" className="pe-loading pl-loading"><Spinner /> Carregando…</p>}
      {error && (
        <Banner tone="error">
          {error.userMessage || 'Não foi possível carregar as investigações.'}{' '}
          <button type="button" className="banner__inline" onClick={reload}>Tentar de novo</button>
        </Banner>
      )}
      {data && (
        <>
          <div className="dg-toolbar">
            <div className="dg-seg" role="group" aria-label="Situação">
              {FILTERS.map((f) => (
                <button key={f.id} type="button" aria-pressed={filter === f.id} onClick={() => set('ver', f.id)}>{f.label} <span>{count(f.id)}</span></button>
              ))}
            </div>
            {isTeacher && (
              <div className="radar-tools">
                <button type="button" className="pe-btn pe-btn--primary" onClick={() => setCreating(true)}><IconPlus aria-hidden="true" /> Nova investigação</button>
              </div>
            )}
          </div>

          {items.length === 0 ? <Empty filtered={filtered} isTeacher={isTeacher} href={href} /> : (
            <>
              <ul className="rd-cards" data-testid="investigations-board">
                {pager.items.map((x) => (x.kind === 'kit'
                  ? <KitCard key={x.id} kit={x} href={href} onSend={isTeacher ? () => send(data.kits.find((k) => k.id === x.id)) : null} />
                  : <GroupCard key={x.id} group={x} onOpen={() => set('grupo', x.id)} />))}
              </ul>
              <Pagination pager={pager} noun={['investigação', 'investigações']} label="Paginação" />
            </>
          )}
        </>
      )}

      {group && !preview && (
        <InvestigationPanel group={group} kit={kitFor(data.kits, group)} onClose={() => set('grupo', '')} onPreview={() => setPreview(kitFor(data.kits, group))}
          onSend={isTeacher && kitFor(data.kits, group)?.status === 'released' ? () => send(kitFor(data.kits, group), data.classes.find((c) => c.id === group.class_id)) : null} />
      )}
      {preview && <StudentPreview kit={preview} onClose={() => setPreview(null)} />}
      {creating && (
        <NewDialog classes={data.classes} kits={data.kits} onClose={() => setCreating(false)} onReady={(kit, klass) => { setCreating(false); send(kit, klass) }} />
      )}
      {starting && (
        <StartInvestigationDialog kit={starting.kit} klass={starting.klass} description={starting.kit.description} onClose={() => setStarting(null)}
          onStarted={(res) => { setStarting(null); setNotice(res); reload() }} />
      )}
    </div>
  )
}

function Empty({ filtered, isTeacher, href }) {
  return (
    <div className="pl-empty">
      <div className="pl-empty__text">
        <h2 className="pl-empty__title">{filtered ? 'Nada com esses filtros' : 'Nenhuma investigação ainda'}</h2>
        <p className="pl-empty__desc">
          {isTeacher ? 'Comece por uma habilidade em que o diagnóstico ainda deixa dúvida.' : 'Quando um professor iniciar uma investigação, ela aparece aqui.'}
        </p>
      </div>
      <Link className="pe-btn pe-btn--secondary" to={href('/radar/diagnostico?visao=atencao')}>Abrir o diagnóstico</Link>
    </div>
  )
}

function CardHead({ code, meta, title, tone, status }) {
  return (
    <>
      <div className="rd-card__top">
        <span className="rd-code">{code}</span>
        <span className="rd-card__meta">{meta}</span>
        <Tag tone={tone}>{status}</Tag>
      </div>
      <h2 className="rd-card__title" title={title}>{title || code}</h2>
    </>
  )
}

function Bar({ label, value, done, total, ok }) {
  return (
    <div className="rd-progress">
      <p><span>{label}</span><strong>{value}</strong></p>
      <div className={`rd-bar${ok ? ' rd-bar--ok' : ''}`} aria-hidden="true"><span style={{ width: `${total ? (done / total) * 100 : 0}%` }} /></div>
    </div>
  )
}

function GroupCard({ group: g, onOpen }) {
  const done = g.status === 'done'
  const found = Object.keys(CONCLUSION).filter((c) => g.counts[c] > 0)
  return (
    <li className="rd-card">
      <CardHead code={g.skill_code} meta={`${g.class_name} · ${g.subject}`} title={g.description} tone={done ? 'positive' : 'primary'} status={done ? 'Concluída' : 'Em andamento'} />
      <Bar label="Alunos com conclusão" value={`${g.finished} de ${g.total}`} done={g.finished} total={g.total} ok={done} />
      {found.length > 0
        ? <ul className="rd-results" aria-label="Conclusões">{found.map((c) => <li key={c}><Tag tone={CONCLUSION[c].tone}>{g.counts[c]} · {CONCLUSION[c].label}</Tag></li>)}</ul>
        : null}
      <div className="rd-card__foot">
        <span>Enviada em {day(g.updated_at)}</span>
        <button type="button" className="pe-btn pe-btn--secondary" onClick={onOpen} aria-label={`${done ? 'Ver resultados' : 'Acompanhar'} de ${g.skill_code} em ${g.class_name}`}>{done ? 'Ver resultados' : 'Acompanhar'}</button>
      </div>
    </li>
  )
}

function KitCard({ kit, href, onSend }) {
  const stock = kitStock(kit)
  const ready = kit.kit_status === 'released'
  const link = href(`/radar/investigacoes/questoes/${kit.id}`)
  const act = kit.can_edit && !ready ? 'Revisar e liberar' : 'Ver questões'
  return (
    <li className="rd-card">
      <CardHead code={kit.skill_code} meta={`${kit.grade} · ${kit.subject}`} title={kit.description} tone={ready ? 'primary' : 'warning'} status={ready ? 'Pronta para enviar' : 'Em preparo'} />
      <Bar label="Questões revisadas" value={`${stock.reviewed} de ${stock.need}`} done={stock.reviewed} total={stock.need} ok={ready} />
      <p className={ready ? 'rd-muted' : 'iv-step iv-step--warning'}>{ready ? 'Falta escolher os alunos.' : kitProgress({ ...kit, status: kit.kit_status })}</p>
      <div className="rd-card__foot">
        <span>Por {kit.owner_name || 'professor'}</span>
        {ready && onSend
          ? <button type="button" className="pe-btn pe-btn--primary" onClick={onSend} aria-label={`Escolher alunos para ${kit.skill_code}`}>Escolher alunos</button>
          : <Link className={`pe-btn pe-btn--${act === 'Ver questões' ? 'secondary' : 'primary'}`} to={link} aria-label={`${act} de ${kit.skill_code}`}>{act}</Link>}
      </div>
    </li>
  )
}

/** Turma e habilidade. Com questões liberadas vai direto aos alunos; sem elas, ao preparo. */
function NewDialog({ classes, kits, onClose, onReady }) {
  const navigate = useNavigate()
  const { href } = useRole()
  const ids = useId()
  const options = classes.flatMap((c) => (c.my_subjects ?? c.subjects ?? []).map((s) => ({ klass: c, subject: s })))
  const [at, setAt] = useState(options.length === 1 ? '0' : '')
  const [codes, setCodes] = useState([])
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)
  const pick = at === '' ? null : options[Number(at)]
  const kit = pick && codes[0] ? kitFor(kits, { subject: pick.subject, skill_code: codes[0] }) : null
  const released = kit?.status === 'released'
  const submit = async () => {
    if (released) return onReady(kit, pick.klass)
    setBusy(true)
    setError(null)
    try {
      const k = kit?.can_edit ? kit : await createKit({ skillCode: codes[0], subject: pick.subject, grade: pick.klass.grade })
      navigate(href(`/radar/investigacoes/questoes/${k.id}`))
    } catch (err) {
      setError(err.userMessage || err.message)
      setBusy(false)
    }
    return undefined
  }
  return (
    <Modal title="Nova investigação" onClose={() => !busy && onClose()} footer={
      <>
        <button type="button" className="btn btn--ghost" disabled={busy} onClick={onClose}>Cancelar</button>
        <button type="button" className="btn btn--primary" disabled={busy || !pick || codes.length === 0} onClick={submit}>{busy ? <Spinner /> : null} {released ? 'Escolher alunos' : 'Preparar questões'}</button>
      </>
    }>
      <div className="recovery" data-testid="new-investigation">
        {error && <Banner tone="error">{error}</Banner>}
        <label className="recovery__field" htmlFor={`${ids}-class`}>
          <span className="recovery__label">Turma e disciplina</span>
          <select id={`${ids}-class`} className="module-select" value={at} disabled={busy} onChange={(e) => { setAt(e.target.value); setCodes([]) }}>
            <option value="">{options.length ? 'Escolha' : 'Nenhuma turma com disciplina sua'}</option>
            {options.map((o, i) => <option key={`${o.klass.id}|${o.subject}`} value={i}>{o.klass.name} · {o.subject}</option>)}
          </select>
        </label>
        <div className="recovery__field">
          <span className="recovery__label" id={`${ids}-skill`}>Habilidade a investigar</span>
          <BnccPicker single codes={codes} onChange={setCodes} subject={pick?.subject ?? ''} grade={pick?.klass.grade ?? ''} labelledBy={`${ids}-skill`} />
        </div>
        {codes[0] && (
          <p className="rd-note">
            {released ? `Já há questões liberadas de ${codes[0]}. Falta escolher os alunos.` : `Próximo passo: separar questões do banco ou gerar com IA, revisar e liberar. Cada aluno responde no máximo 8.`}
          </p>
        )}
      </div>
    </Modal>
  )
}
