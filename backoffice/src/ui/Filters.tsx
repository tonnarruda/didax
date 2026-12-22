import type { ReactNode } from 'react'
import { SearchIcon } from './icons'

export function SearchInput({ value, onChange, placeholder = 'Buscar…', label = 'Buscar' }: { value: string; onChange: (v: string) => void; placeholder?: string; label?: string }) {
  return (
    <label className="search">
      <SearchIcon />
      <input type="search" className="input input--search" aria-label={label} placeholder={placeholder} value={value} onChange={(e) => onChange(e.target.value)} />
    </label>
  )
}

export interface Option {
  value: string
  label: string
}

/** Filtro de lista. A primeira opção ("Todos") tem valor vazio. */
export function SelectFilter({ label, value, onChange, options, allLabel = 'Todos' }: { label: string; value: string; onChange: (v: string) => void; options: Option[]; allLabel?: string | null }) {
  return (
    <label className="filter">
      <span className="filter__label">{label}</span>
      <select className="input" value={value} onChange={(e) => onChange(e.target.value)}>
        {allLabel !== null && <option value="">{allLabel}</option>}
        {options.map((o) => (
          <option key={o.value} value={o.value}>
            {o.label}
          </option>
        ))}
      </select>
    </label>
  )
}

export function DateFilter({ label, value, onChange }: { label: string; value: string; onChange: (v: string) => void }) {
  return (
    <label className="filter">
      <span className="filter__label">{label}</span>
      <input type="date" className="input" value={value} onChange={(e) => onChange(e.target.value)} />
    </label>
  )
}

export function FilterBar({ children }: { children: ReactNode }) {
  return <div className="filter-bar">{children}</div>
}

/** Filtra por texto, sem diferença de caixa e acento. */
export function matches(text: string, ...fields: (string | undefined | null)[]): boolean {
  const norm = (s: string) => s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase()
  const q = norm(text.trim())
  if (!q) return true
  return fields.some((f) => f && norm(f).includes(q))
}
