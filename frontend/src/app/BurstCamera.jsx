import { useEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'

import { IconClose } from '../components/icons/Icons.jsx'
import { pushBack } from '../lib/native/backStack.js'
import { captureSheet, setTorch, startBurst, stopBurst } from '../lib/native/burstCamera.js'
import './BurstCamera.css'

/**
 * Câmera em rajada da correção por foto: a câmera fica aberta e cada toque no
 * botão grande é uma folha. Contador e miniatura da última foto confirmam o
 * clique sem tirar o professor da câmera. "Concluir" devolve as folhas para a
 * lista de envio; o X descarta tudo.
 */
export default function BurstCamera({ onDone, onCancel }) {
  const [shots, setShots] = useState([])
  const [ready, setReady] = useState(false)
  const [busy, setBusy] = useState(false)
  const [torch, setTorchOn] = useState(false)
  const [torchOk, setTorchOk] = useState(true)
  const [flash, setFlash] = useState(false)
  const [error, setError] = useState(null)
  const shotsRef = useRef(shots)
  shotsRef.current = shots

  useEffect(() => {
    let alive = true
    document.documentElement.classList.add('mapp-burst-on')
    startBurst()
      .then(() => alive && setReady(true))
      .catch((err) => alive && setError(/permiss|denied/i.test(err?.message ?? '')
        ? 'O Didax não tem permissão para usar a câmera. Libere em Configurações > Apps > Didax Professor > Permissões.'
        : 'Não foi possível abrir a câmera. Feche e tente de novo.'))
    return () => {
      alive = false
      document.documentElement.classList.remove('mapp-burst-on')
      void stopBurst()
      shotsRef.current.forEach((s) => URL.revokeObjectURL(s.url))
    }
  }, [])

  useEffect(() => pushBack(() => onCancel()), [onCancel])

  const shoot = async () => {
    if (busy || !ready) return
    setBusy(true)
    setFlash(true)
    setTimeout(() => setFlash(false), 150)
    try {
      const file = await captureSheet()
      setShots((list) => [...list, { file, url: URL.createObjectURL(file) }])
    } catch {
      setError('A foto não saiu. Tente de novo.')
      setTimeout(() => setError(null), 2500)
    } finally {
      setBusy(false)
    }
  }

  const toggleTorch = async () => {
    const ok = await setTorch(!torch)
    if (ok) setTorchOn(!torch)
    else setTorchOk(false)
  }

  const last = shots[shots.length - 1]
  const n = shots.length

  return createPortal(
    <div className="mapp-burst" role="dialog" aria-modal="true" aria-label="Fotografar folhas de resposta">
      <div className={`mapp-burst__flash${flash ? ' is-on' : ''}`} aria-hidden="true" />
      <header className="mapp-burst__top">
        <button type="button" className="mapp-burst__icon" aria-label="Cancelar e descartar as fotos" onClick={onCancel}>
          <IconClose aria-hidden="true" />
        </button>
        <span className="mapp-burst__count" role="status" aria-live="polite">
          {n === 0 ? 'Nenhuma folha' : n === 1 ? '1 folha' : `${n} folhas`}
        </span>
        {torchOk ? (
          <button type="button" className={`mapp-burst__pill${torch ? ' is-on' : ''}`} aria-pressed={torch} onClick={toggleTorch}>
            Lanterna
          </button>
        ) : <span className="mapp-burst__spacer" />}
      </header>

      <div className="mapp-burst__frame" aria-hidden="true" />
      <p className="mapp-burst__hint">
        {error || 'Enquadre a folha inteira, com os 4 quadrados pretos aparecendo.'}
      </p>

      <footer className="mapp-burst__bottom">
        <span className="mapp-burst__thumb">
          {last && <img src={last.url} alt={`Última folha fotografada (${n})`} />}
        </span>
        <button type="button" className="mapp-burst__shutter" aria-label="Fotografar folha" disabled={!ready || busy} onClick={shoot}>
          <span />
        </button>
        <button type="button" className="mapp-burst__done" disabled={n === 0} onClick={() => onDone(shots.map((s) => s.file))}>
          Concluir
        </button>
      </footer>
    </div>,
    document.body,
  )
}
