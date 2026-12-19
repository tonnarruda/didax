import { useEffect, useState } from 'react'

import * as api from '../../api/literacy.js'
import { Banner } from '../ui.jsx'

/** Imagens do manuscrito, carregadas com autenticação. */
export function HandwritingPages({ submissionId, count }) {
  const [urls, setUrls] = useState([])
  useEffect(() => {
    let live = true
    const made = []
    Promise.all(Array.from({ length: count }, (_, i) => api.handwritingPageURL(submissionId, i + 1).catch(() => null))).then((list) => {
      made.push(...list.filter(Boolean))
      if (live) setUrls(list)
    })
    return () => {
      live = false
      made.forEach((u) => URL.revokeObjectURL(u))
    }
  }, [submissionId, count])
  return (
    <div className="lit-pages">
      {urls.map((u, i) =>
        u ? <img key={i} src={u} alt={`Página ${i + 1} da redação manuscrita`} className="lit-page" /> : <p key={i} className="lit-muted">Página {i + 1} indisponível.</p>,
      )}
    </div>
  )
}

/**
 * Conferência da transcrição (SPEC-023 MS-20, MS-21): a imagem ao lado do
 * texto lido. Corrija só o que a leitura errou; o texto do aluno não deve ser
 * melhorado aqui (a diferença fica visível para o professor).
 */
export default function TranscriptionCheck({ submission, onDone }) {
  const [text, setText] = useState(submission.transcription || '')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const confirm = async () => {
    setBusy(true)
    setError('')
    try {
      await api.validateTranscription(submission.id, text)
      await onDone?.()
    } catch (err) {
      setError(err.userMessage || err.message)
    } finally {
      setBusy(false)
    }
  }
  return (
    <section className="lit-crit" aria-label="Conferir transcrição">
      <h2 className="lit-h3">Confira a leitura da redação</h2>
      <p className="lit-muted">
        Compare com a foto e corrija só o que foi lido errado. Trechos que a leitura não entendeu aparecem como [ilegível]. Não melhore o texto: a correção avalia o que foi escrito.
      </p>
      {error && <Banner tone="error">{error}</Banner>}
      <div className="lit-review">
        <HandwritingPages submissionId={submission.id} count={submission.file_count} />
        <label className="field">
          <span className="field__label">Texto lido</span>
          <textarea className="textarea lit-editor__area" value={text} onChange={(e) => setText(e.target.value)} rows={16} />
        </label>
      </div>
      <div className="lit-actions">
        <button type="button" className="btn btn--primary" onClick={confirm} disabled={busy}>
          {busy ? 'Enviando…' : 'Confirmar e mandar para correção'}
        </button>
      </div>
    </section>
  )
}
