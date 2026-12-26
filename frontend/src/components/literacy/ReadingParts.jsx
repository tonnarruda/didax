import { PROSODY_LABEL, READING_PART_LABEL, percent } from '../../lib/literacy.js'
import { Chip } from '../ui.jsx'

/** Texto com cada palavra marcada pelo alinhamento, só para ler (a escola usa PartReading). */
export function AlignedWords({ alignment }) {
  return (
    <p className="lit-words">
      {alignment.map((a, i) => {
        const word = !a.ref ? a.read : a.ref
        const accent = a.accent_doubt ? `confira o acento: o sistema ouviu “${a.read}”` : undefined
        const pause = a.hesitation ? 'pausa longa antes desta palavra' : undefined
        const what = a.op === 'substituicao' ? `leu “${a.read}”` : a.op === 'omissao' ? 'pulou' : a.op === 'adicao' ? 'acrescentou' : a.op === 'repeticao' ? 'repetiu' : a.op === 'autocorrecao' ? 'tentou e se corrigiu' : undefined
        const title = [accent, what, pause].filter(Boolean).join('; ') || undefined
        return (
          <span key={i}>
            {pause && (
              <span className="lit-w__pause" aria-hidden="true">
                ⏸
              </span>
            )}
            <span className={`lit-w lit-w--${a.op}${a.low_recognition ? ' lit-w--low' : ''}${accent ? ' lit-w--accent' : ''}`} title={title}>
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
          <span className="lit-metric__label">{part.prosody_adjusted ? 'expressividade (avaliada pelo professor)' : 'expressividade (estimativa)'}</span>
        </div>
      )}
    </div>
  )
}

const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`

/** Confiança da análise e o que não é erro: repetições, autocorreções e pausas (só para a escola). */
export function PartReliability({ part }) {
  if (!part.confidence) return null
  const { score, level } = part.confidence
  const seen = [
    part.repetitions > 0 && plural(part.repetitions, 'repetição', 'repetições'),
    part.self_corrections > 0 && plural(part.self_corrections, 'autocorreção', 'autocorreções'),
    part.hesitations > 0 && plural(part.hesitations, 'pausa longa', 'pausas longas'),
  ].filter(Boolean)
  return (
    <p className="lit-reliability">
      <Chip tone={level === 'baixa' ? 'amber' : level === 'alta' ? 'teal' : 'neutral'}>Confiança da análise: {score} de 100</Chip>
      {seen.length > 0 && <span className="lit-muted">Não contam como erro: {seen.join(', ')}.</span>}
    </p>
  )
}

/** Como a parte foi medida (só para a escola): transcrição original, modelo e versão. */
export function PartAnalysis({ analysis }) {
  if (!analysis?.model) return null
  return (
    <details className="lit-details">
      <summary>Transcrição automática</summary>
      <p className="lit-text">{analysis.transcript || 'O reconhecedor não devolveu a transcrição.'}</p>
      <p className="lit-muted">
        Modelo {analysis.model} · regra de medição {analysis.version}
      </p>
    </details>
  )
}

export const partLabel = (p) => READING_PART_LABEL[p] ?? p
