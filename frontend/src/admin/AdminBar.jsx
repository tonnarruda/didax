import { useState } from 'react'

import { IconHome, IconLogout } from '../components/icons/Icons.jsx'
import { VIEW_ROLES } from '../lib/adminSession.js'
import SchoolCombo from './SchoolCombo.jsx'

/** Faixa fixa sobre o app: diz com que papel e em que escola, e troca os dois. */
export default function AdminBar({ view, schools, onHome, onChange, onLeave }) {
  const [choosing, setChoosing] = useState(false)
  return (
    <div className="admin-bar" role="region" aria-label="Modo administrador">
      <button type="button" className="admin-bar__btn" title="Início do admin" aria-label="Início do admin" onClick={onHome}>
        <IconHome aria-hidden="true" />
      </button>
      <label className="admin-bar__role">
        <span>Papel</span>
        <select value={view.role} onChange={(e) => onChange({ ...view, role: e.target.value })}>
          {VIEW_ROLES.map((v) => <option key={v.role} value={v.role}>{v.label}</option>)}
        </select>
      </label>
      <p className="admin-bar__warn">
        {view.role === 'aluno' ? 'Só para ver: a visão de aluno não responde nem entrega' : 'O que você alterar vale para a escola'}
      </p>
      <SchoolCombo
        schools={schools}
        value={view.schoolId}
        label={view.schoolName}
        open={choosing}
        onOpenChange={setChoosing}
        onPick={(s) => onChange({ ...view, schoolId: s.id, schoolName: s.name })}
      />
      <button type="button" className="admin-bar__btn" title="Sair" aria-label="Sair do admin" onClick={onLeave}>
        <IconLogout aria-hidden="true" />
      </button>
    </div>
  )
}
