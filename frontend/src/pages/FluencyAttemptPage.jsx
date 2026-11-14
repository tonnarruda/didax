import { useEffect, useRef, useState } from 'react'
import { Link, Navigate, useParams } from 'react-router-dom'

import * as fluency from '../api/fluency.js'
import { IconChevronLeft } from '../components/icons/Icons.jsx'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Chip, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import './ModulePages.css'
import { scoreLabel } from '../lib/format.js'

export default function FluencyAttemptPage() {
  const { id: taskId, attemptId } = useParams()
  const { href, isStudent } = useRole()
  const [audioSrc, setAudioSrc] = useState(null)
  const [audioBusy, setAudioBusy] = useState(false)
  const [audioError, setAudioError] = useState(null)
  const audioSrcRef = useRef(null)

  const { data: task, error: taskError, loading: taskLoading, reload: reloadTask } = useAsync(
    (signal) => fluency.getTask(taskId, signal),
    { deps: [taskId] },
  )
  const { data: attempt, error: attemptError, loading: attemptLoading, reload: reloadAttempt } = useAsync(
    (signal) => fluency.getAttempt(attemptId, signal),
    { deps: [attemptId] },
  )

  useEffect(() => () => {
    if (audioSrcRef.current) {
      URL.revokeObjectURL(audioSrcRef.current)
      audioSrcRef.current = null
    }
  }, [])

  useEffect(() => {
    if (!attempt?.id || !attempt.has_audio) {
      if (audioSrcRef.current) {
        URL.revokeObjectURL(audioSrcRef.current)
        audioSrcRef.current = null
      }
      setAudioSrc(null)
      setAudioError(null)
      return undefined
    }
    const controller = new AbortController()
    setAudioBusy(true)
    setAudioError(null)
    setAudioSrc(null)
    fluency.fetchAudioObjectURL(attempt.id, controller.signal)
      .then((url) => {
        if (audioSrcRef.current) URL.revokeObjectURL(audioSrcRef.current)
        audioSrcRef.current = url
        setAudioSrc(url)
      })
      .catch((err) => {
        if (err?.name === 'AbortError') return
        setAudioError(err.userMessage || err.message || 'Não foi possível carregar o áudio.')
      })
      .finally(() => setAudioBusy(false))
    return () => controller.abort()
  }, [attempt])

  if (isStudent) {
    return <Navigate to={href(`/fluencia/${taskId}`)} replace />
  }

  const loading = taskLoading || attemptLoading
  const error = taskError || attemptError

  if (loading) {
    return (
      <section className="card module-card">
        <PanelLoading rows={6} />
      </section>
    )
  }
  if (error || !task || !attempt) {
    return (
      <section className="card module-card">
        <PanelError error={error} onRetry={() => { reloadTask(); reloadAttempt() }} />
      </section>
    )
  }

  const referenceText = task.modality === 'dictation'
    ? (task.words || []).join(' · ')
    : (task.passage || '')

  return (
    <div className="module-page">
      <header className="page-head">
        <div className="module-actions">
          <Link className="class-detail__back" to={href(`/fluencia/${taskId}`)} aria-label="Voltar">
            <IconChevronLeft />
          </Link>
          <div>
            <h1 className="page-head__title">{attempt.student_name || attempt.student_id}</h1>
            <p className="page-head__subtitle">{task.title}</p>
          </div>
        </div>
        <Chip tone="teal">Enviou</Chip>
      </header>

      {audioError && (
        <Banner tone="error" onClose={() => setAudioError(null)}>
          {audioError}
        </Banner>
      )}

      <section className="card module-card module-form">
        <h2 className="module-section-title">Texto lido</h2>
        {task.modality === 'dictation' ? (
          <ul className="module-list">
            {(task.words || []).map((word) => (
              <li className="module-list__item" key={word}>
                <strong>{word}</strong>
              </li>
            ))}
          </ul>
        ) : (
          <p style={{ whiteSpace: 'pre-wrap', fontSize: '1.1rem', lineHeight: 1.6, margin: 0 }}>
            {referenceText}
          </p>
        )}
      </section>

      <section className="card module-card module-form">
        <h2 className="module-section-title">Áudio do aluno</h2>
        {audioBusy && (
          <p className="module-list__meta"><Spinner /> Carregando áudio…</p>
        )}
        {!audioBusy && audioSrc && (
          <audio controls preload="metadata" src={audioSrc} style={{ width: '100%', maxWidth: 560 }}>
            Seu navegador não reproduz áudio.
          </audio>
        )}
        {!audioBusy && attempt.has_audio && !audioSrc && !audioError && (
          <p className="module-list__meta">Não foi possível reproduzir o áudio.</p>
        )}
        {!attempt.has_audio && (
          <p className="module-list__meta">Este envio não tem áudio gravado.</p>
        )}
      </section>

      <section className="card module-card module-form">
        <h2 className="module-section-title">Resultado</h2>
        <p>
          <strong>Nível:</strong> {attempt.level_label} · <strong>Nota:</strong>{' '}
          {scoreLabel(attempt.score)}
        </p>
        {attempt.feedback && <p className="module-list__meta">{attempt.feedback}</p>}
        {attempt.errors?.length > 0 && (
          <p className="module-list__meta">Revisar: {attempt.errors.join(', ')}</p>
        )}
      </section>
    </div>
  )
}
