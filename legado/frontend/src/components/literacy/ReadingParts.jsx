import { PROSODY_LABEL, READING_PART_LABEL, percent } from '../../lib/literacy.js'

/** Texto com cada palavra marcada pelo alinhamento (correta, troca, omissão, adição). */
export function AlignedWords({ alignment }) {
  return (
    <p className="lit-words">
      {alignment.map((a, i) => {
        const word = a.op === 'adicao' ? a.read : a.ref
        const title = a.op === 'substituicao' ? `leu “${a.read}”` : a.op === 'omissao' ? 'pulou' : a.op === 'adicao' ? 'acrescentou' : undefined
        return (
          <span key={i}>
            <span className={`lit-w lit-w--${a.op}${a.low_recognition ? ' lit-w--low' : ''}`} title={title}>
              {word}
            </span>{' '}
          </span>
        )
      })}
    </p>
  )
}

/** Indicadores de uma parte (PRD §5.4). */
export function PartMetrics({ part }) {
  if (!part.measured || part.words_per_minute == null) return null
  return (
    <div className="lit-metrics">
      <div className="lit-metric">
        <span className="lit-metric__value">{part.words_per_minute}</span>
        <span className="lit-metric__label">palavras corretas por minuto</span>
      </div>
      <div className="lit-metric">
        <span className="lit-metric__value">{percent(part.accuracy)}</span>
        <span className="lit-metric__label">precisão</span>
      </div>
      <div className="lit-metric">
        <span className="lit-metric__value">
          {part.correct_words} / {part.omissions} / {part.substitutions}
        </span>
        <span className="lit-metric__label">corretas / omissões / trocas</span>
      </div>
      {part.part === 'texto' && (
        <div className="lit-metric">
          <span className="lit-metric__value">{PROSODY_LABEL[part.prosody_label] ?? '—'}</span>
          <span className="lit-metric__label">expressividade (estimativa)</span>
        </div>
      )}
    </div>
  )
}

export const partLabel = (p) => READING_PART_LABEL[p] ?? p
