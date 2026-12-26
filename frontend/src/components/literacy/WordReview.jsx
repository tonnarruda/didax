import { useState } from 'react'

import { bareWord, editsToSend, incomplete, preview, wordOptions } from '../../lib/readingReview.js'

/**
 * Correção por palavra (PRD FL-001 §6.2): o professor toca na palavra, diz o
 * que ouviu e salva tudo de uma vez, com um motivo.
 */
export default function WordReview({ alignment, busy, onListen, onSave, onCancel }) {
  const [edits, setEdits] = useState({})
  const [at, setAt] = useState(null)
  const [reason, setReason] = useState('')
  const pending = editsToSend(alignment, edits)
  const current = at == null ? null : alignment[at]
  // Dúvida de acento abre sem marcação: "Leu certo" já marcado não daria para confirmar.
  const edit = at == null ? null : (edits[at] ?? { op: current.accent_doubt ? '' : current.op, read: bareWord(current.read) })
  const change = (next) => setEdits({ ...edits, [at]: { ...edit, ...next } })

  return (
    <div className="lit-word-review">
      <p className="lit-muted">Toque na palavra que precisa de correção.</p>
      <div className="lit-words" role="group" aria-label="Palavras da leitura">
        {alignment.map((word, i) => {
          const w = preview(word, edits[i])
          const label = wordOptions(word).find(([v]) => v === w.op)?.[1]
          return (
            <button
              key={i}
              type="button"
              className={`lit-w lit-w--button lit-w--${w.op}${w.accent_doubt ? ' lit-w--accent' : ''}`}
              aria-pressed={at === i}
              aria-label={`${word.ref || word.read}: ${label}${w.accent_doubt ? ', confira o acento' : ''}`}
              onClick={() => setAt(i)}
            >
              {word.ref || word.read}
            </button>
          )
        })}
      </div>
      {current && (
        <fieldset className="lit-fieldset">
          <legend className="field__label">
            {current.ref ? `Texto: “${current.ref}”` : `Palavra a mais: “${current.read}”`}
            {current.ref && current.read ? ` · o sistema ouviu “${current.read}”` : ''}
          </legend>
          {onListen && (
            <button type="button" className="btn btn--ghost lit-listen__again" onClick={() => onListen(at)}>
              Ouvir o trecho
            </button>
          )}
          {wordOptions(current).map(([value, label]) => (
            <label key={value} className="lit-check">
              <input type="radio" name="word-op" checked={edit.op === value} onChange={() => change({ op: value })} />
              <span>{label}</span>
            </label>
          ))}
          {edit.op === 'substituicao' && (
            <label className="field">
              <span className="field__label">O que o aluno leu</span>
              <input className="input" maxLength={60} value={edit.read} onChange={(e) => change({ read: e.target.value })} />
            </label>
          )}
        </fieldset>
      )}
      <label className="field">
        <span className="field__label">Motivo</span>
        <input className="input" value={reason} onChange={(e) => setReason(e.target.value)} />
      </label>
      <div className="lit-actions">
        <button type="button" className="btn btn--primary" disabled={busy || !pending.length || incomplete(edits) || !reason.trim()} onClick={() => onSave(pending, reason)}>
          {pending.length ? `Salvar ${pending.length} ${pending.length === 1 ? 'correção' : 'correções'}` : 'Salvar correções'}
        </button>
        <button type="button" className="btn btn--ghost" disabled={busy} onClick={onCancel}>
          Cancelar
        </button>
      </div>
    </div>
  )
}
