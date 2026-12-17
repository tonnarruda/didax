import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { Navigate, useSearchParams } from 'react-router-dom'

import * as assessmentsApi from '../api/assessments.js'
import { ErrorCode } from '../api/client.js'
import AICost from '../components/AICost.jsx'
import { Banner, Modal, Spinner } from '../components/ui.jsx'
import { Tabs } from '../components/Tabs.jsx'
import { useAIBlocked, useCreditCheck } from '../hooks/useAICredits.jsx'
import { useRole } from '../hooks/useRole.jsx'
import { pointsLabel } from '../lib/itemScores.js'
import {
  aiButton, concludePayload, estimateText, jobText, originLabel, questionStatus, quickPoints,
  rowAccepted, rowComment, rowPoints, rowsOf, runSummary, shortcut,
} from '../lib/openGrading.js'
import './ModulePages.css'
import './PlanEditorPage.css'
import './CorrectionsPage.css'
import './OpenGradingPage.css'

const JOB_POLL_MS = 10000

/**
 * Corrigir por questão (PRD correcao-discursiva-por-questao, P3): a IA
 * corrige cada discursiva para a turma inteira, respostas iguais viram um
 * grupo e o professor revisa por grupo. A coordenação vê o mesmo resumo, sem
 * editar (pendência 18.4).
 */
/**
 * A rota antiga (/correcoes/por-questao) leva à tela única de correção, na
 * aba Discursivas (PRD correcao-unificada).
 */
export default function OpenGradingPage() {
  const { href } = useRole()
  const [params] = useSearchParams()
  const id = params.get('avaliacao') ?? ''
  const turma = params.get('turma') ?? ''
  if (!id) return <Navigate to={href('/correcoes')} replace />
  return <Navigate to={href(`/correcoes/${encodeURIComponent(id)}?turma=${encodeURIComponent(turma)}&aba=discursivas`)} replace />
}

/**
 * Discursivas da turma por questão: o custo, a correção com IA e a revisão por
 * grupo. Fica na aba Discursivas da tela única de correção.
 */
