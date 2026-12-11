import { useState } from 'react'

import * as api from '../../api/literacy.js'
import { useAsync } from '../../hooks/useAsync.js'
import { ENEM_RUBRIC_ID, interventionApplyKind, localInputToISO, studentsLabel } from '../../lib/literacy.js'
import { Banner, Modal } from '../ui.jsx'

const TITLE = { redacao: 'Aplicar redação', enem: 'Aplicar simulado ENEM', leitura: 'Aplicar leitura' }

/**
 * Aplica uma atividade para a intervenção (D-23): a turma é a da intervenção;
 * o professor escolhe a proposta (ou o texto de leitura) da série e o prazo.
 * A redação vai só para quem está em acompanhamento; a leitura, para a turma
 * (o resultado de quem está no grupo entra na intervenção). Publicada, a
 * intervenção passa a "em andamento".
 */
export default function InterventionApplyDialog({ it, onClose, onApplied }) {
  const kind = interventionApplyKind(it.recommendation.competency)
  const reading = kind === 'leitura'
  const open = (it.progress ?? []).filter((p) => !p.concluded)
  const options = useAsync(
    (signal) => (reading ? api.listReadingTexts({ grade: it.class_grade }, signal) : api.listPrompts({ grade: it.class_grade, status: 'approved' }, signal)),
    { deps: [reading, it.class_grade] },
  )
  const items = (options.data?.items ?? []).filter((x) => reading || (kind === 'enem' ? x.rubric_id === ENEM_RUBRIC_ID : x.rubric_id !== ENEM_RUBRIC_ID))
  const [choice, setChoice] = useState('')
  const [due, setDue] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const submit = async () => {
    if (!choice) return
    setBusy(true)
    setError('')
    try {
      if (reading) {
        await api.createReadingActivity({ text_id: choice, kind: 'leitura', class_ids: [it.class_id], due_at: localInputToISO(due), publish: true, intervention_id: it.id })
      } else {
        await api.createActivity({
          prompt_id: choice,
          class_ids: [it.class_id],
          modes: ['digital', 'handwritten'],
          due_at: localInputToISO(due),
          allow_late: true,
          max_rewrites: 1,
          time_limit_minutes: kind === 'enem' ? 90 : 0,
          publish: true,
          intervention_id: it.id,
        })
      }
      onApplied()
    } catch (err) {
      setError(err.userMessage || err.message)
      setBusy(false)
    }
  }

  return (
    <Modal
      title={TITLE[kind]}
      onClose={busy ? () => {} : onClose}
      footer={
        <>
          <button type="button" className="btn btn--ghost" onClick={onClose} disabled={busy}>
            Cancelar
          </button>
          <button type="button" className="btn btn--primary" onClick={submit} disabled={busy || !choice}>
            {busy ? 'Publicando…' : 'Publicar para os alunos'}
          </button>
        </>
      }
    >
      <div className="lit-form">
        {error && <Banner tone="error">{error}</Banner>}
        <p className="lit-muted">
          {reading
            ? `A leitura vai para a turma ${it.class_name}; o resultado de ${studentsLabel(open.map((p) => p.name))} entra nesta intervenção.`
            : `Vai só para ${studentsLabel(open.map((p) => p.name))}, da turma ${it.class_name}.`}
        </p>
        <label className="field">
          <span className="field__label">{reading ? 'Texto' : 'Proposta'}</span>
          <select className="select" value={choice} onChange={(e) => setChoice(e.target.value)} disabled={options.loading}>
            <option value="">{options.loading ? 'Carregando…' : reading ? 'Escolha o texto' : 'Escolha a proposta'}</option>
            {items.map((x) => (
              <option key={x.id} value={x.id}>
                {x.title}
                {reading && x.word_count ? ` (${x.word_count} palavras)` : ''}
              </option>
            ))}
          </select>
          {!options.loading && items.length === 0 && (
            <span className="field__hint">
              {reading ? 'Nenhum texto desta série na biblioteca.' : 'Nenhuma proposta aprovada desta série. Crie uma em Letramento › Propostas.'}
            </span>
          )}
        </label>
        <label className="field">
          <span className="field__label">Prazo (opcional)</span>
          <input className="input" type="datetime-local" value={due} onChange={(e) => setDue(e.target.value)} />
        </label>
      </div>
    </Modal>
  )
}
