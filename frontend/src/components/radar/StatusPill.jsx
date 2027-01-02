import { statusInfo } from '../../lib/diagnosis.js'
import '../../pages/DiagnosisPage.css'

/** Situação numa habilidade: a cor reforça o texto, nunca o substitui. */
export default function StatusPill({ status }) {
  const s = statusInfo(status)
  return <span className={`diag-pill diag-pill--${s.tone}`} title={s.label}>{s.short}</span>
}
