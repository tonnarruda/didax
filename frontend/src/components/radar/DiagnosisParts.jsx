import { IconPlus } from '../icons/Icons.jsx'
import InfoTip from '../InfoTip.jsx'

/** Peças do Diagnóstico e da Evolução: cartão, anel e ação em grupo. */
export function DiagCard({ title, tip, chip, tone = 'plain', value, unit, sub, ring, alert = false, onOpen, openLabel, testid }) {
  return (
    <section className={`ov-kpi dg-kpi${alert ? ' dg-kpi--alert' : ''}`} aria-label={title} data-testid={testid}>
      <header className="ov-kpi__head">
        <h2>{title}</h2>
        {tip && <InfoTip label={title} text={tip} />}
      </header>
      <div className="ov-kpi__ring">
        <div>
          <p className="ov-kpi__value dg-kpi__value">
            {onOpen ? <button type="button" className="ov-kpi__open" aria-label={openLabel} onClick={onOpen}><strong>{value}</strong></button> : <strong>{value}</strong>}
            {unit && <span className="ov-kpi__unit">{unit}</span>}
          </p>
          <p className="ov-kpi__sub">{sub}</p>
        </div>
        {ring && <Ring parts={ring} />}
      </div>
      {chip && <span className={`ov-chip dg-chip dg-chip--${tone}`}>{chip}</span>}
    </section>
  )
}

/** Anel em partes de 100; o número está ao lado, no cartão. */
function Ring({ parts }) {
  let start = 0
  return (
    <svg className="dg-ring" viewBox="0 0 40 40" aria-hidden="true">
      <circle className="ov-ring__track" cx="20" cy="20" r="15.9155" />
      {parts.filter((p) => p.pct > 0).map((p) => {
        const at = start
        start += p.pct
        return <circle key={p.tone} className={`dg-ring__${p.tone}`} cx="20" cy="20" r="15.9155" strokeDasharray={`${p.pct} ${100 - p.pct}`} strokeDashoffset={-at} transform="rotate(-90 20 20)" />
      })}
    </svg>
  )
}

export function QuickAction({ plain = false, title, icon, name, text, tag, button, onCreate, disabled, hint, children }) {
  return (
    <section className={`${plain ? 'ov-box' : 'pe-card ov-panel'} dg-quick`} aria-label={title} data-testid="diag-action">
      {plain ? <h3>{title}</h3> : <h2 className="rd-title">{title}</h2>}
      <div className="dg-quick__body">
        {icon && <span className="dg-quick__icon" aria-hidden="true">{icon}</span>}
        <div>
          {name && <h3>{name}</h3>}
          <p>{text}</p>
        </div>
      </div>
      {tag && <span className="ov-tag dg-quick__tag">{tag}</span>}
      {onCreate && <button type="button" className="pe-btn pe-btn--primary" disabled={disabled} onClick={onCreate}><IconPlus /> {button}</button>}
      {hint && <p className="dg-quick__hint">{hint}</p>}
      {children}
    </section>
  )
}
