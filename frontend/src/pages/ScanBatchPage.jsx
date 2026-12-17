import { useCallback, useEffect, useMemo, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'

import * as assessmentsApi from '../api/assessments.js'
import * as scans from '../api/scans.js'
import ScanSheetsModal from '../components/ScanSheetsModal.jsx'
import { PanelLoading } from '../components/PanelState.jsx'
import { Banner, Modal, Spinner } from '../components/ui.jsx'
import { useRole } from '../hooks/useRole.jsx'
import { batchSummary, gradeOptions, gradeStateLabel, isWorking, optionLabel, pointsLabel, reasonText, reviewOrder, sheetQuestionLabel, stateLabel, statusLabel, statusTone } from '../lib/scanSheets.js'
import '../components/ScanSheets.css'
import './ModulePages.css'
import './PlanEditorPage.css'
import './PlansListPage.css'
import './CorrectionsPage.css'

const POLL_MS = 3000

/** Lote de folhas com QR: páginas, motivos e revisão (SPEC-021 SC-21 a SC-24). */
export default function ScanBatchPage() {
  const { id } = useParams()
  const navigate = useNavigate()
  const { href } = useRole()
  const [batch, setBatch] = useState(null)
  const [assessment, setAssessment] = useState(null)
  const [error, setError] = useState(null)
  const [feedback, setFeedback] = useState(null)
  const [reviewing, setReviewing] = useState(null)
  const [busyPage, setBusyPage] = useState('')
  const [sendMore, setSendMore] = useState(false)

  const load = useCallback(async (signal) => {
    try {
      const next = await scans.getBatch(id, signal)
      setBatch(next)
      setError(null)
      return next
    } catch (err) {
      if (err?.name !== 'AbortError') setError(err)
      return null
    }
  }, [id])

  useEffect(() => {
    const ctrl = new AbortController()
    setBatch(null)
    load(ctrl.signal).then((b) => {
      if (b) assessmentsApi.get(b.assessment_id, ctrl.signal).then(setAssessment).catch(() => {})
    })
    return () => ctrl.abort()
  }, [load])

  const working = isWorking(batch)
  useEffect(() => {
    if (!working) return undefined
    const timer = setInterval(() => { load() }, POLL_MS)
    return () => clearInterval(timer)
  }, [working, load])

  const act = async (page, fn, done) => {
    setBusyPage(page.id)
    setFeedback(null)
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

  const choicesOf = useMemo(() => {
    const out = {}
    for (const [i, item] of (assessment?.items ?? []).entries()) out[i] = item
    return out
  }, [assessment])

  if (error && !batch) {
    return (
      <div className="pe co">
        <div className="pe-fail">
          <h1 className="pe-fail__title">Não foi possível abrir o lote de folhas</h1>
          <p className="pe-fail__text">{error.userMessage || 'Ele pode ter sido removido ou o link está incompleto.'}</p>
          <div className="pe-head__actions">
            <Link className="pe-btn pe-btn--secondary" to={href('/correcoes')}>Voltar às correções</Link>
            <button type="button" className="pe-btn pe-btn--primary" onClick={() => load()}>Tentar de novo</button>
          </div>
        </div>
      </div>
    )
  }
  if (!batch) {
    return (
      <div className="pe co">
        <p role="status" className="pe-loading"><Spinner /> Carregando as folhas…</p>
      </div>
    )
  }

  return (
    <div className="pe co">
      <nav aria-label="Caminho" className="pe-crumbs">
        <Link to={href('/correcoes')}>Correções</Link> /{' '}
        <span className="pe-crumbs__here">Folhas lidas</span>
      </nav>
      <header className="pe-head">
        <div className="pe-head__main">
          <h1 className="co-title">Folhas lidas{assessment ? ` · ${assessment.title}` : ''}</h1>
          <div className="pe-head__meta"><span>{batchSummary(batch)}</span></div>
        </div>
        <div className="pe-head__actions">
          <button className="pe-btn pe-btn--secondary" type="button" onClick={() => setSendMore(true)}>Enviar mais folhas</button>
        </div>
      </header>
      {working && <Banner tone="info">Lendo as folhas. A lista se atualiza sozinha.</Banner>}
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}
      {batch.pages.length === 0 && (
        <div className="pl-empty">
          <div className="pl-empty__text">
            <h2 className="pl-empty__title">Nenhuma página neste lote</h2>
            <p className="pl-empty__desc">Envie as fotos ou o PDF das folhas de resposta para começar a leitura.</p>
          </div>
        </div>
      )}
      {batch.pages.length > 0 && (
        <section className="pe-card co-pages" aria-label="Páginas do lote">
          <ul className="scan-pages">
            {batch.pages.map((page) => {
              const read = page.answers.length
              const pending = page.pending
              const canReprocess = ['failed', 'needs_review'].includes(page.status) && page.has_image
              const canDiscard = !['committed', 'processing', 'discarded'].includes(page.status)
              return (
                <li key={page.id} className="scan-pages__item">
                  <div className="scan-pages__body">
                    <strong>{page.student_name || 'Aluno não identificado'}</strong>
                    <span className="module-list__meta">
                      {page.file_name}{page.page_number > 1 ? ` · pág. ${page.page_number}` : ''}
                      {read > 0 && ` · ${read - pending} de ${read} ${read === 1 ? 'questão lida' : 'questões lidas'}`}
                    </span>
                    {reasonText(page) && page.status !== 'committed' && <span className="scan-pages__reason">{reasonText(page)}</span>}
                  </div>
                  <span className={`scan-status scan-status--${statusTone[page.status]}`}>{statusLabel[page.status] ?? page.status}</span>
                  <div className="scan-pages__actions">
                    {page.status === 'needs_review' && (
                      <button className="btn btn--primary" type="button" onClick={() => setReviewing(page)}>Revisar</button>
                    )}
                    {page.status === 'committed' && (
                      <button className="btn btn--ghost" type="button" onClick={() => navigate(href(`/correcoes?avaliacao=${encodeURIComponent(page.assessment_id)}`))}>Ver correção</button>
                    )}
                    {canReprocess && (
                      <button className="btn btn--ghost" type="button" disabled={busyPage === page.id} onClick={() => act(page, scans.reprocess)}>Ler de novo</button>
                    )}
                    {canDiscard && (
                      <button className="btn btn--ghost" type="button" disabled={busyPage === page.id} onClick={() => act(page, scans.discard, 'Página descartada.')}>Descartar</button>
                    )}
                  </div>
                </li>
              )
            })}
          </ul>
        </section>
      )}
      {reviewing && (
        <ReviewModal
          page={reviewing}
          items={choicesOf}
          onClose={() => setReviewing(null)}
          onSaved={async (page) => {
            setReviewing(null)
            await load()
            setFeedback({ tone: 'success', text: page.status === 'committed' ? `Nota de ${page.student_name} lançada.` : 'Revisão salva.' })
          }}
        />
      )}
      {sendMore && (
        <ScanSheetsModal
          assessments={assessment ? [assessment] : []}
          initialAssessmentId={batch.assessment_id}
          onClose={() => setSendMore(false)}
          onDone={(batchId) => { setSendMore(false); navigate(href(`/correcoes/lotes/${batchId}`)) }}
        />
      )}
    </div>
  )
}

/** Revisão de uma página: folha à esquerda, questões à direita (SC-21). */
export function ReviewModal({ page, items, onClose, onSaved }) {
  const [image, setImage] = useState(null)
  const [imageError, setImageError] = useState(false)
  const [zoom, setZoom] = useState(false)
  const [decisions, setDecisions] = useState(() => Object.fromEntries(
    page.answers.filter((a) => a.resolved || a.written).map((a) => [a.item_index, a.written ? (a.text ?? '') : a.grade_row ? a.points : a.choice]),
  ))
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)

  useEffect(() => {
    const ctrl = new AbortController()
    scans.pageImageURL(page.id, ctrl.signal).then(setImage).catch((err) => { if (err?.name !== 'AbortError') setImageError(true) })
    return () => ctrl.abort()
  }, [page.id])

  const ordered = reviewOrder(page.answers)
  const missing = ordered.filter((a) => !(a.item_index in decisions)).length

  const save = async () => {
    setBusy(true)
    setError(null)
    try {
      const answers = page.answers
        .filter((a) => a.item_index in decisions && (decisions[a.item_index] !== (a.written ? a.text : a.grade_row ? a.points : a.choice) || !a.resolved))
        .map((a) => {
          if (a.written) return { item_index: a.item_index, text: decisions[a.item_index] ?? '' }
          if (a.grade_row) return { item_index: a.item_index, points: decisions[a.item_index] }
          return { item_index: a.item_index, choice: decisions[a.item_index] }
        })
      onSaved(await scans.review(page.id, answers))
    } catch (err) {
      setError(err.userMessage || err.message)
      setBusy(false)
    }
  }

  return (
    <Modal
      wide
      title={`${page.disc_page ? 'Revisar respostas discursivas' : 'Revisar folha'} · ${page.student_name || 'aluno'}`}
      onClose={() => !busy && onClose()}
      footer={(
        <>
          <button className="btn btn--ghost" type="button" disabled={busy} onClick={onClose}>Cancelar</button>
          <button className="btn btn--primary" type="button" disabled={busy || missing > 0} onClick={save}>
            {busy ? <Spinner /> : null} {missing > 0 ? `Falta${missing === 1 ? '' : 'm'} ${missing}` : 'Confirmar e lançar nota'}
          </button>
        </>
      )}
    >
      <div className="scan-review">
        <div className={`scan-review__sheet${zoom ? ' is-zoomed' : ''}`}>
          {image && (
            <button type="button" className="scan-review__zoom" onClick={() => setZoom((z) => !z)} aria-pressed={zoom} title={zoom ? 'Reduzir' : 'Ampliar para conferir as bolhas'}>
              <img src={image} alt={`${page.disc_page ? "Respostas discursivas" : "Folha de respostas"} de ${page.student_name}`} />
            </button>
          )}
          {!image && !imageError && <PanelLoading rows={3} />}
          {imageError && <p className="module-list__meta">Imagem indisponível.</p>}
        </div>
        <div className="scan-review__items">
          {error && <p className="scan-sheets__warn" role="alert">{error}</p>}
          {page.reason === 'blurry' && <p className="scan-sheets__warn">Foto tremida: confira as questões com a imagem antes de lançar.</p>}
          <ol className="scan-review__list">
            {ordered.map((a) => {
              // Resposta escrita na página de discursivas (PRD
              // correcao-unificada, RN-U06): confira a leitura com a foto e
              // corrija o texto; vazio = em branco.
              if (a.written) {
                const pending = !a.resolved
                const fieldId = `written-${page.id}-${a.item_index}`
                return (
                  <li key={a.item_index} className={`scan-review__row scan-review__row--written${pending ? ' is-pending' : ''}`}>
                    <div className="scan-review__label">
                      <label htmlFor={fieldId}><strong>{sheetQuestionLabel(a)} · resposta escrita</strong></label>
                      <span className="module-list__meta">{pending ? 'Letra difícil de ler: confira com a foto e digite a resposta' : 'Lida pela IA: confira com a foto'}</span>
                      {items[a.item_index]?.prompt && <span className="scan-review__prompt">{items[a.item_index].prompt}</span>}
                    </div>
                    <textarea
                      id={fieldId}
                      className="scan-review__text"
                      rows={3}
                      value={decisions[a.item_index] ?? ''}
                      placeholder="Em branco"
                      onChange={(e) => setDecisions((d) => ({ ...d, [a.item_index]: e.target.value }))}
                    />
                  </li>
                )
              }
              if (a.grade_row) {
                const chosen = decisions[a.item_index]
                const pending = !a.resolved
                return (
                  <li key={a.item_index} className={`scan-review__row scan-review__row--grade${pending ? ' is-pending' : ''}`}>
                    <div className="scan-review__label">
                      <strong>{sheetQuestionLabel(a)} · nota do professor</strong>
                      <span className="module-list__meta">
                        {pending ? gradeStateLabel[a.state] ?? a.state : `Lida: ${pointsLabel(a.points)}`} · máximo {pointsLabel(a.max)}
                      </span>
                      {items[a.item_index]?.prompt && <span className="scan-review__prompt">{items[a.item_index].prompt}</span>}
                    </div>
                    <div className="scan-review__options scan-review__options--grade" role="radiogroup" aria-label={`Nota: ${sheetQuestionLabel(a)}`}>
                      {gradeOptions(a.max).map((v) => (
                        <button
                          key={v}
                          type="button"
                          role="radio"
                          aria-checked={chosen === v}
                          className={`scan-opt scan-opt--grade${chosen === v ? ' is-on' : ''}`}
                          onClick={() => setDecisions((d) => ({ ...d, [a.item_index]: v }))}
                        >
                          {pointsLabel(v)}
                        </button>
                      ))}
                    </div>
                  </li>
                )
              }
              const options = a.fills.length
              const chosen = decisions[a.item_index]
              const pending = !a.resolved
              return (
                <li key={a.item_index} className={`scan-review__row${pending ? ' is-pending' : ''}`}>
                  <div className="scan-review__label">
                    <strong>{sheetQuestionLabel(a)}</strong>
                    <span className="module-list__meta">{pending ? stateLabel[a.state] : `Lida: ${optionLabel(a.type, a.choice)}`}</span>
                    {items[a.item_index]?.prompt && <span className="scan-review__prompt">{items[a.item_index].prompt}</span>}
                  </div>
                  <div className="scan-review__options" role="radiogroup" aria-label={`Resposta: ${sheetQuestionLabel(a)}`}>
                    {Array.from({ length: options }, (_, i) => (
                      <button
                        key={i}
                        type="button"
                        role="radio"
                        aria-checked={chosen === i}
                        className={`scan-opt${chosen === i ? ' is-on' : ''}`}
                        title={`Preenchimento medido: ${Math.round((a.fills[i] ?? 0) * 100)}%`}
                        onClick={() => setDecisions((d) => ({ ...d, [a.item_index]: i }))}
                      >
                        {optionLabel(a.type, i)}
                        <span className="scan-opt__fill" style={{ height: `${Math.round(Math.min(1, a.fills[i] ?? 0) * 100)}%` }} aria-hidden="true" />
                      </button>
                    ))}
                    <button
                      type="button"
                      role="radio"
                      aria-checked={chosen === null}
                      className={`scan-opt scan-opt--blank${chosen === null ? ' is-on' : ''}`}
                      onClick={() => setDecisions((d) => ({ ...d, [a.item_index]: null }))}
                    >
                      Em branco
                    </button>
                  </div>
                </li>
              )
            })}
          </ol>
        </div>
      </div>
    </Modal>
  )
}
