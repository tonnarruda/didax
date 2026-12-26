import { useEffect, useRef, useState } from 'react'

import { clipOf, legendOf, wordNotes } from '../../lib/readingReview.js'
import PartAudio from './PartAudio.jsx'
import WordReview from './WordReview.jsx'

const TICK_MS = 40

/**
 * Gravação e palavras de uma parte, para a escola: tocar na palavra mostra o que
 * foi marcado e toca o trecho dela (PRD FL-001 §6.2). review abre a correção.
 */
export default function PartReading({ attemptId, part, version, review, children }) {
  const audio = useRef(null)
  const timer = useRef(0)
  const [ready, setReady] = useState(false)
  useEffect(() => () => clearInterval(timer.current), [])
  const words = part.alignment ?? []

  const listen = (i) => {
    const clip = clipOf(words, i)
    const el = audio.current
    if (!clip || !el) return
    clearInterval(timer.current)
    el.currentTime = clip.from
    // Recusa do navegador (sem gesto) ou troca rápida de palavra: o controle continua à mão.
    el.play().catch(() => {})
    timer.current = setInterval(() => {
      if (el.currentTime < clip.to && !el.ended) return
      clearInterval(timer.current)
      el.pause()
    }, TICK_MS)
  }
  // Sem gravação (retenção) ou sem tempo (leitura antiga), a palavra só mostra a marcação.
  const canListen = ready && words.some((_, i) => clipOf(words, i))

  return (
    <>
      <PartAudio attemptId={attemptId} part={part.part} version={version} audioRef={audio} onReady={() => setReady(true)} />
      {children}
      {words.length > 0 &&
        (review ? (
          <WordReview alignment={words} {...review} onListen={canListen ? listen : undefined} />
        ) : (
          <TappableWords words={words} onListen={canListen ? listen : undefined} />
        ))}
    </>
  )
}

function TappableWords({ words, onListen }) {
  const [at, setAt] = useState(null)
  const list = useRef(null)
  const legend = legendOf(words)
  const pick = (i) => {
    setAt(i)
    onListen?.(i)
  }
  // Uma parada só no Tab: as setas andam pelas palavras.
  const move = (e, i) => {
    const to = { ArrowRight: i + 1, ArrowLeft: i - 1, Home: 0, End: words.length - 1 }[e.key]
    if (to == null || !words[to]) return
    e.preventDefault()
    list.current.querySelectorAll('button')[to].focus()
  }
  const current = at == null ? null : words[at]
  return (
    <div className="lit-listen">
      <div className="lit-words" role="group" aria-label="Palavras da leitura" ref={list}>
        {words.map((w, i) => (
          <span key={i}>
            {w.hesitation && (
              <span className="lit-w__pause" aria-hidden="true">
                ⏸
              </span>
            )}
            <button
              type="button"
              className={`lit-w lit-w--tap lit-w--${w.op}${w.low_recognition ? ' lit-w--low' : ''}${w.accent_doubt ? ' lit-w--accent' : ''}`}
              aria-pressed={at === i}
              aria-label={`${w.ref || w.read}: ${wordNotes(w)}`}
              tabIndex={i === (at ?? 0) ? 0 : -1}
              onKeyDown={(e) => move(e, i)}
              onClick={() => pick(i)}
            >
              {w.ref || w.read}
            </button>{' '}
          </span>
        ))}
      </div>
      <p className="lit-listen__note" aria-live="polite">
        {current ? (
          <>
            <strong>{current.ref || current.read}</strong>: {wordNotes(current)}
          </>
        ) : (
          <span className="lit-muted">{onListen ? 'Toque em uma palavra para ouvir o trecho dela.' : 'Toque em uma palavra para ver o que foi marcado.'}</span>
        )}
      </p>
      {legend.length > 0 && (
        <ul className="lit-legend" aria-label="Legenda">
          {legend.map(([op, label]) => (
            <li key={op}>
              <span className={`lit-w lit-w--${op}`}>{label}</span>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
