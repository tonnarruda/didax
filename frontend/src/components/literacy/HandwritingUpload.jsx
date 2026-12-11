import { useState } from 'react'

import * as api from '../../api/literacy.js'
import { Banner } from '../ui.jsx'

/**
 * Envio da redação manuscrita (SPEC-023 MS-01..04): até 4 fotos JPEG ou PNG,
 * ou um PDF. A checagem técnica (resolução, foto escura) é do servidor; aqui
 * vão as dicas de como fotografar e o envio para leitura.
 */
export default function HandwritingUpload({ submission, onDone }) {
  const [files, setFiles] = useState([])
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const uploaded = submission.file_count > 0 && submission.input_type === 'handwritten'

  const send = async () => {
    setBusy(true)
    setError('')
    try {
      await api.uploadHandwriting(submission.id, files)
      setFiles([])
      await onDone?.()
    } catch (err) {
      setError(err.userMessage || err.message)
    } finally {
      setBusy(false)
    }
  }
  const submit = async () => {
    setBusy(true)
    setError('')
    try {
      await api.submitSubmission(submission.id)
      await onDone?.()
    } catch (err) {
      setError(err.userMessage || err.message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <section className="lit-crit" aria-label="Enviar redação no papel">
      <h2 className="lit-h3">Escreveu no papel?</h2>
      <p className="lit-muted">
        Fotografe cada página de cima, com boa luz, a folha inteira na tela e sem sombra. Até 4 fotos (JPEG ou PNG) ou um PDF.
      </p>
      {error && <Banner tone="error">{error}</Banner>}
      <label className="field">
        <span className="field__label">Fotos ou PDF</span>
        <input
          className="input"
          type="file"
          accept="image/jpeg,image/png,application/pdf"
          capture="environment"
          multiple
          onChange={(e) => setFiles([...e.target.files].slice(0, 4))}
        />
      </label>
      {files.length > 0 && (
        <button type="button" className="btn btn--ghost" onClick={send} disabled={busy}>
          {busy ? 'Enviando…' : `Enviar ${files.length} ${files.length === 1 ? 'arquivo' : 'arquivos'}`}
        </button>
      )}
      {uploaded && (
        <div className="lit-actions">
          <span className="lit-muted">
            {submission.file_count} {submission.file_count === 1 ? 'página recebida' : 'páginas recebidas'}.
          </span>
          <button type="button" className="btn btn--primary" onClick={submit} disabled={busy}>
            Enviar para correção
          </button>
        </div>
      )}
    </section>
  )
}
