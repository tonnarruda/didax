import Tuco from './Tuco.jsx'
import { dicaTuco } from '../data/mock.js'
import './TucoTip.css'

/** 6.9 Dica do Tuco — nunca aparece sem uma recomendação útil. */
export default function TucoTip({ onCta = () => {} }) {
  return (
    <section className="tuco-tip">
      <Tuco className="tuco-tip__mascot" />

      <div className="tuco-tip__body">
        <h2 className="tuco-tip__title">
          {dicaTuco.titulo} <span aria-hidden="true">💡</span>
        </h2>

        <div className="tuco-tip__text">
          {dicaTuco.linhas.map((linha) => (
            <p key={linha}>{linha}</p>
          ))}
        </div>

        <button type="button" className="btn-primary" onClick={onCta}>
          {dicaTuco.cta}
        </button>
      </div>
    </section>
  )
}
