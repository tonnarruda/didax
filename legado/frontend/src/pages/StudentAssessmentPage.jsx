import { useEffect, useMemo, useState } from 'react'
import { Link, useParams } from 'react-router-dom'

import * as assessments from '../api/assessments.js'
import * as corrections from '../api/corrections.js'
import QuestionCard from '../components/QuestionCard.jsx'
import { IconChevronLeft } from '../components/icons/Icons.jsx'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Spinner, StatusBadge } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import './ModulePages.css'
import { scoreLabel } from '../lib/format.js'
import { studentOrder } from '../lib/questionLabels.js'

/** Prova do aluno: responde questões sem gabarito e envia uma única vez. */
export default function StudentAssessmentPage() {
  const { id } = useParams()
  const { href } = useRole()
  const [answers, setAnswers] = useState({})
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)
  const [submission, setSubmission] = useState(null)

  const exam = useAsync((signal) => assessments.get(id, signal), { deps: [id] })
  const existing = useAsync(
    (signal) => corrections.list({ assessment_id: id }, signal),
    { deps: [id] },
  )

  useEffect(() => {
    const item = existing.data?.items?.[0]
    if (!item) return
    setSubmission(item)
    const next = {}
    for (const answer of item.answers ?? []) {
      next[answer.ItemIndex ?? answer.item_index] = answer.Text ?? answer.text ?? ''
    }
    setAnswers(next)
  }, [existing.data])

  const locked = Boolean(submission)
  const items = exam.data?.items ?? []
  // Prova embaralhada: a API manda a ordem deste aluno (item_order). A
  // resposta continua gravada pelo índice original da questão.
  const ordered = studentOrder(items, exam.data?.item_order)

  const canSubmit = useMemo(() => {
    if (locked || items.length === 0) return false
    return items.every((_, index) => String(answers[index] ?? '').trim() !== '')
  }, [answers, items, locked])

  const submit = async () => {
    if (!canSubmit || !exam.data) return
    setBusy(true)
    setFeedback(null)
    try {
      const payload = {
        assessment_id: exam.data.id,
        // O backend escolhe a turma do aluno entre as da prova. Mandar a
        // primeira da lista barrava quem estava em outra turma (A2).
        class_id: '',
        answers: items.map((_, index) => ({
          item_index: index,
          text: String(answers[index] ?? '').trim(),
        })),
      }
      const created = await corrections.create(payload)
      setSubmission(created)
      setFeedback({ tone: 'success', text: 'Prova enviada. Aguarde a correção do professor.' })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  if (exam.loading || existing.loading) {
    return <section className="card module-card"><PanelLoading rows={6} label="Carregando prova" /></section>
  }
  if (exam.error || !exam.data) {
    return <section className="card module-card"><PanelError error={exam.error} onRetry={exam.reload} /></section>
  }

  const graded = submission?.status === 'graded'

  return (
    <div className="module-page">
      <header className="page-head">
        <div className="module-actions">
          <Link className="class-detail__back" to={href('/avaliacoes')} aria-label="Voltar"><IconChevronLeft /></Link>
          <div>
            <h1 className="page-head__title">{exam.data.title}</h1>
            <p className="page-head__subtitle">
              {[exam.data.subject, exam.data.grade].filter(Boolean).join(' · ')}
              {submission ? (
                <>
                  {' · '}
                  <StatusBadge status={submission.status} />
                </>
              ) : (
                ' · Responda e envie'
              )}
            </p>
          </div>
        </div>
        {!locked && (
          <button className="btn btn--primary" type="button" disabled={busy || !canSubmit} onClick={submit}>
            {busy ? <Spinner /> : null} Enviar prova
          </button>
        )}
      </header>

      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}

      {graded && (
        <section className="card module-card">
          <h2 className="module-section-title">Resultado</h2>
          <p className="module-list__meta">
            Nota: <strong>{scoreLabel(submission.score)}</strong>
          </p>
          {submission.feedback ? <p>{submission.feedback}</p> : null}
        </section>
      )}

      {locked && !graded && (
        <Banner tone="info">Prova enviada. O professor ainda não corrigiu.</Banner>
      )}

      <section className="card module-card">
        <div className="qcard-list">
          {ordered.map(({ item, index, number }) => (
            <QuestionCard
              key={index}
              question={{ ...item, answer: '' }}
              index={index}
              number={number}
              mode="take"
              value={answers[index] ?? ''}
              disabled={locked || busy}
              onAnswerChange={(value) => setAnswers((current) => ({ ...current, [index]: value }))}
            />
          ))}
        </div>
      </section>
    </div>
  )
}
