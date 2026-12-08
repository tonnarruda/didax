import { useState } from 'react'

import * as scans from '../api/scans.js'
import { Field, Modal, ModalFeedback, Spinner } from './ui.jsx'
import './ScanSheets.css'

const objective = (item) => item.type === 'mcq' || item.type === 'true_false'

/**
 * Baixa as folhas de resposta com QR de uma turma (SPEC-021 SC-01). A folha
 * de cada aluno é a mesma a cada download: reimprimir uma folha perdida não
 * invalida as outras.
 */
export default function AnswerSheetsModal({ assessment, classes = [], onClose }) {
  const options = classes.filter((c) => (assessment.class_ids ?? []).includes(c.id))
  const [classId, setClassId] = useState(options.length === 1 ? options[0].id : '')
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)
  const items = assessment.items ?? []
  const objectiveCount = items.filter(objective).length
  const open = items.map((item, i) => (objective(item) ? null : i + 1)).filter(Boolean)

  const download = async () => {
    setBusy(true)
    setFeedback(null)
    try {
      await scans.downloadSheets(assessment.id, classId)
      setFeedback({ tone: 'success', text: 'Folhas baixadas. Imprima uma por aluno.' })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const blocked = objectiveCount === 0 || options.length === 0
  return (
    <Modal
      title="Folhas de resposta"
      onClose={() => !busy && onClose()}
      footer={(
        <>
          <button className="btn btn--ghost" type="button" disabled={busy} onClick={onClose}>Fechar</button>
          <button className="btn btn--primary" type="button" disabled={busy || blocked || !classId} onClick={download}>
            {busy ? <Spinner /> : null} Baixar folhas
          </button>
        </>
      )}
    >
      <div className="scan-sheets">
        <ModalFeedback feedback={feedback} onDismiss={() => setFeedback(null)} />
        <ol className="scan-sheets__how">
          <li>Baixe e imprima: uma folha por aluno, com o nome e um QR Code.</li>
          <li>Aplique a prova; o aluno pinta as bolhas na folha.</li>
          <li>Em <strong>Correções → Ler folhas com QR</strong>, envie as fotos ou o PDF do scanner: o Didax reconhece o aluno e lança a nota.</li>
        </ol>
        {objectiveCount === 0 && (
          <p className="scan-sheets__warn" role="alert">A folha só tem bolhas para questões objetivas, e esta avaliação não tem nenhuma.</p>
        )}
        {options.length === 0 && objectiveCount > 0 && (
          <p className="scan-sheets__warn" role="alert">Vincule uma turma à avaliação e salve antes de gerar as folhas.</p>
        )}
        {options.length > 1 && (
          <Field label="Turma" htmlFor="sheets-class">
            <select id="sheets-class" className="module-select" value={classId} onChange={(e) => setClassId(e.target.value)}>
              <option value="">Selecione…</option>
              {options.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
            </select>
          </Field>
        )}
        {objectiveCount > 0 && (
          <p className="module-list__meta">
            {objectiveCount} {objectiveCount === 1 ? 'questão objetiva na folha' : 'questões objetivas na folha'}
            {open.length > 0 && ` · ${open.length === 1 ? 'a discursiva' : 'as discursivas'} (${open.join(', ')}) ${open.length === 1 ? 'fica' : 'ficam'} fora e você corrige depois`}
          </p>
        )}
        <p className="module-list__meta">Se mudar as questões depois de imprimir, baixe as folhas de novo: as antigas deixam de ser aceitas.</p>
      </div>
    </Modal>
  )
}
