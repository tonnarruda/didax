import { useEffect, useRef, useState } from 'react'

import * as fluency from '../api/fluency.js'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import {
  READING_TARGET_S,
  accessibilitySupportLabel,
  blobToWav,
  captureHint,
  captureShouldStop,
  decryptUploadPayload,
  dequeueUpload,
  encryptUploadPayload,
  enqueueUpload,
  formatCaptureClock,
  invalidAudioMessage,
  readingWords,
  readingWindowMessage,
  readingWindowState,
  readUploadQueue,
  studentShowsTimer,
} from '../lib/fluency.js'
import './FluencyPages.css'
import './ModulePages.css'

function wordCaptureHint(seconds) {
  if (seconds >= 120) return 'O tempo acabou. Vamos enviar a sua leitura.'
  return 'Leia cada palavra em voz alta. Quando terminar, toque em Terminei de ler.'
}

export default function FluencyStudentPage() {
  const sessions = useAsync((signal) => fluency.listSessions(undefined, signal))
  const [phase, setPhase] = useState('idle')
  const [error, setError] = useState(null)
  const [seconds, setSeconds] = useState(0)
  const [justSent, setJustSent] = useState(false)
  const [sentId, setSentId] = useState(null)
  const [sentLeft, setSentLeft] = useState(false)
  const recRef = useRef(null)
  const timer = useRef(null)
  const phaseRef = useRef('idle')
  const currentRef = useRef(null)
  const finishRef = useRef(null)

  const pending = (sessions.data?.items || [])[0]
  const current = justSent && pending?.id === sentId ? null : pending
  currentRef.current = current
  phaseRef.current = phase

  const reloadSessions = sessions.reload
  useEffect(() => {
    const id = setInterval(() => {
      if (phaseRef.current === 'idle') reloadSessions()
    }, 3000)
    return () => clearInterval(id)
  }, [reloadSessions])

  useEffect(() => {
    if (!sentId) return
    const again = (sessions.data?.items || []).find((item) => item.id === sentId)
    if (!again) {
      setSentLeft(true)
      return
    }
    if (sentLeft && again.state === 'invalid_audio') {
      setJustSent(false)
      setSentId(null)
      setSentLeft(false)
    }
  }, [sentId, sentLeft, sessions.data])

  useEffect(() => {
    async function flush() {
      for (const item of readUploadQueue()) {
        try {
          const bytes = item.ciphertext
            ? await decryptUploadPayload(item)
            : new Uint8Array(await (await fetch(item.dataUrl)).arrayBuffer())
          await sendBlob(item.sessionId, new Blob([bytes], { type: item.contentType || 'audio/wav' }))
          dequeueUpload(item.sessionId)
        } catch {
          // permanece na fila até a rede voltar
        }
      }
    }
    window.addEventListener('online', flush)
    flush()
    return () => window.removeEventListener('online', flush)
  }, [])

  useEffect(() => () => {
    clearInterval(timer.current)
    recRef.current?.stop?.()
  }, [])

  async function start() {
    const wait = readingWindowMessage(currentRef.current)
    if (wait) {
      setError(wait)
      return
    }
    setError(null)
    setJustSent(false)
    setSentId(null)
    setSentLeft(false)
    try {
      const stream = await navigator.mediaDevices.getUserMedia({ audio: { channelCount: 1 } })
      const mime = ['audio/webm;codecs=opus', 'audio/webm', 'audio/mp4'].find((t) => MediaRecorder.isTypeSupported(t)) || ''
      const rec = mime ? new MediaRecorder(stream, { mimeType: mime }) : new MediaRecorder(stream)
      const chunks = []
      rec.ondataavailable = (e) => {
        if (e.data && e.data.size) chunks.push(e.data)
      }
      rec.start(250)
      recRef.current = {
        blob: null,
        async stop() {
          if (rec.state === 'inactive') return
          await new Promise((resolve) => {
            rec.onstop = resolve
            rec.stop()
          })
          stream.getTracks().forEach((t) => t.stop())
          const raw = new Blob(chunks, { type: rec.mimeType || 'audio/webm' })
          recRef.current.blob = await blobToWav(raw)
        },
      }
      setSeconds(0)
      setPhase('recording')
      timer.current = setInterval(() => {
        setSeconds((s) => {
          const next = s + 1
          if (captureShouldStop(next)) {
            clearInterval(timer.current)
            queueMicrotask(() => finishRef.current?.())
          }
          return next
        })
      }, 1000)
    } catch {
      setError('Não foi possível usar o microfone. Peça ajuda a um adulto e tente de novo.')
    }
  }

  async function sendBlob(sessionId, blob) {
    const ticket = await fluency.uploadUrl(sessionId)
    await fluency.putAudio(sessionId, blob, ticket)
    const checksum = await fluency.sha256Hex(blob)
    await fluency.completeUpload(sessionId, checksum)
  }

  async function finishAndSend() {
    const session = currentRef.current
    if (!session || phaseRef.current === 'sending') return
    setPhase('sending')
    setError(null)
    try {
      if (recRef.current?.stop) await recRef.current.stop()
      clearInterval(timer.current)
      const blob = recRef.current?.blob
      if (!blob) throw new Error('Toque no botão para começar a ler.')
      try {
        await sendBlob(session.id, blob)
      } catch (err) {
        const bytes = new Uint8Array(await blob.arrayBuffer())
        const packed = await encryptUploadPayload(session.id, bytes)
        packed.contentType = blob.type
        enqueueUpload(packed)
        throw err
      }
      recRef.current = null
      setSentId(session.id)
      setSentLeft(false)
      setJustSent(true)
      setSeconds(0)
      setPhase('idle')
      sessions.reload()
    } catch (err) {
      setPhase('idle')
      setError(err.userMessage || err.message || 'Sem rede: a leitura ficou guardada para enviar depois.')
    }
  }
  finishRef.current = finishAndSend

  if (sessions.loading && !sessions.data) {
    return (
      <section className="card module-card">
        <PanelLoading rows={5} label="Carregando a leitura" />
      </section>
    )
  }
  if (sessions.error && !sessions.data) {
    return (
      <section className="card module-card">
        <PanelError error={sessions.error} onRetry={sessions.reload} />
      </section>
    )
  }

  const retry = current?.state === 'invalid_audio'
  const support = accessibilitySupportLabel(current?.accessibility_flags)
  const recording = phase === 'recording'
  const sending = phase === 'sending'
  const wordList = current?.assessment_type === 'words'
  const words = wordList ? readingWords(current?.text_body) : []
  const windowState = readingWindowState(current)
  const windowMessage = readingWindowMessage(current)
  const canRead = windowState === 'open'
  const showTimer = studentShowsTimer(current)

  return (
    <div className="flu-read">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Fluência Leitora</h1>
          <p className="page-head__subtitle">
            {current
              ? 'Leia em voz alta. O professor ouve depois.'
              : justSent
                ? 'Pode esperar. O professor vai ouvir depois.'
                : 'Quando o professor pedir, o texto ou as palavras aparecem aqui.'}
          </p>
        </div>
      </header>

      {error && <Banner tone="error">{error}</Banner>}

      {!current && justSent && (
        <section className="card flu-read__card" role="status">
          <h2 className="flu-read__status">Leitura enviada</h2>
        </section>
      )}

      {!current && !justSent && (
        <section className="card flu-read__card">
          <h2 className="flu-read__status">Ainda não há leitura</h2>
          <p>Quando o professor iniciar a leitura, o texto ou as palavras aparecem aqui.</p>
        </section>
      )}

      {current && (
        <section className="card flu-read__card">
          {retry && !recording && !sending && (
            <Banner tone="warning">{invalidAudioMessage(current.invalid_reason)}</Banner>
          )}
          {support && <p className="flu-read__support">{support}</p>}
          {windowMessage && <Banner tone="warning">{windowMessage}</Banner>}
          {current.title && <p className="flu-read__title">{current.title}</p>}
          {wordList ? (
            <ol className="flu-read__words">
              {words.map((word, index) => (
                <li key={`${word}-${index}`}>{word}</li>
              ))}
            </ol>
          ) : (
            <p className="flu-read__text">{current.text_body || 'Leia o texto em voz alta.'}</p>
          )}

          {recording && (
            <div className="flu-read__live" aria-live="polite">
              {showTimer && <p className="flu-read__clock">{formatCaptureClock(seconds)}</p>}
              {showTimer && <progress className="flu-read__meter" max={READING_TARGET_S} value={Math.min(seconds, READING_TARGET_S)} />}
              <p className="flu-read__hint">{wordList ? wordCaptureHint(seconds) : captureHint(seconds)}</p>
            </div>
          )}

          {!recording && !sending && canRead && (
            <p className="flu-read__hint">
              {retry
                ? 'Toque em Ler de novo quando estiver pronto.'
                : wordList
                  ? 'Toque em Começar a ler. Leia cada palavra em voz alta.'
                  : 'Toque em Começar a ler. Leia por cerca de 1 minuto e termine a frase.'}
            </p>
          )}

          {sending && <p className="flu-read__hint">Enviando a sua leitura…</p>}

          <div className="flu-read__dock">
            {!recording && !sending && canRead && (
              <button className="btn btn--primary" type="button" onClick={start}>
                {retry ? 'Ler de novo' : 'Começar a ler'}
              </button>
            )}
            {recording && (
              <button className="btn btn--primary" type="button" onClick={finishAndSend}>
                Terminei de ler
              </button>
            )}
          </div>
        </section>
      )}
    </div>
  )
}
