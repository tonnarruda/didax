import Tuco from './Tuco.jsx'
import './TucoTip.css'

/** Dica do Tuco na home. */
export default function TucoTip({ tip, onCta = () => {} }) {
  const message = tip?.text || tip?.message || 'Crie um plano de aula com IA para economizar tempo hoje.'
  const cta = tip?.cta || tip?.cta_label || 'Conversar com o Tuco'

  return (
    <section className="tuco-tip">
      <Tuco className="tuco-tip__mascot" />
      <div className="tuco-tip__body">
        <h2 className="tuco-tip__title">
          Dica do Tuco <span aria-hidden="true">💡</span>
        </h2>
        <div className="tuco-tip__text">
          <p>{message}</p>
        </div>
        <button type="button" className="btn-primary" onClick={onCta}>
          {cta}
        </button>
      </div>
    </section>
  )
}
