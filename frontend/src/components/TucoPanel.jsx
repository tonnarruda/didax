import Tuco from './Tuco.jsx'
import { IconMessage } from './icons/Icons.jsx'
import './TucoPanel.css'

/**
 * Cartão do Tuco na trilha lateral.
 *
 * O botão "Conversar com o Tuco" está desabilitado: não existe endpoint de chat
 * no backend (o PRD-002 não especifica um). Mostrá-lo clicável seria prometer
 * algo que não responde — o title explica o motivo em vez de esconder.
 */
export default function TucoPanel({ title = 'Tuco', children, footer }) {
  return (
    <section className="card tuco-panel">
      <header className="tuco-panel__head">
        <Tuco className="tuco-panel__mascot" />
        <div>
          <h2 className="tuco-panel__name">{title}</h2>
          <span className="tuco-panel__status">
            <span className="tuco-panel__dot" aria-hidden="true" /> Online
          </span>
        </div>
      </header>

      <div className="tuco-panel__body">{children}</div>

      {footer ?? (
        <button
          type="button"
          className="tuco-panel__cta"
          disabled
          title="O chat com o Tuco ainda não tem endpoint no backend"
        >
          <IconMessage /> Conversar com o Tuco
        </button>
      )}
    </section>
  )
}

/** Bloco de dica dentro do painel. */
export function TucoTip({ icon: Icon, title, text, tone = 'violet' }) {
  return (
    <div className="tuco-tip-row">
      <span className={`tuco-tip-row__icon tuco-tip-row__icon--${tone}`}>
        <Icon />
      </span>
      <div>
        <strong className="tuco-tip-row__title">{title}</strong>
        <span className="tuco-tip-row__text">{text}</span>
      </div>
    </div>
  )
}
