import { useEffect, useMemo, useRef, useState } from 'react'
import { Link, Navigate, useNavigate, useParams } from 'react-router-dom'

import * as fluency from '../api/fluency.js'
import { listClasses } from '../api/classes.js'
import { IconChevronLeft } from '../components/icons/Icons.jsx'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Chip, Field, Spinner, StatusBadge } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import './ModulePages.css'

const blank = {
  title: '',
  subject: 'Língua Portuguesa',
  grade: '9º ano',
  class_ids: [],
  modality: 'dictation',
  words: [],
  passage: '',
  max_seconds: 90,
}

export default function FluencyTaskPage() {
  const { id } = useParams()
  const isNew = id === 'novo'
  const navigate = useNavigate()
  const { readOnly, href, isStudent } = useRole()
  const [form, setForm] = useState(isNew ? blank : null)
  const [wordsText, setWordsText] = useState('')
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)
  const [recording, setRecording] = useState(false)
  const [audioBlob, setAudioBlob] = useState(null)
  const [result, setResult] = useState(null)
  const mediaRef = useRef(null)
  const chunksRef = useRef([])

  const { data, error, loading, reload } = useAsync(
    (signal) => (isNew ? Promise.resolve(null) : fluency.getTask(id, signal)),
    { deps: [id], immediate: !isNew },
  )
  const { data: classes } = useAsync((signal) => listClasses(signal))
  const { data: attemptsData, reload: reloadAttempts } = useAsync(
    (signal) => (!isNew && !isStudent ? fluency.listAttempts({ task_id: id }, signal) : Promise.resolve({ items: [] })),
    { deps: [id, isStudent], immediate: !isNew && !isStudent },
  )
  const { data: myAttempts, reload: reloadMine } = useAsync(
    (signal) => (!isNew && isStudent ? fluency.listAttempts({ task_id: id }, signal) : Promise.resolve({ items: [] })),
    { deps: [id, isStudent], immediate: !isNew && isStudent },
  )

  useEffect(() => {
    if (!data) return
    setForm(data)
    setWordsText((data.words || []).join('\n'))
  }, [data])

  useEffect(() => {
    const mine = myAttempts?.items?.[0]
    if (mine) setResult(mine)
  }, [myAttempts])

  useEffect(() => () => stopTracks(), [])

  const stopTracks = () => {
    mediaRef.current?.stream?.getTracks?.().forEach((t) => t.stop())
    mediaRef.current = null
  }

  const toggleClass = (classID) =>
    setForm((current) => ({
      ...current,
      class_ids: current.class_ids.includes(classID)
        ? current.class_ids.filter((value) => value !== classID)
        : [...current.class_ids, classID],
    }))

  const payload = () => ({
    title: form.title,
    subject: form.subject,
    grade: form.grade,
    class_ids: form.class_ids,
    modality: form.modality,
    words: wordsText
      .split(/[\n,;]+/)
      .map((w) => w.trim())
      .filter(Boolean),
    passage: form.passage,
    max_seconds: Number(form.max_seconds) || 90,
  })

  const save = async (event) => {
    event.preventDefault()
    if (readOnly || !isNew) return
    setBusy(true)
    try {
      const created = await fluency.createTask(payload())
      navigate(href(`/fluencia/${created.id}`), { replace: true })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const publish = async () => {
    setBusy(true)
    try {
      setForm(await fluency.publishTask(id))
      setFeedback({ tone: 'success', text: 'Tarefa publicada para os alunos.' })
      await reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const startRecording = async () => {
    setFeedback(null)
    try {
      const stream = await navigator.mediaDevices.getUserMedia({ audio: true })
      const recorder = new MediaRecorder(stream)
      chunksRef.current = []
      recorder.ondataavailable = (e) => {
        if (e.data.size > 0) chunksRef.current.push(e.data)
      }
      recorder.onstop = () => {
        const blob = new Blob(chunksRef.current, { type: recorder.mimeType || 'audio/webm' })
        setAudioBlob(blob)
        stopTracks()
      }
      mediaRef.current = recorder
      recorder.start()
      setRecording(true)
    } catch {
      setFeedback({ tone: 'error', text: 'Não foi possível acessar o microfone. Permita o uso do microfone e tente de novo.' })
    }
  }

  const stopRecording = () => {
    if (mediaRef.current && mediaRef.current.state !== 'inactive') {
      mediaRef.current.stop()
    }
    setRecording(false)
  }

  const submit = async () => {
    setBusy(true)
    setFeedback(null)
    try {
      // Sem turma: o backend escolhe a turma em comum com o aluno (BACKLOG P0-2).
      const classId = ''
      const attempt = await fluency.submitAttempt(id, {
        classId,
        audioBlob,
      })
      setResult(attempt)
      setFeedback({ tone: 'success', text: 'Leitura enviada e corrigida.' })
      await reloadMine()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const attempts = attemptsData?.items ?? []

  const roster = useMemo(() => {
    if (isStudent || isNew || !form) return []
    const classIDs = new Set(form.class_ids || [])
    const byStudent = new Map()
    for (const cls of classes?.items ?? []) {
      if (!classIDs.has(cls.id)) continue
      for (const student of cls.students ?? []) {
        if (!byStudent.has(student.id)) {
          byStudent.set(student.id, {
            studentId: student.id,
            studentName: student.name || student.id,
            className: cls.name,
            attempt: null,
          })
        }
      }
    }
    for (const attempt of attempts) {
      const row = byStudent.get(attempt.student_id)
      if (row) {
        row.attempt = attempt
      } else {
        byStudent.set(attempt.student_id, {
          studentId: attempt.student_id,
          studentName: attempt.student_name || attempt.student_id,
          className: '',
          attempt,
        })
      }
    }
    return [...byStudent.values()].sort((a, b) => {
      const doneA = a.attempt ? 0 : 1
      const doneB = b.attempt ? 0 : 1
      if (doneA !== doneB) return doneA - doneB
      return a.studentName.localeCompare(b.studentName, 'pt-BR')
    })
  }, [attempts, classes, form, isNew, isStudent])

  const doneCount = roster.filter((row) => row.attempt).length

  if (isNew && (isStudent || readOnly)) {
    return <Navigate to={href('/fluencia')} replace />
  }

  if (!isNew && loading) {
    return (
      <section className="card module-card">
        <PanelLoading rows={6} />
      </section>
    )
  }
  if (!isNew && (error || !form)) {
    return (
      <section className="card module-card">
        <PanelError error={error} onRetry={reload} />
      </section>
    )
  }

  return (
    <div className="module-page">
      <header className="page-head">
        <div className="module-actions">
          <Link className="class-detail__back" to={href('/fluencia')} aria-label="Voltar">
            <IconChevronLeft />
          </Link>
          <div>
            <h1 className="page-head__title">{isNew ? 'Nova tarefa de fluência' : form.title}</h1>
            <p className="page-head__subtitle">
              {isNew ? 'Ditado de palavras ou texto curto para leitura em voz alta.' : <StatusBadge status={form.status} />}
            </p>
          </div>
        </div>
        <div className="module-actions">
          {!readOnly && isNew && (
            <button className="btn btn--primary" type="submit" form="fluency-form" disabled={busy || !form.title.trim()}>
              {busy ? <Spinner /> : null} Criar
            </button>
          )}
          {!readOnly && !isNew && form.status === 'draft' && (
            <button className="btn btn--primary" type="button" disabled={busy} onClick={publish}>
              {busy ? <Spinner /> : null} Publicar
            </button>
          )}
        </div>
      </header>

      {feedback && (
        <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>
          {feedback.text}
        </Banner>
      )}

      {!isStudent && (
        <form id="fluency-form" className="module-form" onSubmit={save}>
          <section className="card module-card module-form module-form--columns">
            <Field label="Título" htmlFor="flu-title">
              <input
                id="flu-title"
                className="module-input"
                value={form.title}
                onChange={(e) => setForm((v) => ({ ...v, title: e.target.value }))}
                required
                readOnly={!isNew}
                disabled={!isNew}
              />
            </Field>
            <Field label="Modalidade" htmlFor="flu-modality">
              <select
                id="flu-modality"
                className="module-select"
                value={form.modality}
                onChange={(e) => setForm((v) => ({ ...v, modality: e.target.value }))}
                disabled={!isNew}
              >
                <option value="dictation">Ditado (palavras)</option>
                <option value="passage">Texto curto</option>
              </select>
            </Field>
            <Field label="Disciplina" htmlFor="flu-subject">
              <input
                id="flu-subject"
                className="module-input"
                value={form.subject}
                onChange={(e) => setForm((v) => ({ ...v, subject: e.target.value }))}
                readOnly={!isNew}
                disabled={!isNew}
              />
            </Field>
            <Field label="Série" htmlFor="flu-grade">
              <input
                id="flu-grade"
                className="module-input"
                value={form.grade}
                onChange={(e) => setForm((v) => ({ ...v, grade: e.target.value }))}
                readOnly={!isNew}
                disabled={!isNew}
              />
            </Field>
            <Field label="Turmas">
              <div className="module-actions">
                {(classes?.items ?? []).map((item) => (
                  <label className="module-check" key={item.id}>
                    <input
                      type="checkbox"
                      checked={form.class_ids.includes(item.id)}
                      onChange={() => toggleClass(item.id)}
                      disabled={!isNew}
                    />
                    {item.name}
                  </label>
                ))}
              </div>
            </Field>
          </section>
          <section className="card module-card module-form">
            {form.modality === 'dictation' ? (
              <Field label="Palavras" hint="Uma por linha (mín. 3)" htmlFor="flu-words">
                <textarea
                  id="flu-words"
                  className="module-textarea"
                  rows="8"
                  value={wordsText}
                  onChange={(e) => setWordsText(e.target.value)}
                  readOnly={!isNew}
                  disabled={!isNew}
                />
              </Field>
            ) : (
              <Field label="Texto" hint="Mínimo 10 palavras" htmlFor="flu-passage">
                <textarea
                  id="flu-passage"
                  className="module-textarea"
                  rows="10"
                  value={form.passage}
                  onChange={(e) => setForm((v) => ({ ...v, passage: e.target.value }))}
                  readOnly={!isNew}
                  disabled={!isNew}
                />
              </Field>
            )}
          </section>
        </form>
      )}

      {isStudent && (
        <section className="card module-card module-form">
          <h2 className="module-section-title">Leitura</h2>
          {form.modality === 'dictation' ? (
            <ul className="module-list">
              {(form.words || []).map((word) => (
                <li key={word} className="module-list__item">
                  <strong>{word}</strong>
                </li>
              ))}
            </ul>
          ) : (
            <p className="module-list__meta" style={{ whiteSpace: 'pre-wrap', fontSize: '1.1rem', lineHeight: 1.6 }}>
              {form.passage}
            </p>
          )}

          {!result && (
            <>
              <div className="module-actions" style={{ marginTop: 16 }}>
                {!recording ? (
                  <button className="btn btn--primary" type="button" onClick={startRecording} disabled={busy}>
                    Gravar leitura
                  </button>
                ) : (
                  <button className="btn btn--ghost" type="button" onClick={stopRecording}>
                    Parar gravação
                  </button>
                )}
                {audioBlob && <span className="module-list__meta">Áudio pronto ({Math.round(audioBlob.size / 1024)} KB)</span>}
              </div>
              <button
                className="btn btn--primary"
                type="button"
                disabled={busy || !audioBlob || recording}
                onClick={submit}
              >
                {busy ? <Spinner /> : null} Enviar leitura
              </button>
            </>
          )}

          {result && (
            <div className="module-form" style={{ marginTop: 16 }}>
              <p>
                <strong>Nível:</strong> {result.level_label} · <strong>Nota:</strong>{' '}
                {result.score != null ? Number(result.score).toFixed(1) : '—'}
              </p>
              <p className="module-list__meta">{result.feedback}</p>
              {result.errors?.length > 0 && (
                <p className="module-list__meta">Revisar: {result.errors.join(', ')}</p>
              )}
            </div>
          )}
        </section>
      )}

      {!isStudent && !isNew && (
        <section className="card module-card">
          <div className="module-actions" style={{ justifyContent: 'space-between', width: '100%' }}>
            <div>
              <h2 className="module-section-title">Alunos da tarefa</h2>
              <p className="module-list__meta">
                {roster.length === 0
                  ? 'Nenhum aluno nas turmas vinculadas.'
                  : `${doneCount} de ${roster.length} ${roster.length === 1 ? 'aluno enviou' : 'alunos enviaram'} a leitura.`}
              </p>
            </div>
            <button className="btn btn--ghost" type="button" onClick={reloadAttempts}>
              Atualizar
            </button>
          </div>
          {roster.length > 0 && (
            <ul className="module-list">
              {roster.map((row) => {
                const canOpen = Boolean(row.attempt)
                const open = () => {
                  if (!canOpen) return
                  navigate(href(`/fluencia/${id}/envios/${row.attempt.id}`))
                }
                return (
                  <li
                    key={row.studentId}
                    className={`module-list__item${canOpen ? ' module-list__item--clickable' : ''}`}
                    role={canOpen ? 'button' : undefined}
                    tabIndex={canOpen ? 0 : undefined}
                    onClick={canOpen ? open : undefined}
                    onKeyDown={canOpen ? (e) => {
                      if (e.key === 'Enter' || e.key === ' ') {
                        e.preventDefault()
                        open()
                      }
                    } : undefined}
                  >
                    <div className="module-list__body">
                      <span className="module-list__title">{row.studentName}</span>
                      <p className="module-list__meta">
                        {[row.className, row.attempt
                          ? `${row.attempt.level_label}${row.attempt.score != null ? ` · nota ${Number(row.attempt.score).toFixed(1)}` : ''}`
                          : 'Ainda não enviou']
                          .filter(Boolean)
                          .join(' • ')}
                      </p>
                    </div>
                    <Chip tone={row.attempt ? 'teal' : 'neutral'}>
                      {row.attempt ? 'Enviou' : 'Pendente'}
                    </Chip>
                  </li>
                )
              })}
            </ul>
          )}
        </section>
      )}
    </div>
  )
}
