import { useEffect, useId, useRef, useState } from 'react'

import './InfoTip.css'

const WIDTH = 260
const EDGE = 12

/**
 * "?" ao lado do nome de um indicador (F04-3): a explicação abre ao passar o
 * mouse, ao focar com Tab e ao tocar. Posição fixa e presa à janela, para não
 * ser cortada pelo cartão nem sair da tela no celular.
 */
export default function InfoTip({ label, text }) {
  const id = useId()
  const ref = useRef(null)
  const [at, setAt] = useState(null)
  const open = at !== null

  const show = () => {
    const r = ref.current.getBoundingClientRect()
    const width = Math.min(WIDTH, window.innerWidth - 2 * EDGE)
    const left = Math.max(EDGE, Math.min(r.left + r.width / 2 - width / 2, window.innerWidth - width - EDGE))
    // Perto do rodapé, abre para cima.
    setAt(r.bottom + 140 > window.innerHeight
      ? { left, width, bottom: window.innerHeight - r.top + 6 }
      : { left, width, top: r.bottom + 6 })
  }
  const hide = () => setAt(null)

  useEffect(() => {
    if (!open) return undefined
    const onKey = (e) => { if (e.key === 'Escape') setAt(null) }
    const onDown = (e) => { if (!ref.current?.contains(e.target)) setAt(null) }
    const onScroll = () => setAt(null)
    document.addEventListener('keydown', onKey)
    document.addEventListener('pointerdown', onDown)
    window.addEventListener('scroll', onScroll, true)
    return () => {
      document.removeEventListener('keydown', onKey)
      document.removeEventListener('pointerdown', onDown)
      window.removeEventListener('scroll', onScroll, true)
    }
  }, [open])

  if (!text) return null
  return (
    <span className="info-tip" onMouseEnter={show} onMouseLeave={hide}>
      <button ref={ref} type="button" className="info-tip__btn" aria-label={`O que é: ${label}`} aria-describedby={open ? id : undefined}
        onFocus={show} onBlur={hide} onClick={show}>
        ?
      </button>
      {open && <span role="tooltip" id={id} className="info-tip__box" style={at}>{text}</span>}
    </span>
  )
}
