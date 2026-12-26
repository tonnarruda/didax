import { useState } from 'react'

import * as api from '../../api/literacy.js'
import { useAsync } from '../../hooks/useAsync.js'
import { percent } from '../../lib/literacy.js'
import { VERSION_CAUSE, VERSION_STATUS } from '../../lib/readingReview.js'
import { PanelError, PanelLoading } from '../PanelState.jsx'
import { Chip } from '../ui.jsx'
import PartReading from './PartReading.jsx'
import ReadingDiagnosis from './ReadingDiagnosis.jsx'
import { PartAnalysis, PartMetrics, PartReliability, partLabel } from './ReadingParts.jsx'

const day = (iso) => new Date(iso).toLocaleString('pt-BR', { dateStyle: 'short', timeStyle: 'short' })

/** Versões anteriores da leitura, só para consulta (PRD FL-001 §6.3). */
export default function ReadingVersions({ attempt }) {
  const [open, setOpen] = useState(null)
  if (!attempt.versions?.length) return null
  return (
    <section className="lit-crit" aria-label="Versões anteriores">
      <h3 className="lit-h3">Versões anteriores</h3>
      <ul className="lit-versions">
        {[...attempt.versions].reverse().map((v) => (
          <li key={v.number}>
            <div className="lit-versions__row">
              <div>
                <p>
                  <strong>Versão {v.number}</strong> · {VERSION_STATUS[v.status] ?? v.status}
                  {v.words_per_minute != null && ` · ${v.words_per_minute} palavras/min · precisão ${percent(v.accuracy)}`}
                </p>
                <p className="lit-muted">
                  Substituída em {day(v.at)} por {VERSION_CAUSE[v.cause] ?? v.cause}
                  {v.reason && `. Motivo: “${v.reason}”`}
                </p>
              </div>
              <button type="button" className="btn btn--subtle" aria-expanded={open === v.number} onClick={() => setOpen(open === v.number ? null : v.number)}>
                {open === v.number ? 'Fechar' : 'Ver'}
                <span className="sr-only"> versão {v.number}</span>
              </button>
            </div>
            {open === v.number && <VersionDetail attemptId={attempt.id} number={v.number} />}
          </li>
        ))}
      </ul>
    </section>
  )
}

function VersionDetail({ attemptId, number }) {
  const { data, error, reload } = useAsync((signal) => api.getReadingVersion(attemptId, number, signal), { deps: [attemptId, number] })
  if (error) return <PanelError error={error} onRetry={reload} />
  if (!data) return <PanelLoading rows={2} label="Abrindo a versão…" />
  const parts = data.attempt.parts.map((p) => (
    <div key={p.part} className="lit-versions__part">
      <h4 className="field__label">{partLabel(p.part)}</h4>
      {p.recorded && <PartReading attemptId={attemptId} part={p} version={number} />}
      <PartMetrics part={p} />
      <PartReliability part={p} />
      <PartAnalysis analysis={p.analysis} />
      {p.adjusted && <Chip tone="amber">Contagem ajustada pelo professor</Chip>}
      {p.words_reviewed && <Chip tone="amber">Palavras corrigidas pelo professor</Chip>}
    </div>
  ))
  return (
    <>
      <ReadingDiagnosis attempt={data.attempt} />
      {parts}
    </>
  )
}
