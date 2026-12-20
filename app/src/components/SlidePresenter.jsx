import { useCallback, useEffect, useRef, useState } from 'react'

import { isEmptySlide, layoutOf } from '../lib/slides.js'
import { IconChevronLeft, IconChevronRight, IconClipboardCheck, IconClose } from './icons/Icons.jsx'
import SlideView from './SlideView.jsx'
import '../styles/Slides.css'

/**
 * Apresentação em tela cheia (MAT-S6). Setas, espaço e Page Up/Down navegam;
 * N mostra ou esconde as notas (quando há notas); R revela a resposta do quiz
 * (quando há gabarito); Esc sai.
 *
 * O gabarito do quiz começa escondido em cada slide para a turma responder
 * antes, e volta a esconder ao trocar de slide.
 */
export default function SlidePresenter({ title, slides, theme = 'classico', onClose }) {
  const deck = slides.filter((slide) => !isEmptySlide(slide))
  const [index, setIndex] = useState(0)
  const [showNotes, setShowNotes] = useState(false)
  const [revealed, setRevealed] = useState(false)
  const rootRef = useRef(null)
  const total = deck.length
  const slide = deck[index]
  const isQuiz = layoutOf(slide) === 'quiz' && Number(slide?.answer) > 0
  // Sem nenhuma nota (como na leitura do aluno), o botão de notas não aparece.
  const hasNotes = deck.some((item) => String(item.notes ?? '').trim())

  const goTo = useCallback((next) => {
    setIndex((current) => Math.min(Math.max(next(current), 0), Math.max(total - 1, 0)))
  }, [total])
  const go = useCallback((step) => goTo((current) => current + step), [goTo])

  const close = useCallback(() => {
    if (document.fullscreenElement) document.exitFullscreen?.().catch(() => {})
    onClose()
  }, [onClose])

  useEffect(() => setRevealed(false), [index])

  useEffect(() => {
    rootRef.current?.requestFullscreen?.().catch(() => {})
    const previous = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      document.body.style.overflow = previous
    }
  }, [])

  useEffect(() => {
    const onKey = (e) => {
      if (['ArrowRight', 'ArrowDown', 'PageDown', ' '].includes(e.key)) { e.preventDefault(); go(1) }
      else if (['ArrowLeft', 'ArrowUp', 'PageUp'].includes(e.key)) { e.preventDefault(); go(-1) }
      else if (e.key === 'Home') goTo(() => 0)
      else if (e.key === 'End') goTo(() => total - 1)
      else if ((e.key === 'n' || e.key === 'N') && hasNotes) setShowNotes((v) => !v)
      else if ((e.key === 'r' || e.key === 'R') && isQuiz) setRevealed((v) => !v)
      else if (e.key === 'Escape') close()
    }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [go, goTo, close, total, isQuiz, hasNotes])

  return (
    <div className={`presenter slide-theme--${theme || 'classico'}`} ref={rootRef} role="dialog" aria-modal="true" aria-label={`Apresentação: ${title}`}>
      <div className="presenter__stage" onClick={() => go(1)}>
        <div className="presenter__frame">
          {slide ? (
            <SlideView slide={slide} deckTitle={title} index={index} total={total} reveal={revealed} />
          ) : (
            <article className="deck-slide deck-slide--empty"><h2 className="deck-slide__title">Nenhum slide para apresentar.</h2></article>
          )}
        </div>
      </div>
      {showNotes && slide?.notes && <aside className="presenter__notes">{slide.notes}</aside>}
      <div className="presenter__bar">
        <button type="button" className="presenter__btn" onClick={() => go(-1)} disabled={index === 0} aria-label="Slide anterior"><IconChevronLeft /></button>
        <span className="presenter__count">{total ? index + 1 : 0} / {total}</span>
        <button type="button" className="presenter__btn" onClick={() => go(1)} disabled={index >= total - 1} aria-label="Próximo slide"><IconChevronRight /></button>
        {isQuiz && (
          <button type="button" className="presenter__btn presenter__btn--text presenter__btn--accent" onClick={() => setRevealed((v) => !v)} aria-pressed={revealed}>
            <IconClipboardCheck /> {revealed ? 'Esconder resposta' : 'Mostrar resposta'} <kbd>R</kbd>
          </button>
        )}
        {hasNotes && (
          <button type="button" className="presenter__btn presenter__btn--text" onClick={() => setShowNotes((v) => !v)} aria-pressed={showNotes}>
            {showNotes ? 'Esconder notas' : 'Mostrar notas'} <kbd>N</kbd>
          </button>
        )}
        <button type="button" className="presenter__btn presenter__btn--text" onClick={close}>
          <IconClose /> Sair <kbd>Esc</kbd>
        </button>
      </div>
    </div>
  )
}
