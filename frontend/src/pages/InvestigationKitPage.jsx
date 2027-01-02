import { useId, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'

import { getKit, getKitBank, kitAction, updateKit } from '../api/radar.js'
import { useConfirm } from '../components/Confirm.jsx'
import { IconSparkles } from '../components/icons/Icons.jsx'
import InfoTip from '../components/InfoTip.jsx'
import { Button, SectionCard, Tag } from '../components/planEditor/PlanEditorParts.jsx'
import StartInvestigationDialog from '../components/radar/StartInvestigationDialog.jsx'
import StudentPreview from '../components/radar/StudentPreview.jsx'
import { Banner, Modal, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useRole } from '../hooks/useRole.jsx'
import { DIFFICULTY, LETTERS, kitGroups, kitProgress, kitStock } from '../lib/radar.js'
import './ModulePages.css'
import './PlanEditorPage.css'
import './InterventionsPage.css'

/**
 * Preparo de uma investigação: separar questões do banco, gerar as que
 * faltam, revisar uma a uma e liberar. Nada chega ao aluno sem revisão, e a
 * questão nunca é gerada na hora em que ele responde.
 */
export default function InvestigationKitPage() {
  const { id } = useParams()
  const navigate = useNavigate()
  const { href } = useRole()
  const { user } = useAuth()
  const confirm = useConfirm()
  const { data: kit, error, loading, reload, setData } = useAsync((signal) => getKit(id, signal), { deps: [id] })
  const [busy, setBusy] = useState('')
  const [feedback, setFeedback] = useState(null)
  const [bank, setBank] = useState(false)
  const [editing, setEditing] = useState(null)
  const [starting, setStarting] = useState(false)
  const [preview, setPreview] = useState(false)
  useDocumentTitle(kit ? `Questões de ${kit.skill_code}` : 'Questões da investigação')

  if (loading && !kit) return <div className="pe iv"><p role="status" className="pe-loading"><Spinner /> Carregando as questões…</p></div>
  if (!kit) {
    return (
      <div className="pe iv">
        <div className="pe-fail">
          <h1 className="pe-fail__title">Não foi possível abrir as questões</h1>
          <p className="pe-fail__text">{error?.userMessage || 'O link pode estar incompleto.'}</p>
          <div className="pe-head__actions">
            <Link className="pe-btn pe-btn--secondary" to={href('/radar/investigacoes?ver=prep')}>Voltar às investigações</Link>
            <Button onClick={reload}>Tentar de novo</Button>
          </div>
        </div>
      </div>
    )
  }

  const run = async (name, fn, ok) => {
    setBusy(name)
    setFeedback(null)
    try {
      setData(await fn())
      if (ok) setFeedback({ tone: 'success', text: ok })
      return true
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
      return false
    } finally {
      setBusy('')
    }
  }
  const draft = kit.status === 'draft'
  const edit = kit.can_edit && draft
  const ready = draft && kit.missing === 0 && kit.unreviewed === 0
  const reopen = async () => {
    const ok = await confirm({
      title: 'Reabrir para mudar?',
      message: 'O conjunto sai de uso até ser liberado de novo. Quem já está respondendo continua com as questões que recebeu.',
      confirmLabel: 'Reabrir',
    })
    if (ok) run('reopen', () => kitAction(id, 'reopen'), 'Conjunto reaberto.')
  }

  return (
    <div className="pe iv">
      <nav aria-label="Caminho" className="pe-crumbs">
        <Link to={href('/radar/investigacoes?ver=prep')}>Investigações</Link> / <span className="pe-crumbs__here">{kit.skill_code}</span>
      </nav>
      <header className="pe-head">
        <div className="pe-head__main">
          <h1 className="iv-title">Investigar {kit.skill_code}</h1>
          <div className="pe-head__meta">
            <span>{[kit.subject, kit.grade, kit.owner_name && `Por ${kit.owner_name}`].filter(Boolean).join(' · ')}</span>
            <Tag tone={draft ? 'warning' : 'positive'}><span data-testid="kit-status">{draft ? 'Em preparo' : 'Liberado'}</span></Tag>
          </div>
          {kit.description && <p className="iv-dates">{kit.description}</p>}
        </div>
        <div className="pe-head__actions">
          {kit.questions.length > 0 && <Button variant="secondary" onClick={() => setPreview(true)}>Visão do aluno</Button>}
          {!draft && user?.role === 'professor' && <Button onClick={() => setStarting(true)}>Escolher alunos</Button>}
          {!draft && kit.can_edit && <Button variant="secondary" disabled={Boolean(busy)} onClick={reopen}>Reabrir para mudar</Button>}
        </div>
      </header>
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}

      {draft && (
        <SectionCard title={<>{kitProgress(kit)} <InfoTip label="Quantas questões são precisas" text={stockHelp(kit)} /></>}>
          <div className="rd-stack" data-testid="kit-progress">
            <ul className="rd-stock" aria-label="Questões revisadas">
              {kitStock(kit).rows.map((r) => (
                <li key={`${r.skill_code}|${r.difficulty ?? ''}`}>
                  <span>{r.skill_code} · {r.difficulty ? DIFFICULTY[r.difficulty] : 'vem antes'}</span>
                  <Tag tone={r.reviewed >= r.need ? 'positive' : 'warning'}>{r.reviewed} de {r.need} revisadas</Tag>
                </li>
              ))}
            </ul>
            {edit ? (
              <div className="rd-actions">
                {ready ? (
                  <Button disabled={Boolean(busy)} onClick={() => run('release', () => kitAction(id, 'release'), 'Questões liberadas. Agora escolha os alunos.')}>
                    {busy === 'release' ? <Spinner /> : null} Liberar para investigar
                  </Button>
                ) : kit.missing > 0 && (
                  <Button disabled={Boolean(busy)} onClick={() => run('generate', () => kitAction(id, 'generate'), 'Questões criadas. Revise cada uma antes de liberar.')}>
                    {busy === 'generate' ? <Spinner /> : <IconSparkles />} {busy === 'generate' ? 'Gerando questões…' : `Gerar ${kit.missing === 1 ? 'a que falta' : `as ${kit.missing} que faltam`} com IA`}
                  </Button>
                )}
                <Button variant="secondary" disabled={Boolean(busy)} onClick={() => setBank(true)}>Separar do banco</Button>
              </div>
            ) : <p className="rd-muted">Só quem criou o conjunto muda as questões.</p>}
          </div>
        </SectionCard>
      )}

      {kitGroups(kit).map((g) => (
        <SectionCard key={g.skill_code} title={g.target ? `${g.skill_code} · habilidade investigada` : `${g.skill_code} · vem antes`}>
          <div data-testid={`kit-group-${g.skill_code}`}>
            {!g.target && g.description && <p className="rd-muted">{g.description}</p>}
            {g.questions.length === 0 && <p className="rd-muted">Nenhuma questão ainda.</p>}
            <ul className="rd-rows">
              {g.questions.map((q) => (
                <li key={q.id} className="rd-question" data-testid="kit-question">
                  <div className="rd-question__head">
                    <span className="rd-muted">{DIFFICULTY[q.difficulty]}</span>
                    {!edit && <Tag tone={q.reviewed ? 'positive' : 'warning'}>{q.reviewed ? 'Revisada' : 'Falta revisar'}</Tag>}
                  </div>
                  <Question q={q} />
                  {edit && (
                    <div className="rd-actions">
                      <label className="rd-check">
                        <input type="checkbox" checked={q.reviewed} disabled={Boolean(busy)}
                          onChange={(e) => run('review', () => updateKit(id, e.target.checked ? { reviewed: [q.id] } : { unreviewed: [q.id] }))} />
                        Revisei esta questão
                      </label>
                      <Button variant="ghost" disabled={Boolean(busy)} onClick={() => setEditing(q)}>Editar</Button>
                      <Button variant="ghost" disabled={Boolean(busy)} onClick={() => run('remove', () => updateKit(id, { remove: [q.id] }), 'Questão tirada do conjunto.')}>Tirar</Button>
                    </div>
                  )}
                </li>
              ))}
            </ul>
          </div>
        </SectionCard>
      ))}

      {bank && (
        <BankDialog id={id} onClose={() => setBank(false)} busy={busy === 'add'}
          onAdd={async (list) => { await run('add', () => updateKit(id, { add: list }), `${list.length === 1 ? '1 questão separada' : `${list.length} questões separadas`} do banco.`); setBank(false) }} />
      )}
      {editing && (
        <EditDialog q={editing} onClose={() => setEditing(null)}
          onSave={async (next) => { setData(await updateKit(id, { edit: next })); setEditing(null); setFeedback({ tone: 'success', text: 'Questão alterada. Marque como revisada quando estiver certa.' }) }} />
      )}
      {preview && <StudentPreview kit={kit} onClose={() => setPreview(false)} />}
      {starting && (
        <StartInvestigationDialog kit={kit} description={kit.description} onClose={() => setStarting(false)}
          onStarted={() => navigate(href('/radar/investigacoes'))} />
      )}
    </div>
  )
}

