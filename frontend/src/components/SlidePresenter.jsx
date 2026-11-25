import { useCallback, useEffect, useRef, useState } from 'react'

import { isEmptySlide } from '../lib/slides.js'
import { IconChevronLeft, IconChevronRight, IconClose } from './icons/Icons.jsx'
import './Slides.css'

/**
 * Apresentação em tela cheia (MAT-S6). Setas, espaço e Page Up/Down navegam;
 * N mostra ou esconde as notas; Esc sai.
 */
export default function SlidePresenter({ title, slides, onClose }) {
  const deck = slides.filter((slide) => !isEmptySlide(slide))
  const [index, setIndex] = useState(0)
  const [showNotes, setShowNotes] = useState(false)
  const rootRef = useRef(null)
  const total = deck.length

  const go = useCallback((step) => setIndex((current) => Math.min(Math.max(current + step, 0), Math.max(total - 1, 0))), [total])

  const close = useCallback(() => {
    if (document.fullscreenElement) document.exitFullscreen?.().catch(() => {})
    onClose()
  }, [onClose])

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
      else if (e.key === 'Home') setIndex(0)
      else if (e.key === 'End') setIndex(Math.max(total - 1, 0))
      else if (e.key === 'n' || e.key === 'N') setShowNotes((v) => !v)
      else if (e.key === 'Escape') close()
    }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [go, close, total])

  const slide = deck[index]
  const bullets = (slide?.bullets ?? []).map((b) => String(b).trim()).filter(Boolean)

  return (
    <div className="presenter" ref={rootRef} role="dialog" aria-modal="true" aria-label={`Apresentação: ${title}`}>
      <div className="presenter__stage" onClick={() => go(1)}>
        {slide ? (
          <article className="presenter__slide">
            {slide.title && <h2>{slide.title}</h2>}
            {bullets.length > 0 && <ul>{bullets.map((b, i) => <li key={i}>{b}</li>)}</ul>}
            <footer><span>{title}</span><span>{index + 1} / {total}</span></footer>
          </article>
        ) : (
          <article className="presenter__slide presenter__slide--empty"><h2>Nenhum slide para apresentar.</h2></article>
        )}
      </div>
      {showNotes && slide?.notes && <aside className="presenter__notes">{slide.notes}</aside>}
      <div className="presenter__bar">
        <button type="button" className="presenter__btn" onClick={() => go(-1)} disabled={index === 0} aria-label="Slide anterior"><IconChevronLeft /></button>
        <span className="presenter__count">{total ? index + 1 : 0} / {total}</span>
        <button type="button" className="presenter__btn" onClick={() => go(1)} disabled={index >= total - 1} aria-label="Próximo slide"><IconChevronRight /></button>
        <button type="button" className="presenter__btn presenter__btn--text" onClick={() => setShowNotes((v) => !v)} aria-pressed={showNotes}>
          {showNotes ? 'Esconder notas' : 'Mostrar notas'} <kbd>N</kbd>
        </button>
        <button type="button" className="presenter__btn presenter__btn--text" onClick={close}>
          <IconClose /> Sair <kbd>Esc</kbd>
        </button>
      </div>
    </div>
  )
}
