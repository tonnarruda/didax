import { useEffect, useRef, useState } from 'react'

/**
 * Gravador da leitura em voz alta (SPEC-023 FL-03): pede o microfone, grava
 * até `limit` segundos, mostra o tempo e devolve o áudio para conferir antes
 * de enviar.
 */
export default function AudioRecorder({ limit, onRecorded, disabled }) {
  const [state, setState] = useState('idle')
  const [seconds, setSeconds] = useState(0)
  const [url, setUrl] = useState('')
  const [error, setError] = useState('')
  const rec = useRef(null)
  const chunks = useRef([])
  const started = useRef(0)
  const timer = useRef(null)

  useEffect(() => () => {
    clearInterval(timer.current)
    if (url) URL.revokeObjectURL(url)
    rec.current?.stream?.getTracks().forEach((t) => t.stop())
  }, [url])

  const stop = () => {
    clearInterval(timer.current)
    if (rec.current && rec.current.state !== 'inactive') rec.current.stop()
  }

  const start = async () => {
    setError('')
    try {
      const stream = await navigator.mediaDevices.getUserMedia({ audio: true })
      const mr = new MediaRecorder(stream)
      chunks.current = []
      mr.ondataavailable = (e) => e.data.size && chunks.current.push(e.data)
      mr.onstop = () => {
        stream.getTracks().forEach((t) => t.stop())
        const blob = new Blob(chunks.current, { type: mr.mimeType || 'audio/webm' })
        const secs = Math.min(limit, Math.max(1, Math.round((Date.now() - started.current) / 100) / 10))
        setUrl(URL.createObjectURL(blob))
        setState('done')
        onRecorded(blob, secs)
      }
      rec.current = mr
      started.current = Date.now()
      setSeconds(0)
      mr.start()
      setState('recording')
      timer.current = setInterval(() => {
        const s = Math.floor((Date.now() - started.current) / 1000)
        setSeconds(s)
        if (s >= limit) stop()
      }, 250)
    } catch {
      setError('Não foi possível usar o microfone. Autorize o acesso no navegador e tente de novo.')
    }
  }

  return (
    <div className="lit-recorder">
      {error && (
        <p className="lit-errors" role="alert">
          {error}
        </p>
      )}
      {state === 'recording' ? (
        <button type="button" className="btn btn--primary" onClick={stop}>
          Parar ({seconds}s de {limit}s)
        </button>
      ) : (
        <button type="button" className="btn btn--ghost" onClick={start} disabled={disabled}>
          {state === 'done' ? 'Gravar de novo' : 'Começar a gravar'}
        </button>
      )}
      {url && state === 'done' && <audio controls src={url} className="lit-audio" />}
    </div>
  )
}
