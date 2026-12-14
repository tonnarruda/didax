import { lazy, Suspense, useRef, useState } from 'react'

import * as scans from '../api/scans.js'
import { ACCEPT } from '../lib/scanSheets.js'
import { isNativeApp } from '../lib/native/platform.js'
import { pickSheetPhotos, takeSheetPhoto } from '../lib/native/camera.js'
// Câmera em rajada: só o app a carrega (a web nunca baixa este código).
const BurstCamera = lazy(() => import('../app/BurstCamera.jsx'))
import { Field, Modal, Spinner } from './ui.jsx'
import './ScanSheets.css'

const objective = (item) => item.type === 'mcq' || item.type === 'true_false'

/**
 * Envia fotos e PDFs das folhas com QR (SPEC-021 SC-10): abre o lote e manda
 * um arquivo por requisição, mostrando o progresso. Ao terminar, abre o lote.
 */
export default function ScanSheetsModal({ assessments = [], initialAssessmentId = '', onClose, onDone }) {
  const eligible = assessments.filter((a) => (a.items ?? []).some(objective))
  const [assessmentId, setAssessmentId] = useState(eligible.some((a) => a.id === initialAssessmentId) ? initialAssessmentId : '')
  const [files, setFiles] = useState([])
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)
  const ctrl = useRef(null)

  const add = (list) => {
    const next = Array.from(list || []).map((file) => ({ key: `${file.name}-${file.size}-${file.lastModified}-${Math.random()}`, file, state: 'waiting', message: '' }))
    setFiles((current) => [...current, ...next])
  }
  // App: câmera e galeria nativas. Cada toque em "Fotografar" é uma folha.
  const native = isNativeApp()
  const [burst, setBurst] = useState(false)
  const shoot = async (fn) => {
    setError(null)
    try {
      const got = await fn()
      add(Array.isArray(got) ? got : got ? [got] : [])
    } catch (err) {
      setError(err?.message || 'Não foi possível abrir a câmera.')
    }
  }
  const setRow = (key, patch) => setFiles((current) => current.map((row) => (row.key === key ? { ...row, ...patch } : row)))

  const send = async () => {
    setBusy(true)
    setError(null)
    ctrl.current = new AbortController()
    let batch
    try {
      batch = await scans.createBatch(assessmentId)
    } catch (err) {
      setError(err.userMessage || err.message)
      setBusy(false)
      return
    }
    for (const row of files) {
      if (row.state === 'sent') continue
      setRow(row.key, { state: 'sending', message: '' })
      try {
        const pages = await scans.uploadFile(batch.id, row.file, ctrl.current.signal)
        setRow(row.key, { state: 'sent', message: pages.length > 1 ? `${pages.length} páginas` : '' })
      } catch (err) {
        if (err?.name === 'AbortError') break
        setRow(row.key, { state: 'error', message: err.userMessage || err.message })
      }
    }
    setBusy(false)
    onDone(batch.id)
  }

  const total = files.length
  const sent = files.filter((f) => f.state === 'sent').length
  return (
    <Modal
      wide
      title="Ler folhas com QR"
      onClose={() => {
        if (busy) ctrl.current?.abort()
        else onClose()
      }}
      footer={(
        <>
          <button className="btn btn--ghost" type="button" onClick={() => (busy ? ctrl.current?.abort() : onClose())}>
            {busy ? 'Parar envio' : 'Cancelar'}
          </button>
          <button className="btn btn--primary" type="button" disabled={busy || !assessmentId || total === 0} onClick={send}>
            {busy ? <><Spinner /> Enviando {sent + 1} de {total}</> : 'Enviar e ler'}
          </button>
        </>
      )}
    >
      <div className="scan-sheets">
        {error && <p className="scan-sheets__warn" role="alert">{error}</p>}
        <Field label="Avaliação" htmlFor="scan-assessment" hint="Só aparecem avaliações com questões objetivas.">
          <select id="scan-assessment" className="module-select" value={assessmentId} disabled={busy} onChange={(e) => setAssessmentId(e.target.value)}>
            <option value="">Selecione…</option>
            {eligible.map((a) => <option key={a.id} value={a.id}>{a.title}</option>)}
          </select>
        </Field>
        {native ? (
          <div className="scan-sheets__camera">
            <button type="button" className="btn btn--primary" disabled={busy} onClick={() => setBurst(true)}>
              Fotografar folhas
            </button>
            <button type="button" className="btn btn--secondary" disabled={busy} onClick={() => shoot(takeSheetPhoto)}>
              Uma foto só
            </button>
            <button type="button" className="btn btn--secondary" disabled={busy} onClick={() => shoot(pickSheetPhotos)}>
              Escolher da galeria
            </button>
            <span className="module-list__meta">
              Em "Fotografar folhas" a câmera fica aberta: uma folha por clique, inteira e com os 4 quadrados pretos aparecendo. A ordem não importa: o QR diz de quem é cada folha.
            </span>
          </div>
        ) : (
          <label className={`scan-sheets__drop${busy ? ' is-disabled' : ''}`}>
            <input type="file" accept={ACCEPT} multiple disabled={busy} onChange={(e) => { add(e.target.files); e.target.value = '' }} />
            <strong>Arraste as fotos ou o PDF do scanner</strong>
            <span>Uma folha por foto, inteira e com os 4 quadrados pretos aparecendo. A ordem não importa: o QR diz de quem é cada folha.</span>
          </label>
        )}
        {total > 0 && (
          <ul className="scan-sheets__files" aria-live="polite">
            {files.map((row) => (
              <li key={row.key} className={`is-${row.state}`}>
                <span className="scan-sheets__file-name">{row.file.name}</span>
                <span className="module-list__meta">
                  {{ waiting: `${Math.max(1, Math.round(row.file.size / 1024))} KB`, sending: 'Enviando…', sent: row.message || 'Enviado', error: row.message }[row.state]}
                </span>
                {row.state === 'waiting' && !busy && (
                  <button type="button" className="btn btn--ghost" onClick={() => setFiles((current) => current.filter((f) => f.key !== row.key))}>Remover</button>
                )}
              </li>
            ))}
          </ul>
        )}
        <p className="module-list__meta">Leitura automática, sem custo de crédito de IA. Questões com marcação duvidosa ficam para você decidir.</p>
      </div>
      {burst && (
        <Suspense fallback={null}>
          <BurstCamera
            onCancel={() => setBurst(false)}
            onDone={(list) => {
              setBurst(false)
              add(list)
            }}
          />
        </Suspense>
      )}
    </Modal>
  )
}
