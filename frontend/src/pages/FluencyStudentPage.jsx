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
  nextWordIndex,
  readingParagraphs,
  readingWordCount,
  readingWords,
  readingWindowMessage,
  readingWindowState,
  readUploadQueue,
  remainingCaptureSeconds,
  studentFluencyTaskKind,
  studentFluencyTaskTitle,
  studentFluencyTasks,
  studentSelectedFluencyTask,
  studentShowsTimer,
  wordListProgress,
  wordSaidAndPaused,
} from '../lib/fluency.js'
import './FluencyPages.css'
import './ModulePages.css'

function wordCaptureHint(seconds) {
  if (seconds >= 120) return 'O tempo acabou. Vamos enviar a sua leitura.'
  return 'Leia a palavra em voz alta. A próxima aparece sozinha.'
}

function micStatusLabel(raw) {
  const label = String(raw || '')
    .replace(/^Default\s*-\s*/i, '')
    .replace(/\s*\([^)]*:[^)]*\)\s*$/, '')
    .trim()
  return label ? `Microfone: ${label} (Ativo)` : 'Microfone ativo'
}

function CaptureWave({ stream, active }) {
  const canvasRef = useRef(null)

  useEffect(() => {
    const canvas = canvasRef.current
    if (!canvas || !active || !stream) return undefined
    const audio = new AudioContext()
    const source = audio.createMediaStreamSource(stream)
    const analyser = audio.createAnalyser()
    analyser.fftSize = 256
    source.connect(analyser)
    const samples = new Uint8Array(analyser.fftSize)
    let frame = 0
    const draw = () => {
      const ctx = canvas.getContext('2d')
      if (!ctx) return
      const width = canvas.clientWidth
      const height = canvas.clientHeight
      if (canvas.width !== width) canvas.width = width
      if (canvas.height !== height) canvas.height = height
      analyser.getByteTimeDomainData(samples)
      ctx.clearRect(0, 0, width, height)
      const bars = 32
      const gap = 4
      const bar = Math.max(4, (width - gap * (bars - 1)) / bars)
      const step = Math.floor(samples.length / bars)
      const style = getComputedStyle(canvas)
      for (let index = 0; index < bars; index += 1) {
        let peak = 0
        for (let i = 0; i < step; i += 1) {
          peak = Math.max(peak, Math.abs(samples[index * step + i] - 128))
        }
        const h = Math.max(12, Math.min(height, 12 + (peak / 128) * (height - 12) * 3))
        const x = index * (bar + gap)
        const y = (height - h) / 2
        const edge = index < 6 || index > bars - 7
        ctx.fillStyle = edge ? style.borderColor : style.color
        ctx.fillRect(x, y, bar, h)
      }
      frame = requestAnimationFrame(draw)
    }
    draw()
    return () => {
      cancelAnimationFrame(frame)
      source.disconnect()
      audio.close()
    }
  }, [stream, active])

  return <canvas ref={canvasRef} className="flu-read__wave" aria-hidden="true" />
}

function WordAdvance({ stream, active, onAdvance }) {
  const advanceRef = useRef(onAdvance)
  advanceRef.current = onAdvance

  useEffect(() => {
    if (!active || !stream) return undefined
    const audio = new AudioContext()
    const source = audio.createMediaStreamSource(stream)
    const analyser = audio.createAnalyser()
    analyser.fftSize = 256
    source.connect(analyser)
    const samples = new Uint8Array(analyser.fftSize)
    let frame = 0
    let heardSpeech = false
    let speechMs = 0
    let silentSince = 0
    let last = performance.now()
    const tick = (now) => {
      const elapsed = now - last
      last = now
      analyser.getByteTimeDomainData(samples)
      let peak = 0
      for (let i = 0; i < samples.length; i += 1) {
        peak = Math.max(peak, Math.abs(samples[i] - 128))
      }
      const speaking = peak >= 18
      if (speaking) {
        speechMs += elapsed
        silentSince = 0
        if (speechMs >= 220) heardSpeech = true
      } else if (heardSpeech) {
        if (!silentSince) silentSince = now
        if (wordSaidAndPaused({ heardSpeech, speaking, silentMs: now - silentSince })) {
          heardSpeech = false
          speechMs = 0
          silentSince = 0
          advanceRef.current?.()
        }
      } else {
        speechMs = 0
      }
      frame = requestAnimationFrame(tick)
    }
    frame = requestAnimationFrame(tick)
    return () => {
      cancelAnimationFrame(frame)
      source.disconnect()
      audio.close()
    }
  }, [stream, active])

  return null
}

