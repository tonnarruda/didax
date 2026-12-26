import { useEffect, useMemo, useRef, useState } from 'react'
import { Link, useParams } from 'react-router-dom'

import * as fluency from '../api/fluency.js'
import { classRoster } from '../api/students.js'
import { Banner, Chip, Field, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { aiClassificationText, METRIC_HINT, needsReviewHighlight, nextTokenStatus, PROSODY_LEGEND, prosodyLabel, readingWords, TIER_LABEL, tierLabel, TOKEN_LEGEND, tokenChipText, tokenStatusLabel } from '../lib/fluency.js'
import './FluencyPages.css'
import './PlanEditorPage.css'

export default function FluencyReviewPage() {
  const { id } = useParams()
  const { href } = useRole()
  const review = useAsync((signal) => fluency.getReview(id, signal), { deps: [id] })
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)
  const [cursor, setCursor] = useState(0)
  const [quick, setQuick] = useState(false)
  const [studentName, setStudentName] = useState('')
  const audioRef = useRef(null)
  const data = review.data
  const tokens = useMemo(() => data?.current?.tokens || [], [data])
  const metrics = data?.current?.metrics
  const highlightAt = data?.low_confidence ?? 0.6
  const flagged = useMemo(() => tokens.filter((t) => needsReviewHighlight(t, highlightAt)), [tokens, highlightAt])
  const consolidated = data?.state === 'consolidated' || data?.state === 'audio_purged'
  const wordList = data?.assessment_type === 'words'
  const prosodyLevel = data?.current?.prosody?.suggested_level || data?.final_snapshot?.prosody?.suggested_level || 0

  useEffect(() => {
    if (!data?.class_id || !data?.student_ref) return undefined
    const controller = new AbortController()
    classRoster(data.class_id, controller.signal)
      .then((roster) => {
        const items = roster?.items || roster || []
        const found = items.find((s) => (s.id || s.student_id) === data.student_ref)
        setStudentName(found?.name || '')
      })
      .catch(() => {})
    return () => controller.abort()
  }, [data?.class_id, data?.student_ref])

  useEffect(() => {
    let url
    let cancelled = false
    fluency.audioBlob(id).then((blob) => {
      if (cancelled) return
      url = URL.createObjectURL(blob)
      if (audioRef.current) audioRef.current.src = url
    }).catch(() => {})
    return () => {
      cancelled = true
      if (url) URL.revokeObjectURL(url)
    }
  }, [id])

  useEffect(() => {
    function onKey(e) {
      if (e.code === 'Space') {
        e.preventDefault()
        const el = audioRef.current
        if (el && !el.paused) {
          el.pause()
        } else if (tokens[cursor]) {
          playToken(tokens[cursor])
        }
      }
      if (e.key === 'n') {
        const next = tokens.findIndex((t, i) => i > cursor && needsReviewHighlight(t, highlightAt))
        if (next >= 0) setCursor(next)
      }
      if (e.key === 't' && tokens[cursor]) cycle(cursor)
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  })

  async function save(nextTokens, prosodyOnly = false) {
    setBusy(true)
    setError(null)
    try {
      await fluency.patchReview(id, {
        tokens: nextTokens,
        prosody: data.current?.prosody?.suggested_level || 3,
        prosody_only: prosodyOnly,
      })
      review.reload()
    } catch (err) {
      setError(err.userMessage || err.message)
    } finally {
      setBusy(false)
    }
  }

  function cycle(index) {
    const next = tokens.map((t, i) => (i === index ? { ...t, status: nextTokenStatus(t.status) } : t))
    save(next)
  }

  function playToken(token) {
    const el = audioRef.current
    if (!el) return
    el.currentTime = (token.start_ms || 0) / 1000
    el.play()
    const stopAt = (token.end_ms || 0) / 1000
    const timer = setInterval(() => {
      if (el.currentTime >= stopAt) {
        el.pause()
        clearInterval(timer)
      }
    }, 50)
  }

  async function chooseTier(tier) {
    setBusy(true)
    setError(null)
    try {
      await fluency.patchReview(id, { tier })
      review.reload()
    } catch (err) {
      setError(err.userMessage || err.message)
    } finally {
      setBusy(false)
    }
  }

  async function finish() {
    setBusy(true)
    setError(null)
    try {
      await fluency.consolidate(id)
      review.reload()
    } catch (err) {
      setError(err.userMessage || err.message)
    } finally {
      setBusy(false)
    }
  }

  if (review.loading && !data) return <Spinner />
  if (review.error) return <Banner tone="error">{review.error.userMessage || 'Não foi possível abrir a revisão.'}</Banner>

  return (
    <div className="flu-teach">
      <Link to={href('/fluencia')}>← Fluência Leitora</Link>
      {data?.student_ref && data?.class_id && (
        <Link to={href(`/fluencia/alunos/${data.student_ref}?turma=${encodeURIComponent(data.class_id)}`)}>Ver ficha do aluno</Link>
      )}
      <header className="page-head">
        <div>
          <h1 className="page-head__title">{studentName || 'Revisão da leitura'}</h1>
          <p className="page-head__subtitle">
            {consolidated
              ? 'Leitura consolidada. A faixa abaixo já passou pela revisão.'
              : 'A IA analisou a leitura e sugeriu a faixa. Confira os trechos e consolide.'}
          </p>
        </div>
      </header>
      {error && <Banner tone="error">{error}</Banner>}
      <section className="card flu-teach__card">
        <p className="flu-teach__hint">Classificação</p>
        <p className="flu-teach__tier">{aiClassificationText(data)}</p>
        {!consolidated && (
          <Field
            label="Faixa final"
            htmlFor="flu-tier"
            hint="A sua decisão vale. A sugestão da IA continua registrada."
          >
            <select
              id="flu-tier"
              className="module-select"
              value={data?.current?.classification?.tier || data?.current?.classification?.suggested_tier || ''}
              disabled={busy}
              onChange={(e) => chooseTier(e.target.value)}
            >
              {Object.entries(TIER_LABEL).map(([value, label]) => (
                <option key={value} value={value}>{label}</option>
              ))}
            </select>
          </Field>
        )}
        {consolidated && data?.final_snapshot?.classification?.suggested_tier
          && data.final_snapshot.classification.suggested_tier !== data.final_snapshot.classification.tier && (
          <p className="flu-teach__hint">A IA havia sugerido {tierLabel(data.final_snapshot.classification.suggested_tier)}.</p>
        )}
        {metrics && (
          <div className="flu-metrics">
            {!wordList && (
              <div className="flu-card flu-metric">
                <span>PPM {Number(metrics.ppm).toFixed(1)}</span>
                <span className="flu-metric__hint">{METRIC_HINT.ppm}</span>
              </div>
            )}
            {!wordList && (
              <div className="flu-card flu-metric">
                <span>PCPM {Number(metrics.pcpm).toFixed(1)}</span>
                <span className="flu-metric__hint">{METRIC_HINT.pcpm}</span>
              </div>
            )}
            <div className="flu-card">Precisão {Number(metrics.accuracy_pct).toFixed(1)}%</div>
          </div>
        )}
        <div className="flu-prosody">
          <p className="flu-teach__hint">Prosódia</p>
          <p className="flu-prosody__level">{prosodyLabel(prosodyLevel)}</p>
          <ul className="flu-legend" aria-label="Legenda da prosódia">
            {PROSODY_LEGEND.map((item) => (
              <li
                key={item.level}
                className={`flu-legend__item${item.level === prosodyLevel ? ' flu-legend__item--current' : ''}`}
              >
                Nível {item.level} · {item.hint}
              </li>
            ))}
          </ul>
        </div>
        {wordList ? (
          <ol className="flu-read__words">
            {readingWords(data?.text_body).map((word, index) => (
              <li key={`${word}-${index}`}>{word}</li>
            ))}
          </ol>
        ) : (
          <p className="flu-teach__text">{data?.text_body}</p>
        )}
        <audio ref={audioRef} controls />
      </section>
      {!consolidated && (
        <section className="card flu-teach__card">
          <p className="flu-teach__hint">Espaço toca o trecho. T altera o status. N vai à próxima divergência.</p>
          <label className="flu-teach__check">
            <input type="checkbox" checked={quick} onChange={(e) => setQuick(e.target.checked)} />
            Revisão rápida
          </label>
          <ul className="flu-legend" aria-label="Legenda dos trechos">
            {TOKEN_LEGEND.map((item) => (
              <li key={item.status} className="flu-legend__item">
                <span className={`flu-legend__swatch flu-token--${item.status}`} aria-hidden="true" />
                {item.label}
              </li>
            ))}
          </ul>
          <div className="flu-card">
            {tokens.map((token, index) => {
              if (quick && !needsReviewHighlight(token, highlightAt)) return null
              return (
                <button
                  key={token.index}
                  type="button"
                  className={`flu-token flu-token--${token.status}${needsReviewHighlight(token, highlightAt) ? ' flu-token--alert' : ''}${index === cursor ? ' flu-token--cursor' : ''}`}
                  onClick={() => { setCursor(index); playToken(token) }}
                  onDoubleClick={() => cycle(index)}
                  disabled={busy}
                  aria-label={`${token.section_type === 'title' ? 'Título · ' : ''}${tokenChipText(token)} · ${tokenStatusLabel(token.status)}`}
                >
                  {token.section_type === 'title' ? 'Título · ' : ''}{tokenChipText(token)}
                </button>
              )
            })}
          </div>
          <p className="flu-teach__hint">{flagged.length} trechos em destaque.</p>
          <button className="pe-btn pe-btn--primary" type="button" onClick={finish} disabled={busy}>
            Consolidar classificação
          </button>
        </section>
      )}
      {consolidated && <Chip tone="teal">{aiClassificationText(data)}</Chip>}
    </div>
  )
}
