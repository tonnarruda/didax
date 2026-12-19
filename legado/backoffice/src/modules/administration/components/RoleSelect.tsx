import { ROLE_LABELS, type Role } from '@/types/auth'

const ROLES = Object.keys(ROLE_LABELS) as Role[]

export function RoleSelect({ value, onChange, label = 'Novo perfil' }: { value: Role; onChange: (r: Role) => void; label?: string }) {
  return (
    <label className="field">
      <span className="field__label">{label}</span>
      <select className="input" value={value} onChange={(e) => onChange(e.target.value as Role)}>
        {ROLES.map((r) => (
          <option key={r} value={r}>
            {ROLE_LABELS[r]}
          </option>
        ))}
      </select>
    </label>
  )
}