export function OpenGradingPanel({ assessmentId, classId, onChanged }) {
  const { readOnly } = useRole()
  const aiBlocked = useAIBlocked()
  const checkCredits = useCreditCheck()
  const [view, setView] = useState(null)
  const [error, setError] = useState(null)
  const [feedback, setFeedback] = useState(null)
  const [running, setRunning] = useState('')
  const [active, setActive] = useState(null)
  const [edits, setEdits] = useState({})
  const [split, setSplit] = useState({})
  const [confirm, setConfirm] = useState(null)
  const [saving, setSaving] = useState(false)

  const load = useCallback(async (signal) => {
    if (!assessmentId || !classId) return null
    try {
      const next = await assessmentsApi.openAnswers(assessmentId, classId, signal)
      setView(next)
      setError(null)
      return next
    } catch (err) {
      if (err?.name !== 'AbortError') setError(err)
      return null
    }
  }, [assessmentId, classId])

  useEffect(() => {
    const ctrl = new AbortController()
    setView(null)
    setEdits({})
    setSplit({})
    load(ctrl.signal)
    return () => ctrl.abort()
  }, [load])

  // Correção em segundo plano: a tela confere sozinha enquanto a fila trabalha.
  const jobRunning = view?.job?.status === 'running'
  useEffect(() => {
    if (!jobRunning) return undefined
    const timer = setInterval(() => { load() }, JOB_POLL_MS)
    return () => clearInterval(timer)
  }, [jobRunning, load])

  const questions = useMemo(() => view?.questions ?? [], [view])
  const current = questions.find((q) => q.item_index === active) ?? questions[0]
  useEffect(() => {
    if (questions.length && !questions.some((q) => q.item_index === active)) setActive(questions[0].item_index)
  }, [questions, active])

  const runAI = async (mode) => {
    if (!view) return
    const est = view.estimate
    if (est.credits > 0) {
      // Blocos por parte (servidor): a conta de créditos usa blocos × 10.
      const short = await checkCredits([{ feature: 'correcao_aberta_lote', units: est.blocks * 10 }])
      if (short) {
        setFeedback({ tone: 'error', text: short })
        return
      }
    }
    setRunning(mode)
    setFeedback(null)
    try {
      const out = await assessmentsApi.gradeOpenWithAI(assessmentId, { classId, mode })
      setEdits({})
      if (mode === 'background' && out.job) {
        setFeedback({ tone: 'info', text: `Enviado para a correção em segundo plano${out.from_cache ? ` (${out.from_cache} já aplicadas de correções anteriores)` : ''}. O resultado chega em alguns minutos e você recebe um aviso.` })
      } else {
        const warn = []
        for (const f of out.failures ?? []) warn.push(`A questão ${f.item_index + 1} não foi corrigida pela IA (${f.message}); o crédito dela voltou.`)
        if (out.manual) warn.push(`${out.manual} ${out.manual === 1 ? 'grupo ficou' : 'grupos ficaram'} sem nota da IA: dê a nota à mão.`)
        if (out.locked?.length) warn.push(`Período fechado: ${out.locked.join(', ')} não ${out.locked.length === 1 ? 'recebeu' : 'receberam'} sugestão.`)
        setFeedback({ tone: warn.length ? 'warning' : 'success', text: [runSummary(out), ...warn].join(' ') })
      }
      await load()
      onChanged?.()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setRunning('')
    }
  }

  const rows = useMemo(() => rowsOf(current, split), [current, split])

  const conclude = async (confirmGraded = false) => {
    if (!current) return
    const { grades, missing } = concludePayload(current, rows, edits)
    if (missing.length) {
      setFeedback({ tone: 'warning', text: `Falta a nota de ${missing.length} ${missing.length === 1 ? 'grupo' : 'grupos'} (entre 0 e ${pointsLabel(current.max)}).` })
      return
    }
    setSaving(true)
    setFeedback(null)
    try {
      const out = await assessmentsApi.concludeOpenQuestion(assessmentId, { classId, itemIndex: current.item_index, grades, confirmGraded })
      setConfirm(null)
      const parts = [`Questão ${current.item_index + 1} concluída para ${out.saved} ${out.saved === 1 ? 'aluno' : 'alunos'}.`]
      if (out.finalized) parts.push(`${out.finalized} ${out.finalized === 1 ? 'correção fechada' : 'correções fechadas'}: todas as discursivas revisadas.`)
      if (out.locked?.length) parts.push(`Período fechado: ${out.locked.join(', ')} ficou de fora.`)
      setFeedback({ tone: out.locked?.length ? 'warning' : 'success', text: parts.join(' ') })
      setEdits({})
      setSplit({})
      const next = await load()
      onChanged?.()
      const pending = next?.questions?.find((q) => !q.concluded && q.groups.length)
      if (pending) setActive(pending.item_index)
    } catch (err) {
      if (err?.code === ErrorCode.conflict && !confirmGraded) {
        setConfirm(err.userMessage || err.message)
      } else {
        setFeedback({ tone: 'error', text: err.userMessage || err.message })
      }
    } finally {
      setSaving(false)
    }
  }

  if (error && !view) {
    return (
      <Banner tone="error">
        {error.userMessage || 'Não foi possível carregar as discursivas.'}{' '}
        <button type="button" className="banner__inline" onClick={() => load()}>Tentar de novo</button>
      </Banner>
    )
  }
  if (!view) {
    return <p role="status" className="pe-loading"><Spinner /> Carregando as respostas…</p>
  }

  const canManage = view.can_manage && !readOnly
  const btn = aiButton(view.estimate)
  const job = jobText(view.job)

  return (
    <div className="og">
      {view.excluded > 0 && (
        <Banner tone="info">
          {view.excluded} {view.excluded === 1 ? 'prova tem' : 'provas têm'} a nota da discursiva pintada na folha antiga: {view.excluded === 1 ? 'ela não aparece' : 'elas não aparecem'} aqui. Abra o aluno na aba Alunos.
        </Banner>
      )}
      {job && <Banner tone={job.tone}>{job.text}</Banner>}
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}

      {questions.length === 0 && (
        <div className="pl-empty">
          <div className="pl-empty__text">
            <h2 className="pl-empty__title">Esta avaliação não tem questão discursiva</h2>
            <p className="pl-empty__desc">As objetivas são corrigidas pelo gabarito, sem IA, assim que a prova chega.</p>
          </div>
        </div>
      )}

      {questions.length > 0 && canManage && (
        <section className="pe-card og-cost" aria-label="Custo da correção com IA">
          <div className="og-cost__text">
            <strong>{estimateText(view.estimate)}</strong>
            <span className="module-list__meta">Respostas iguais vão uma vez só para a IA; as já corrigidas na escola não custam crédito. As notas da IA são sugestão: você revisa e conclui.</span>
          </div>
          <div className="og-cost__actions">
            <button type="button" className="pe-btn pe-btn--primary" disabled={btn.disabled || !!running || jobRunning || (aiBlocked && view.estimate.credits > 0)} onClick={() => runAI('now')}>
              {running === 'now' ? <><Spinner /> Corrigindo com IA…</> : btn.label}
            </button>
            {view.estimate.new > 0 && (
              <button type="button" className="pe-btn pe-btn--secondary" disabled={!!running || jobRunning || aiBlocked} onClick={() => runAI('background')}
                title="A correção vai para uma fila e o resultado chega em alguns minutos, com um aviso.">
                {running === 'background' ? <><Spinner /> Enviando…</> : 'Corrigir em segundo plano'}
              </button>
            )}
            {view.estimate.new > 0 && <AICost feature="correcao_aberta_lote" />}
          </div>
        </section>
      )}

      {questions.length > 0 && (
        <>
          <div className="pl-tabs-row">
            <Tabs
              tabs={questions.map((q) => ({ id: String(q.item_index), label: `Questão ${q.item_index + 1} · ${questionStatus(q)}` }))}
              active={String(current?.item_index)}
              onChange={(id) => { setActive(Number(id)); setEdits({}); setSplit({}) }}
              idPrefix="og"
              label="Questões discursivas"
              className="pe-tabs pl-tabs"
            />
          </div>
          {current && (
            <QuestionPanel
              key={current.item_index}
              question={current}
              rows={rows}
              edits={edits}
              canManage={canManage}
              saving={saving}
              onEdit={(id, patch) => setEdits((e) => ({ ...e, [id]: { ...e[id], ...patch } }))}
              onSplit={(key) => setSplit((s) => ({ ...s, [key]: !s[key] }))}
              split={split}
              onConclude={() => conclude(false)}
            />
          )}
        </>
      )}

      {confirm && (
        <Modal
          title="Mudar a nota de correção concluída?"
          onClose={() => !saving && setConfirm(null)}
          footer={(
            <>
              <button type="button" className="pe-btn pe-btn--secondary" onClick={() => setConfirm(null)} disabled={saving}>Voltar</button>
              <button type="button" className="pe-btn pe-btn--primary" onClick={() => conclude(true)} disabled={saving}>{saving ? <Spinner /> : 'Mudar a nota'}</button>
            </>
          )}
        >
          <p>{confirm}</p>
          <p className="module-list__meta">O aluno já pode ter visto a nota anterior.</p>
        </Modal>
      )}
    </div>
  )
}

