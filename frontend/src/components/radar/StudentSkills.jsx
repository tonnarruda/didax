import { historyText, isFlagged, pct } from '../../lib/diagnosis.js'
import { skillNote } from '../../lib/radar.js'
import { PanelEmpty } from '../PanelState.jsx'
import StatusPill from './StatusPill.jsx'
import '../../pages/DiagnosisPage.css'

/** As habilidades de um aluno: as que pedem ajuda à vista, as outras fechadas. */
export default function StudentSkills({ student, onSkill, onInvestigate }) {
  if (!student || student.skills.length === 0) return <PanelEmpty message="Nenhuma avaliação corrigida com habilidade BNCC para este aluno." />
  const main = student.skills.filter((s) => isFlagged(s.status) || s.needs_investigation)
  const rest = student.skills.filter((s) => !main.includes(s))
  const row = (s) => (
    <li key={s.skill_code} className="dg-item">
      <button type="button" className="dg-row" onClick={() => onSkill(s.skill_code)} aria-label={`${s.skill_code}: ver as questões`}>
        <span className="dg-row__main">
          <strong>{s.skill_code}</strong>
          {s.description && <span className="dg-row__desc" title={s.description}>{s.description}</span>}
          {historyText(student, s.skill_code) && <span>{historyText(student, s.skill_code)}</span>}
          {skillNote(s) && <span>{skillNote(s)}</span>}
        </span>
        <span className="dg-row__tags"><span className="dg-person__pct">{pct(s.percent)}</span><StatusPill status={s.status} /></span>
      </button>
      {onInvestigate && s.needs_investigation && (
        <button type="button" className="pe-btn pe-btn--secondary" onClick={() => onInvestigate(s)} aria-label={`Investigar ${s.skill_code}`}>Investigar</button>
      )}
    </li>
  )
  return (
    <div data-testid="student-skills">
      {main.length === 0 ? <p className="rd-muted">Nenhuma dificuldade identificada até agora.</p> : <ul className="dg-list">{main.map(row)}</ul>}
      {rest.length > 0 && (
        <details className="dg-more">
          <summary>{rest.length === 1 ? 'Outra habilidade avaliada' : `Outras ${rest.length} habilidades avaliadas`}</summary>
          <ul className="dg-list">{rest.map(row)}</ul>
        </details>
      )}
    </div>
  )
}