function stockHelp(kit) {
  const before = kit.prerequisites.map((p) => p.skill_code).join(', ')
  return `São 3 questões fáceis, 3 médias e 3 difíceis da habilidade${before ? `, e 3 de cada habilidade que vem antes (${before})` : ''}. Cada aluno responde no máximo 8.`
    + (before ? '' : ' Ainda não há habilidade anterior aprovada: a investigação confirma ou não a dificuldade, sem apontar uma causa.')
}

function Question({ q }) {
  return (
    <>
      <p className="rd-text">{q.prompt}</p>
      <ul className="rd-choices">
        {q.choices.map((c, i) => (
          <li key={i} className={i === q.answer ? 'is-key' : undefined}>
            <span>{LETTERS[i]})</span><span>{c}{i === q.answer && ' · certa'}</span>
          </li>
        ))}
      </ul>
    </>
  )
}

function BankDialog({ id, busy, onAdd, onClose }) {
  const { data, error, loading } = useAsync((signal) => getKitBank(id, signal), { deps: [id] })
  const [picked, setPicked] = useState([])
  const items = data?.items ?? []
  return (
    <Modal title="Separar do banco" wide onClose={() => !busy && onClose()} footer={
      <>
        <button type="button" className="btn btn--ghost" disabled={busy} onClick={onClose}>Cancelar</button>
        <button type="button" className="btn btn--primary" disabled={busy || picked.length === 0} onClick={() => onAdd(picked)}>
          {busy ? <Spinner /> : null} Separar {picked.length > 0 ? picked.length : ''}
        </button>
      </>
    }>
      {loading && !data && <p role="status" className="pe-loading"><Spinner /> Procurando no banco…</p>}
      {error && <Banner tone="error">{error.userMessage || 'Não foi possível abrir o banco.'}</Banner>}
      {data && items.length === 0 && <p className="rd-muted">O banco não tem outra questão de múltipla escolha, com pelo menos 3 alternativas e gabarito, para estas habilidades.</p>}
      <ul className="rd-rows">
        {items.map((q) => (
          <li key={q.id} className="rd-question">
            <label className="rd-check rd-check--pick">
              <input type="checkbox" checked={picked.includes(q.id)} disabled={busy}
                onChange={() => setPicked((v) => (v.includes(q.id) ? v.filter((x) => x !== q.id) : [...v, q.id]))} />
              <span className="rd-stack">
                <span className="rd-muted">{q.skill_code} · {DIFFICULTY[q.difficulty]}</span>
                <span className="rd-text">{q.prompt}</span>
              </span>
            </label>
          </li>
        ))}
      </ul>
    </Modal>
  )
}

