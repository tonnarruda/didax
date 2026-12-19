import { useEffect, useMemo, useRef, useState } from 'react'

import * as api from '../../api/literacy.js'
import { addFiles, filesLabel, isPdf, removeFile } from '../../lib/handwriting.js'
import { useConfirm } from '../Confirm.jsx'
import { Banner } from '../ui.jsx'
import { HandwritingPages } from './TranscriptionCheck.jsx'
import './Handwriting.css'

/**
 * Envio da redação escrita no papel (SPEC-023 MS-01..04): tirar foto ou
 * escolher fotos/PDF, conferir as páginas e enviar para correção num passo só.
 * O servidor faz a checagem técnica (foto escura, resolução) e converte o PDF
 * em páginas.
 */
export default function HandwritingUpload({ submission, young = false, onDone }) {
  const confirm = useConfirm()
  const [files, setFiles] = useState([])
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [replacing, setReplacing] = useState(false)
  const camera = useRef(null)
  const picker = useRef(null)
  const uploaded = submission.input_type === 'handwritten' && submission.file_count > 0 && !replacing
  const previews = useMemo(() => files.map((f) => (isPdf(f) ? null : URL.createObjectURL(f))), [files])
  useEffect(() => () => previews.forEach((u) => u && URL.revokeObjectURL(u)), [previews])

  const pick = (list) => {
    const r = addFiles(files, [...list])
    setFiles(r.files)
    setError(r.error)
  }
  const send = async () => {
    const ok = await confirm({
      title: young ? 'Enviar as fotos da sua redação?' : 'Enviar para correção?',
      message: 'Depois de enviar, não dá para trocar as fotos. Confira se dá para ler todas as páginas.',
      confirmLabel: 'Enviar',
    })
    if (!ok) return
    setBusy(true)
    setError('')
    try {
      if (files.length) await api.uploadHandwriting(submission.id, files)
      await api.submitSubmission(submission.id)
      setFiles([])
      setReplacing(false)
      await onDone?.('Fotos entregues! O professor vai corrigir e publicar o feedback; você recebe um aviso quando sair.')
    } catch (err) {
      setError(err.userMessage || err.message)
    } finally {
      setBusy(false)
    }
  }

  if (uploaded && !files.length) {
    return (
      <section className="hw" aria-labelledby="hw-title">
        <h2 id="hw-title" className="hw__title">
          Páginas recebidas
        </h2>
        {error && <Banner tone="error">{error}</Banner>}
        <HandwritingPages submissionId={submission.id} count={submission.file_count} />
        <div className="hw__actions">
          <button type="button" className="btn btn--primary hw__send" onClick={send} disabled={busy}>
            {busy ? 'Enviando…' : 'Enviar para correção'}
          </button>
          <button type="button" className="btn btn--ghost" onClick={() => setReplacing(true)} disabled={busy}>
            Trocar as fotos
          </button>
        </div>
      </section>
    )
  }

  return (
    <section className="hw" aria-labelledby="hw-title">
      <h2 id="hw-title" className="hw__title">
        Envie a foto da sua redação
      </h2>
      <ul className="hw__tips">
        <li>Uma foto por página, de cima, com a folha inteira aparecendo.</li>
        <li>Boa luz e sem sombra em cima do texto.</li>
        <li>Até 4 fotos (JPEG ou PNG) ou um PDF.</li>
      </ul>
      {error && <Banner tone="error">{error}</Banner>}
      <input
        ref={camera}
        className="hw__input"
        type="file"
        accept="image/jpeg,image/png"
        capture="environment"
        onChange={(e) => (pick(e.target.files), (e.target.value = ''))}
        tabIndex={-1}
        aria-hidden="true"
      />
      <input
        ref={picker}
        className="hw__input"
        type="file"
        accept="image/jpeg,image/png,application/pdf"
        multiple
        onChange={(e) => (pick(e.target.files), (e.target.value = ''))}
        tabIndex={-1}
        aria-hidden="true"
      />
      {files.length > 0 && (
        <ol className="hw__files" aria-label="Páginas escolhidas">
          {files.map((f, i) => (
            <li key={`${f.name}-${i}`} className="hw__file">
              {previews[i] ? <img src={previews[i]} alt={`Página ${i + 1}`} className="hw__thumb" /> : <span className="hw__pdf">PDF</span>}
              <span className="hw__file-name">{isPdf(f) ? f.name : `Página ${i + 1}`}</span>
              <button type="button" className="btn btn--subtle hw__remove" onClick={() => setFiles(removeFile(files, i))} aria-label={`Remover ${isPdf(f) ? f.name : `página ${i + 1}`}`}>
                Remover
              </button>
            </li>
          ))}
        </ol>
      )}
      <div className="hw__pickers">
        <button type="button" className="btn btn--ghost hw__camera" onClick={() => camera.current?.click()} disabled={busy || files.some(isPdf) || files.length >= 4}>
          {files.length ? 'Tirar outra foto' : 'Tirar foto'}
        </button>
        <button type="button" className="btn btn--ghost" onClick={() => picker.current?.click()} disabled={busy || files.some(isPdf) || files.length >= 4}>
          {files.length ? 'Adicionar página' : 'Escolher fotos ou PDF'}
        </button>
      </div>
      {files.length > 0 && (
        <div className="hw__actions">
          <button type="button" className="btn btn--primary hw__send" onClick={send} disabled={busy}>
            {busy ? 'Enviando…' : `Enviar para correção (${filesLabel(files)})`}
          </button>
          {replacing && (
            <button type="button" className="btn btn--ghost" onClick={() => (setFiles([]), setReplacing(false))} disabled={busy}>
              Cancelar troca
            </button>
          )}
        </div>
      )}
    </section>
  )
}

/** As fotos que o aluno enviou, para conferir depois do envio. */
export function SentPages({ submission }) {
  if (submission.input_type !== 'handwritten' || !submission.file_count) return null
  return (
    <details className="lit-details hw-sent">
      <summary>
        Ver as fotos que você enviou ({submission.file_count} {submission.file_count === 1 ? 'página' : 'páginas'})
      </summary>
      <HandwritingPages submissionId={submission.id} count={submission.file_count} />
    </details>
  )
}
