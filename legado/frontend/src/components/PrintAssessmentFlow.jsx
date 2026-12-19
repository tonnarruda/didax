import { useState } from 'react'

import * as assessments from '../api/assessments.js'
import { listClasses } from '../api/classes.js'
import { useAsync } from '../hooks/useAsync.js'
import AnswerSheetsModal from './AnswerSheetsModal.jsx'
import ExportExamModal from './ExportExamModal.jsx'

/**
 * Imprimir uma avaliação fora do editor (a ação "Imprimir" da lista): o mesmo
 * modal do editor, com as turmas, o download e o "Embaralhar por aluno", que
 * salva na hora. `onChanged` avisa a lista para recarregar depois de mudar o
 * embaralhamento.
 */
export default function PrintAssessmentFlow({ assessment, canEdit = false, onClose, onChanged }) {
  const { data: classes } = useAsync((signal) => listClasses(signal))
  const classItems = classes?.items ?? []
  const [current, setCurrent] = useState(assessment)
  const [busy, setBusy] = useState(false)
  const [shuffleBusy, setShuffleBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)
  const [sheetsOpen, setSheetsOpen] = useState(false)

  const download = async (format, options) => {
    setBusy(true)
    setFeedback(null)
    try {
      await assessments.exportAssessment(current.id, format, options)
      const text = format === 'docx'
        ? 'Prova baixada em DOCX.'
        : options.with_sheets ? 'Prova baixada com a folha de resposta de cada aluno.' : 'Prova baixada em PDF.'
      setFeedback({ tone: 'success', text })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const changeShuffle = async (value) => {
    setShuffleBusy(true)
    setFeedback(null)
    try {
      const updated = await assessments.update(current.id, { shuffle_items: value })
      setCurrent((c) => ({ ...c, shuffle_items: Boolean(updated.shuffle_items) }))
      onChanged?.()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setShuffleBusy(false)
    }
  }

  if (sheetsOpen) {
    return <AnswerSheetsModal assessment={current} classes={classItems} onClose={onClose} />
  }
  return (
    <ExportExamModal
      // Remonta quando as turmas chegam: o modo "caderno" depende delas.
      key={classes ? 'ready' : 'loading'}
      assessment={current}
      classes={classItems}
      busy={busy}
      onClose={() => {
        if (!busy) onClose()
      }}
      onOpenSheets={() => {
        if (busy) return
        setFeedback(null)
        setSheetsOpen(true)
      }}
      onShuffleChange={canEdit ? changeShuffle : undefined}
      shuffleBusy={shuffleBusy}
      onDownloadDocx={(options) => download('docx', options)}
      onDownloadPdf={(options) => download('pdf', options)}
      feedback={feedback}
      onDismissFeedback={() => setFeedback(null)}
    />
  )
}
