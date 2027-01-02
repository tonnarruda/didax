import { useState } from 'react'
import { Link } from 'react-router-dom'

import { CLASSES_FLAGGED } from '../../lib/indicatorTerms.js'
import { levelInfo, lowEvidence } from '../../lib/management.js'
import { PanelError, PanelLoading } from '../PanelState.jsx'
import './Radar.css'

const ROWS = 5

/** Turmas com alerta de nota ou habilidade em dificuldade, para a gestão. */
export default function ClassAlerts({ rows, school, radarOn, href }) {
  const [all, setAll] = useState(false)
  const shown = all ? rows : rows.slice(0, ROWS)
  return (
    <section className="pe-card rd-panel" aria-labelledby="rd-classes" aria-busy={school.loading} data-testid="mgmt-risks">
      <h2 className="rd-title" id="rd-classes">{CLASSES_FLAGGED}</h2>
      {school.loading && !school.data && <PanelLoading rows={3} label="Carregando as turmas" />}
      {school.error && !school.data && <PanelError error={school.error} onRetry={school.reload} />}
      {school.data && rows.length === 0 && (
        <p className="rd-muted">{school.data?.empty ? 'Ainda não há notas neste período. As turmas aparecem quando as avaliações forem corrigidas.' : 'Nenhuma turma com alerta ou dificuldade agora.'}</p>
      )}
      {shown.length > 0 && (
        <ul className="rd-rows">
          {shown.map((r) => {
            const lv = r.level ? levelInfo(r.level) : null
            return (
              <li key={r.classId} className="rd-row rd-class" data-testid={`risk-${r.classId}`}>
                <span className="rd-row__main">
                  <span className="rd-class__name">
                    <strong>{r.className}</strong>
                    {lv && <span className={`pe-tag pe-tag--${lv.tone === 'bad' ? 'negative' : 'warning'}`}>{lv.label}</span>}
                  </span>
                  <span>{r.reason}</span>
                  {r.note && <span className="rd-class__note">{r.note}</span>}
                </span>
                <Link className="pe-btn pe-btn--secondary" aria-label={`Ver a turma ${r.className}`}
                  to={href(radarOn ? `/radar/diagnostico?visao=turma&turma=${encodeURIComponent(r.classId)}` : `/relatorios?turma=${encodeURIComponent(r.classId)}`)}>Ver turma</Link>
              </li>
            )
          })}
        </ul>
      )}
      {rows.length > ROWS && <button type="button" className="rd-more" aria-expanded={all} onClick={() => setAll(!all)}>{all ? 'Ver menos' : `Ver as ${rows.length} turmas`}</button>}
      {school.data && !school.data.empty && lowEvidence(school.data) && <p className="rd-muted">Poucas avaliações neste período: turma fora da lista pode só não ter sido avaliada o bastante.</p>}
    </section>
  )
}
