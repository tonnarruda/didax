import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { Link, useParams, useSearchParams } from 'react-router-dom'

import * as assessmentsApi from '../api/assessments.js'
import { listClasses } from '../api/classes.js'
import * as scans from '../api/scans.js'
import { Tag } from '../components/planEditor/PlanEditorParts.jsx'
import { Tabs } from '../components/Tabs.jsx'
import { Banner, Spinner } from '../components/ui.jsx'
import { useRole } from '../hooks/useRole.jsx'
import { countsText, openBatches, originLabel, problemPages, readingPages, rosterStatus } from '../lib/assessmentCorrection.js'
import { scoreLabel } from '../lib/format.js'
import { ACCEPT, reasonText, statusLabel, statusTone } from '../lib/scanSheets.js'
import { CorrectionModal, useCorrectionEditor } from './CorrectionsPage.jsx'
import { OpenGradingPanel } from './OpenGradingPage.jsx'
import { ReviewModal } from './ScanBatchPage.jsx'
import '../components/ScanSheets.css'
import './ModulePages.css'
import './PlanEditorPage.css'
import './PlansListPage.css'
import './CorrectionsPage.css'
import './AssessmentCorrectionPage.css'

const POLL_MS = 4000
const TABS = [
  { id: 'alunos', label: 'Alunos' },
  { id: 'discursivas', label: 'Discursivas' },
  { id: 'folhas', label: 'Folhas com problema' },
]

/**
 * Tela única de correção de uma avaliação numa turma (PRD correcao-unificada,
 * 5.2): enviar as fotos das provas impressas, ver cada aluno, corrigir as
 * discursivas com a IA e resolver as folhas que a leitura não resolveu. A
 * prova pelo app entra sozinha na mesma lista.
 */
