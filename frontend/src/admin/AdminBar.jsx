import { roleLabel } from '../lib/session.js'

/** Faixa fixa: lembra o tempo todo de quem é a conta em uso. */
export default function AdminBar({ view, onSwitch, onLeave }) {
  return (
    <div className="admin-bar" role="region" aria-label="Modo administrador">
      <p className="admin-bar__who" title={`${view.name} · ${roleLabel(view.role)} · ${view.schoolName}`}>
        <span className="admin-bar__name">Usando como {view.name}</span>
        <span className="admin-bar__meta">{roleLabel(view.role)} · {view.schoolName}</span>
      </p>
      <p className="admin-bar__warn">O que você alterar vale para a escola</p>
      <div className="admin-bar__actions">
        <button type="button" onClick={onSwitch}>Trocar</button>
        <button type="button" onClick={onLeave}>Sair</button>
      </div>
    </div>
  )
}