export default function FluencyStudentPage() {
  const sessions = useAsync((signal) => fluency.listSessions(undefined, signal))
  const [phase, setPhase] = useState('idle')
  const [error, setError] = useState(null)
  const [seconds, setSeconds] = useState(0)
  const [justSent, setJustSent] = useState(false)
  const [sentId, setSentId] = useState(null)
  const [sentLeft, setSentLeft] = useState(false)
  const [selectedId, setSelectedId] = useState(null)
  const recRef = useRef(null)
  const streamRef = useRef(null)
  const [micStream, setMicStream] = useState(null)
  const [wordIndex, setWordIndex] = useState(0)
  const timer = useRef(null)
  const phaseRef = useRef('idle')
  const currentRef = useRef(null)
  const finishRef = useRef(null)

  const tasks = studentFluencyTasks(sessions.data?.items)
  const pending = studentSelectedFluencyTask(tasks, selectedId)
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
    if (!selectedId || phaseRef.current !== 'idle') return
    if (!studentSelectedFluencyTask(sessions.data?.items, selectedId)) setSelectedId(null)
  }, [selectedId, sessions.data])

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
      streamRef.current = stream
      setMicStream(stream)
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
      setWordIndex(0)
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
      streamRef.current = null
      setMicStream(null)
      setSentId(session.id)
      setSentLeft(false)
      setJustSent(true)
      setSelectedId(null)
      setSeconds(0)
      setWordIndex(0)
      setPhase('idle')
      sessions.reload()
    } catch (err) {
      streamRef.current = null
      setMicStream(null)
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
  const paragraphs = wordList ? [] : readingParagraphs(current?.text_body)
  const wordCount = wordList ? 0 : readingWordCount(current)
  const remaining = remainingCaptureSeconds(seconds)
  const micLabel = micStream?.getAudioTracks?.()[0]?.label || ''

  return (
    <div className="flu-read">
      {!current && (
        <header className="page-head">
          <div>
            <h1 className="page-head__title">Fluência Leitora</h1>
            <p className="page-head__subtitle">
              {tasks.length
                ? 'Escolha a leitura que o professor pediu.'
                : justSent
                  ? 'Pode esperar. O professor vai ouvir depois.'
                  : 'Quando o professor pedir, o texto ou as palavras aparecem aqui.'}
            </p>
          </div>
        </header>
      )}

      {error && <Banner tone="error">{error}</Banner>}

      {!current && justSent && (
        <section className="card flu-read__card" role="status">
          <h2 className="flu-read__status">Leitura enviada</h2>
        </section>
      )}

      {!current && tasks.length === 0 && !justSent && (
        <section className="card flu-read__card">
          <h2 className="flu-read__status">Ainda não há leitura</h2>
          <p>Quando o professor iniciar a leitura, o texto ou as palavras aparecem aqui.</p>
        </section>
      )}

      {!current && tasks.length > 0 && (
        <ul className="flu-read__tasks">
          {tasks.map((task) => {
            const wait = readingWindowMessage(task)
            const retryTask = task.state === 'invalid_audio'
            return (
              <li key={task.id}>
                <button
                  className="card flu-read__task"
                  type="button"
                  onClick={() => {
                    setError(null)
                    setSelectedId(task.id)
                  }}
                >
                  <span className="flu-read__task-kind">{studentFluencyTaskKind(task)}</span>
                  <strong className="flu-read__task-title">{studentFluencyTaskTitle(task)}</strong>
                  <span className="flu-read__task-meta">
                    {retryTask ? 'Ler de novo' : wait || 'Toque para ler'}
                  </span>
                </button>
              </li>
            )
          })}
        </ul>
      )}

      {current && !recording && !sending && (
        <button
          className="flu-read__back"
          type="button"
          onClick={() => {
            setError(null)
            setSelectedId(null)
          }}
        >
          Voltar para as leituras
        </button>
      )}

      {current && wordList && (
        <div className="flu-read__stage">
          <section className="card flu-read__paper">
            {retry && !recording && !sending && (
              <Banner tone="warning">{invalidAudioMessage(current.invalid_reason)}</Banner>
            )}
            {support && <p className="flu-read__support">{support}</p>}
            {windowMessage && <Banner tone="warning">{windowMessage}</Banner>}
            <div className="flu-read__paper-head flu-read__paper-head--center">
              <span className="flu-read__badge">Teste de Leitura: Lista de Palavras</span>
            </div>
            <p className="flu-read__calm flu-read__calm--center">
              Leia cada palavra em voz alta, uma de cada vez, na ordem indicada.
            </p>
            <p className="flu-read__now" aria-live="polite">{words[wordIndex] || 'Palavra'}</p>
            <ol className="flu-read__deck">
              {words.map((word, index) => (
                <li
                  key={`${word}-${index}`}
                  className={index < wordIndex ? 'is-done' : index === wordIndex ? 'is-now' : ''}
                >
                  <span>{word}</span>
                  {index < wordIndex && <span aria-hidden="true">✓</span>}
                </li>
              ))}
            </ol>
            <p className="flu-read__progress">{wordListProgress(wordIndex, words.length, current.grade)}</p>
            <p className="flu-read__tip">
              {wordIndex < words.length - 1
                ? 'Leia a palavra em voz alta. A próxima aparece sozinha.'
                : 'Leia a última palavra em voz alta.'}
            </p>
          </section>

          <aside className="card flu-read__rec">
            {recording && <p className="flu-read__rec-status">Gravando áudio</p>}
            {!recording && !sending && <p className="flu-read__rec-status flu-read__rec-status--idle">Pronto para ler</p>}
            {sending && <p className="flu-read__rec-status flu-read__rec-status--idle">Enviando</p>}

            {showTimer && (
              <div className="flu-read__remain" aria-live="polite">
                <p className="flu-read__remain-clock">({formatCaptureClock(recording || sending ? seconds : 0)})</p>
                <p className="flu-read__remain-note">
                  Tempo decorrido: {recording || sending ? seconds : 0}s · Limite {READING_TARGET_S}s
                </p>
              </div>
            )}

            <div className="flu-read__listen">
              <CaptureWave stream={micStream} active={recording} />
              <p>{recording ? 'Microfone captando voz...' : 'O microfone liga quando você começar.'}</p>
            </div>

            {recording && (
              <p className="flu-read__mic">
                {micStatusLabel(micLabel)}
              </p>
            )}

            {recording && seconds >= READING_TARGET_S && (
              <p className="flu-read__hint">{wordCaptureHint(seconds)}</p>
            )}

            <WordAdvance
              stream={micStream}
              active={recording && wordIndex < words.length - 1}
              onAdvance={() => setWordIndex((index) => nextWordIndex(index, words.length))}
            />

            <div className="flu-read__actions">
              {!recording && !sending && canRead && (
                <button className="flu-read__send" type="button" onClick={start}>
                  <span>{retry ? 'Ler de novo' : 'Começar a ler'}</span>
                  <small>Ligar o microfone e começar</small>
                </button>
              )}
              {recording && (
                <button className="flu-read__send" type="button" onClick={finishAndSend}>
                  <span>Concluir Teste</span>
                  <small>Enviar a leitura</small>
                </button>
              )}
            </div>

            <p className="flu-read__tip">Dica: Fale de forma clara, pausada e em voz alta.</p>
          </aside>
        </div>
      )}

      {current && !wordList && (
        <div className="flu-read__stage">
          <section className="card flu-read__paper">
            {retry && !recording && !sending && (
              <Banner tone="warning">{invalidAudioMessage(current.invalid_reason)}</Banner>
            )}
            {support && <p className="flu-read__support">{support}</p>}
            {windowMessage && <Banner tone="warning">{windowMessage}</Banner>}
            <div className="flu-read__paper-head">
              <span className="flu-read__badge">Texto para Leitura</span>
              <span className="flu-read__calm">Leia em voz alta, com calma e atenção.</span>
            </div>
            <h1 className="flu-read__story">{current.title || 'Leitura'}</h1>
            <p className="flu-read__meta">{wordCount} {wordCount === 1 ? 'palavra' : 'palavras'}</p>
            <div className="flu-read__body">
              {(paragraphs.length ? paragraphs : ['Leia o texto em voz alta.']).map((paragraph, index) => (
                <p key={`${index}-${paragraph}`}>{paragraph}</p>
              ))}
            </div>
          </section>

          <aside className="card flu-read__rec">
            {recording && <p className="flu-read__rec-status">Gravando áudio</p>}
            {!recording && !sending && <p className="flu-read__rec-status flu-read__rec-status--idle">Pronto para ler</p>}
            {sending && <p className="flu-read__rec-status flu-read__rec-status--idle">Enviando</p>}

            {showTimer && (
              <div className="flu-read__remain" aria-live="polite">
                <p className="flu-read__remain-clock">({formatCaptureClock(recording || sending ? remaining : READING_TARGET_S)})</p>
                <p className="flu-read__remain-note">
                  Tempo restante: {recording || sending ? remaining : READING_TARGET_S}s de {READING_TARGET_S}s
                </p>
              </div>
            )}

            <div className="flu-read__listen">
              <CaptureWave stream={micStream} active={recording} />
              <p>{recording ? 'Microfone captando voz...' : 'O microfone liga quando você começar.'}</p>
            </div>

            {recording && (
              <p className="flu-read__mic">
                {micStatusLabel(micLabel)}
              </p>
            )}

            {recording && seconds >= READING_TARGET_S && (
              <p className="flu-read__hint">{captureHint(seconds)}</p>
            )}

            <div className="flu-read__actions">
              {!recording && !sending && canRead && (
                <button className="flu-read__send" type="button" onClick={start}>
                  <span>{retry ? 'Ler de novo' : 'Começar a ler'}</span>
                  <small>Ligar o microfone e começar</small>
                </button>
              )}
              {recording && (
                <button className="flu-read__send" type="button" onClick={finishAndSend}>
                  <span>Parar e Enviar</span>
                  <small>Finalizar gravação</small>
                </button>
              )}
            </div>

            <p className="flu-read__tip">Dica: Fale bem próximo ao computador e evite barulhos ao seu redor.</p>
          </aside>
        </div>
      )}
    </div>
  )
}