const MIN_CHOICES = 3
const MAX_CHOICES = 6

function EditDialog({ q, onSave, onClose }) {
  const ids = useId()
  const [form, setForm] = useState({ prompt: q.prompt, difficulty: q.difficulty, choices: [...q.choices], answer: q.answer })
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)
  const setChoice = (i, v) => setForm((f) => ({ ...f, choices: f.choices.map((c, k) => (k === i ? v : c)) }))
  const remove = (i) => setForm((f) => ({ ...f, choices: f.choices.filter((_, k) => k !== i), answer: f.answer === i ? -1 : f.answer > i ? f.answer - 1 : f.answer }))
  const submit = async () => {
    setBusy(true)
    setError(null)
    try {
      await onSave({ id: q.id, ...form })
    } catch (err) {
      setError(err.userMessage || err.message)
      setBusy(false)
    }
  }
  return (
    <Modal title="Editar questão" onClose={() => !busy && onClose()} footer={
      <>
        <button type="button" className="btn btn--ghost" disabled={busy} onClick={onClose}>Cancelar</button>
        <button type="button" className="btn btn--primary" disabled={busy || !form.prompt.trim() || form.answer < 0} onClick={submit}>{busy ? <Spinner /> : null} Salvar</button>
      </>
    }>
      <div className="rd-stack">
        {error && <Banner tone="error">{error}</Banner>}
        <div className="pe-field">
          <label className="pe-field__label" htmlFor={`${ids}-prompt`}>Enunciado</label>
          <textarea id={`${ids}-prompt`} className="pe-textarea" rows="4" value={form.prompt} disabled={busy} onChange={(e) => setForm({ ...form, prompt: e.target.value })} />
        </div>
        <div className="pe-field">
          <label className="pe-field__label" htmlFor={`${ids}-level`}>Dificuldade</label>
          <select id={`${ids}-level`} className="module-select" value={form.difficulty} disabled={busy} onChange={(e) => setForm({ ...form, difficulty: e.target.value })}>
            {Object.entries(DIFFICULTY).map(([v, l]) => <option key={v} value={v}>{l}</option>)}
          </select>
        </div>
        <fieldset className="recovery__field">
          <legend>Alternativas (marque a certa)</legend>
          {form.choices.map((c, i) => (
            <div key={i} className="rd-edit__choice">
              <input type="radio" name={`${ids}-key`} checked={form.answer === i} disabled={busy} aria-label={`A certa é a ${LETTERS[i]}`} onChange={() => setForm({ ...form, answer: i })} />
              <input className="pe-input" value={c} disabled={busy} aria-label={`Alternativa ${LETTERS[i]}`} onChange={(e) => setChoice(i, e.target.value)} />
              {form.choices.length > MIN_CHOICES && <button type="button" className="btn btn--ghost" disabled={busy} aria-label={`Tirar a alternativa ${LETTERS[i]}`} onClick={() => remove(i)}>Tirar</button>}
            </div>
          ))}
          {form.choices.length < MAX_CHOICES && (
            <span><button type="button" className="btn btn--ghost" disabled={busy} onClick={() => setForm({ ...form, choices: [...form.choices, ''] })}>Adicionar alternativa</button></span>
          )}
        </fieldset>
      </div>
    </Modal>
  )
}