/** Uma questão: enunciado, gabarito, grupos com a nota e o atalho de teclado. */
function QuestionPanel({ question, rows, edits, canManage, saving, onEdit, onSplit, split, onConclude }) {
  const [focus, setFocus] = useState(0)
  const listRef = useRef(null)
  const max = Number(question.max) || 1
  const { missing } = concludePayload(question, rows, edits)
  const done = rows.length - missing.length

  useEffect(() => {
    listRef.current?.querySelectorAll('.og-row')[focus]?.scrollIntoView?.({ block: 'nearest' })
  }, [focus])

  const onKey = (e) => {
    if (!canManage) return
    if (['INPUT', 'TEXTAREA', 'SELECT'].includes(e.target.tagName) && e.key !== 'Enter') return
    const action = shortcut(e.key)
    if (!action) return
    const row = rows[focus]
    e.preventDefault()
    if (action === 'down' || action === 'next') setFocus((f) => Math.min(rows.length - 1, f + 1))
    else if (action === 'up') setFocus((f) => Math.max(0, f - 1))
    else if (row && action === 'accept' && row.group.points !== null && row.group.points !== undefined) {
      onEdit(row.id, { points: String(row.group.points), comment: undefined })
      setFocus((f) => Math.min(rows.length - 1, f + 1))
    } else if (row) {
      const p = quickPoints(action, max)
      if (p !== null) onEdit(row.id, { points: String(p) })
    }
  }

  return (
    <section className="pe-card og-q" aria-label={`Questão ${question.item_index + 1}`}>
      <div className="og-q__head">
        <p className="og-q__prompt">{question.prompt}</p>
        <p className="og-q__key"><span>Gabarito</span> {question.answer || '—'} <span className="og-q__max">· vale {pointsLabel(max)} {max === 1 ? 'ponto' : 'pontos'}</span></p>
      </div>
      {canManage && rows.length > 0 && (
        <p className="og-keys" aria-label="Atalhos de teclado">
          Atalhos: <kbd>A</kbd> aceitar · <kbd>0</kbd> zero · <kbd>M</kbd> metade · <kbd>C</kbd> cheia · <kbd>Enter</kbd> próximo · <kbd>↑</kbd> <kbd>↓</kbd> navegar
        </p>
      )}
      {/* A lista recebe o foco para os atalhos; cada linha também é clicável. */}
      <ul className="og-rows" ref={listRef} tabIndex={canManage ? 0 : -1} onKeyDown={onKey} aria-label="Grupos de respostas">
        {rows.map((row, i) => (
          <GroupRow
            key={row.id}
            row={row}
            max={max}
            edits={edits}
            focused={i === focus}
            canManage={canManage}
            onFocus={() => setFocus(i)}
            onEdit={(patch) => onEdit(row.id, patch)}
            onSplit={() => onSplit(row.group.key)}
            isSplit={!!split[row.group.key]}
          />
        ))}
        {question.blank.length > 0 && (
          <li className="og-row og-row--blank">
            <span className="og-count">{question.blank.length}</span>
            <div className="og-row__body">
              <p className="og-row__text">Em branco: 0 ponto, sem IA</p>
              <p className="og-row__who">{question.blank.map((s) => s.student_name).join(', ')}</p>
            </div>
          </li>
        )}
      </ul>
      {canManage && rows.length > 0 && (
        <div className="og-foot">
          <span className="module-list__meta">{done} de {rows.length} {rows.length === 1 ? 'grupo' : 'grupos'} com nota</span>
          <button type="button" className="pe-btn pe-btn--primary" disabled={saving || missing.length > 0} onClick={onConclude}>
            {saving ? <Spinner /> : `Concluir a questão ${question.item_index + 1}`}
          </button>
        </div>
      )}
    </section>
  )
}