export default function AssessmentCorrectionPage() {
  const { id } = useParams()
  const { href, readOnly } = useRole()
  const [params, setParams] = useSearchParams()
  const classId = params.get('turma') ?? ''
  const tab = TABS.some((t) => t.id === params.get('aba')) ? params.get('aba') : 'alunos'
  const [assessment, setAssessment] = useState(null)
  const [classes, setClasses] = useState([])
  const [roster, setRoster] = useState(null)
  const [batches, setBatches] = useState([])
  const [error, setError] = useState(null)
  const [feedback, setFeedback] = useState(null)
  const [uploading, setUploading] = useState('')
  const [reviewing, setReviewing] = useState(null)
  const [busyPage, setBusyPage] = useState('')
  const [downloading, setDownloading] = useState(false)
  const fileRef = useRef(null)

  const setParam = (key, value) => {
    const next = new URLSearchParams(params)
    if (value) next.set(key, value)
    else next.delete(key)
    setParams(next, { replace: true })
  }

  useEffect(() => {
    const ctrl = new AbortController()
    assessmentsApi.get(id, ctrl.signal).then(setAssessment).catch((err) => { if (err?.name !== 'AbortError') setError(err) })
    listClasses(ctrl.signal).then((d) => setClasses(d?.items ?? [])).catch(() => {})
    return () => ctrl.abort()
  }, [id])

  // Turma: a da URL ou a primeira da avaliação.
  const classOptions = useMemo(
    () => (assessment?.class_ids ?? []).map((cid) => ({ value: cid, label: classes.find((c) => c.id === cid)?.name || 'Turma' })),
    [assessment, classes],
  )
  useEffect(() => {
    if (!classId && classOptions.length) setParam('turma', classOptions[0].value)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [classId, classOptions])

  const load = useCallback(async (signal) => {
    if (!classId) return
    try {
      const [r, b] = await Promise.all([
        assessmentsApi.correction(id, classId, signal),
        readOnly ? Promise.resolve({ items: [] }) : scans.listBatches(id, signal),
      ])
      // A lista de lotes traz só os contadores: as páginas vêm dos lotes que
      // ainda têm alguma aberta (na fila, lendo, em revisão ou não lida).
      const open = openBatches(b?.items ?? [])
      const full = await Promise.all(open.map((x) => scans.getBatch(x.id, signal)))
      setRoster(r)
      setBatches(full)
      setError(null)
    } catch (err) {
      if (err?.name !== 'AbortError') setError(err)
    }
  }, [id, classId, readOnly])

  useEffect(() => {
    const ctrl = new AbortController()
    setRoster(null)
    load(ctrl.signal)
    return () => ctrl.abort()
  }, [load])

  const [justSent, setJustSent] = useState(0)
  const problems = useMemo(() => problemPages(batches, classId), [batches, classId])
  // Logo depois do envio a tela confere de novo por alguns ciclos, mesmo que
  // o worker já tenha lido tudo entre um carregamento e outro.
  const reading = readingPages(problems) || justSent > 0
  useEffect(() => {
    if (justSent <= 0) return undefined
    const t = setTimeout(() => setJustSent((n) => n - 1), POLL_MS)
    return () => clearTimeout(t)
  }, [justSent])
  useEffect(() => {
    if (!reading) return undefined
    const timer = setInterval(() => { load() }, POLL_MS)
    return () => clearInterval(timer)
  }, [reading, load])

  const editor = useCorrectionEditor({ readOnly, onSaved: () => load(), onFeedback: setFeedback })

  // Envio das fotos: um lote por envio, um arquivo por requisição (SC-10).
  const upload = async (files) => {
    if (!files?.length) return
    setFeedback(null)
    try {
      const b = await scans.createBatch(id)
      let n = 0
      for (const f of files) {
        n += 1
        setUploading(`Enviando ${n} de ${files.length}…`)
        await scans.uploadFile(b.id, f)
      }
      setFeedback({ tone: 'info', text: `${files.length} ${files.length === 1 ? 'arquivo enviado' : 'arquivos enviados'}. As folhas são lidas pelo QR Code e entram na lista sozinhas.` })
      setJustSent(3)
      await load()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setUploading('')
      if (fileRef.current) fileRef.current.value = ''
    }
  }

  const downloadCadernos = async () => {
    setDownloading(true)
    setFeedback(null)
    try {
      await assessmentsApi.exportAssessment(id, 'pdf', { with_sheets: true, class_id: classId })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setDownloading(false)
    }
  }

  const act = async (page, fn, done) => {
    setBusyPage(page.id)
    try {
      await fn(page.id)
      await load()
      if (done) setFeedback({ tone: 'success', text: done })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusyPage('')
    }
  }

  const items = useMemo(() => Object.fromEntries((assessment?.items ?? []).map((it, i) => [i, it])), [assessment])
  const hasOpen = (assessment?.items ?? []).some((it) => it.type === 'open')

  if (error && !roster) {
    return (
      <div className="pe co">
        <div className="pe-fail">
          <h1 className="pe-fail__title">Não foi possível abrir a correção</h1>
          <p className="pe-fail__text">{error.userMessage || 'A avaliação pode ter sido removida ou o link está incompleto.'}</p>
          <div className="pe-head__actions">
            <Link className="pe-btn pe-btn--secondary" to={href('/correcoes')}>Voltar às correções</Link>
            <button type="button" className="pe-btn pe-btn--primary" onClick={() => load()}>Tentar de novo</button>
          </div>
        </div>
      </div>
    )
  }
  if (!assessment || !roster) {
    return <div className="pe co"><p role="status" className="pe-loading"><Spinner /> Carregando a correção…</p></div>
  }

  const counts = roster.counts ?? {}
  const students = roster.students ?? []

  return (
    <div className="pe co ac-page">
      <nav aria-label="Caminho" className="pe-crumbs">
        <Link to={href('/correcoes')}>Correções</Link> / <span className="pe-crumbs__here">{assessment.title}</span>
      </nav>
      <header className="ac-head">
        <div className="ac-head__main">
          <h1 className="co-title">{assessment.title}</h1>
          <div className="ac-head__meta">
            {classOptions.length > 1 ? (
              <label className="ac-class">
                <span className="sr-only">Turma</span>
                <select value={classId} onChange={(e) => setParam('turma', e.target.value)}>
                  {classOptions.map((c) => <option key={c.value} value={c.value}>{c.label}</option>)}
                </select>
              </label>
            ) : <strong>{classOptions[0]?.label}</strong>}
            <span>{countsText(counts)}</span>
          </div>
        </div>
        {!readOnly && (
          <div className="ac-head__actions">
            <button type="button" className="pe-btn pe-btn--secondary" onClick={downloadCadernos} disabled={downloading}>
              {downloading ? <Spinner /> : null} Baixar provas com QR
            </button>
            <button type="button" className="pe-btn pe-btn--primary" onClick={() => fileRef.current?.click()} disabled={Boolean(uploading)}>
              {uploading ? <><Spinner /> {uploading}</> : 'Enviar fotos das provas'}
            </button>
            <input ref={fileRef} type="file" accept={ACCEPT} multiple hidden onChange={(e) => upload([...e.target.files])} />
          </div>
        )}
      </header>

      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}
      {reading && <Banner tone="info">Lendo as folhas enviadas. A tela se atualiza sozinha.</Banner>}

      <div className="pl-tabs-row">
        <Tabs
          tabs={TABS.filter((t) => (t.id !== 'folhas' || !readOnly)).map((t) => ({
            id: t.id,
            label: t.label,
            count: t.id === 'folhas' ? problems.length : t.id === 'discursivas' ? (counts.review ?? 0) : undefined,
          }))}
          active={tab}
          onChange={(t) => setParam('aba', t === 'alunos' ? '' : t)}
          idPrefix="ac"
          label="Correção da turma"
          panels={false}
          className="pe-tabs pl-tabs"
        />
      </div>

      {tab === 'alunos' && (
        students.length === 0 ? (
          <div className="pl-empty">
            <div className="pl-empty__text">
              <h2 className="pl-empty__title">Nenhum aluno recebeu esta avaliação nesta turma</h2>
              <p className="pl-empty__desc">Matricule os alunos na turma ou confira a quem a avaliação foi enviada.</p>
            </div>
          </div>
        ) : (
          <section className="pe-card ac-roster" aria-label="Alunos">
            {counts.received === 0 && !readOnly && (
              <p className="ac-hint">Nenhuma prova recebida ainda. Baixe as provas com QR, aplique e envie as fotos; as provas feitas pelo app entram aqui sozinhas.</p>
            )}
            <ul className="ac-list">
              {students.map((row) => {
                const st = rosterStatus(row)
                return (
                  <li key={row.student_id} className="ac-row">
                    <div className="ac-row__who">
                      <strong>{row.student_name}</strong>
                      <span>{[originLabel(row), row.open_to_review ? `${row.open_to_review} ${row.open_to_review === 1 ? 'discursiva' : 'discursivas'} a revisar` : ''].filter(Boolean).join(' · ')}</span>
                    </div>
                    <Tag tone={st.tone}>{st.label}</Tag>
                    <span className="ac-row__score">{row.score != null ? `${row.status === 'graded' ? 'Nota' : 'Sugerida'} ${scoreLabel(row.score)}/10` : '—'}</span>
                    <div className="ac-row__action">
                      {row.submission_id ? (
                        <button type="button" className="btn btn--ghost" onClick={() => editor.open({ id: row.submission_id, assessment_id: id, student_name: row.student_name, score: row.score })}>
                          {readOnly || row.status === 'graded' ? 'Ver' : 'Abrir'}
                        </button>
                      ) : <span className="ac-row__none" aria-hidden="true" />}
                    </div>
                  </li>
                )
              })}
            </ul>
          </section>
        )
      )}

      {tab === 'discursivas' && (
        hasOpen
          ? <OpenGradingPanel assessmentId={id} classId={classId} onChanged={() => load()} />
          : (
            <div className="pl-empty">
              <div className="pl-empty__text">
                <h2 className="pl-empty__title">Esta avaliação não tem questão discursiva</h2>
                <p className="pl-empty__desc">As objetivas são corrigidas pelo gabarito, sem IA, assim que a prova chega.</p>
              </div>
            </div>
          )
      )}

      {tab === 'folhas' && !readOnly && (
        problems.length === 0 ? (
          <div className="pl-empty">
            <div className="pl-empty__text">
              <h2 className="pl-empty__title">Nenhuma folha com problema</h2>
              <p className="pl-empty__desc">Folha sem QR legível, bolha em dúvida ou letra difícil de ler aparece aqui para você resolver.</p>
            </div>
          </div>
        ) : (
          <section className="pe-card co-pages" aria-label="Folhas com problema">
            <ul className="scan-pages">
              {problems.map((page) => {
                const canReprocess = ['failed', 'needs_review'].includes(page.status) && page.has_image
                return (
                  <li key={page.id} className="scan-pages__item">
                    <div className="scan-pages__body">
                      <strong>{page.student_name || 'Aluno não identificado'}{page.disc_page ? ' · respostas discursivas' : ''}</strong>
                      <span className="module-list__meta">{page.file_name}{page.page_number > 1 ? ` · pág. ${page.page_number}` : ''}</span>
                      {reasonText(page) && <span className="scan-pages__reason">{reasonText(page)}</span>}
                    </div>
                    <span className={`scan-status scan-status--${statusTone[page.status]}`}>{statusLabel[page.status] ?? page.status}</span>
                    <div className="scan-pages__actions">
                      {page.status === 'needs_review' && (
                        <button className="btn btn--primary" type="button" onClick={() => setReviewing(page)}>Revisar</button>
                      )}
                      {canReprocess && (
                        <button className="btn btn--ghost" type="button" disabled={busyPage === page.id} onClick={() => act(page, scans.reprocess)}>Ler de novo</button>
                      )}
                      {!['processing', 'queued'].includes(page.status) && (
                        <button className="btn btn--ghost" type="button" disabled={busyPage === page.id} onClick={() => act(page, scans.discard, 'Página descartada.')}>Descartar</button>
                      )}
                    </div>
                  </li>
                )
              })}
            </ul>
          </section>
        )
      )}

      {editor.modalProps && <CorrectionModal {...editor.modalProps} />}
      {reviewing && (
        <ReviewModal
          page={reviewing}
          items={items}
          onClose={() => setReviewing(null)}
          onSaved={async (page) => {
            setReviewing(null)
            await load()
            setFeedback({ tone: 'success', text: page.status === 'committed' ? `Página de ${page.student_name} lançada.` : 'Revisão salva.' })
          }}
        />
      )}
    </div>
  )
}