function GroupRow({ row, max, edits, focused, canManage, onFocus, onEdit, onSplit, isSplit }) {
  const [showWho, setShowWho] = useState(false)
  const g = row.group
  const value = rowPoints(row, edits)
  const comment = rowComment(row, edits)
  const accepted = rowAccepted(row, edits)
  const p = Number(String(value).replace(',', '.'))
  const below = value !== '' && Number.isFinite(p) && p < max
  const steps = []
  for (let v = 0; v <= max + 1e-9; v += 0.5) steps.push(Math.round(v * 10) / 10)
  const graded = row.students.some((s) => s.graded)
  const label = originLabel({ ...g, reviewed: g.reviewed })
  return (
    <li className={`og-row${focused ? ' is-focused' : ''}${g.reviewed ? ' is-reviewed' : ''}`} onClick={onFocus}>
      <span className="og-count" title={`${row.students.length} ${row.students.length === 1 ? 'aluno' : 'alunos'}`}>{row.students.length}</span>
      <div className="og-row__body">
        <p className="og-row__text">{g.text}</p>
        <div className="og-row__tags">
          {label && <span className={`og-tag${g.cache ? ' og-tag--cache' : ''}`}>{label}</span>}
          {g.reviewed && <span className="og-tag og-tag--ok">revisada</span>}
          {g.mixed && <span className="og-tag og-tag--warn">notas diferentes no grupo</span>}
          {graded && <span className="og-tag og-tag--warn">correção já concluída</span>}
          {row.students.length > 1 || isSplit ? (
            <button type="button" className="og-link" onClick={(e) => { e.stopPropagation(); setShowWho((v) => !v) }}>
              {showWho ? 'esconder alunos' : row.students.length === 1 ? row.students[0].student_name : `ver ${row.students.length} alunos`}
            </button>
          ) : (
            <span className="og-row__who-inline">{row.students[0]?.student_name}</span>
          )}
          {canManage && (g.students.length > 1) && (
            <button type="button" className="og-link" onClick={(e) => { e.stopPropagation(); onSplit() }}>
              {isSplit ? 'refazer o grupo' : 'desfazer o grupo'}
            </button>
          )}
        </div>
        {showWho && <p className="og-row__who">{row.students.map((s) => s.student_name).join(', ')}</p>}
        {canManage && below && (
          <textarea
            className="og-comment"
            rows={2}
            value={comment}
            placeholder="Comentário para o aluno (o que faltou)"
            onChange={(e) => onEdit({ comment: e.target.value })}
            onClick={(e) => e.stopPropagation()}
          />
        )}
        {!canManage && comment && <p className="og-row__comment">{comment}</p>}
      </div>
      <div className="og-points">
        {canManage ? (
          <>
            <div className="og-steps" role="group" aria-label="Pontos">
              {steps.map((v) => (
                <button key={v} type="button" className={`scan-opt scan-opt--grade${String(v) === String(value).replace(',', '.') ? ' is-on' : ''}`}
                  onClick={(e) => { e.stopPropagation(); onEdit({ points: String(v) }) }}>
                  {pointsLabel(v)}
                </button>
              ))}
            </div>
            <label className="og-free">
              <span className="sr-only">Pontos</span>
              <input inputMode="decimal" value={value} onChange={(e) => onEdit({ points: e.target.value })} onClick={(e) => e.stopPropagation()} aria-label={`Pontos de "${g.text.slice(0, 40)}"`} />
              <span>/ {pointsLabel(max)}</span>
            </label>
            {accepted && g.source === 'ai' && !g.reviewed && <span className="og-accept">aceita a nota da IA</span>}
          </>
        ) : (
          <strong className="og-points__ro">{g.points === null || g.points === undefined ? '—' : `${pointsLabel(g.points)} / ${pointsLabel(max)}`}</strong>
        )}
      </div>
    </li>
  )
}
