import { useEffect, useState } from 'react'

/** Busca com espera de digitação (debounce) para não chamar a API a cada tecla. */
export function SearchInput({ value, onChange, placeholder = 'Buscar…', delay = 300, label = 'Buscar' }: { value: string; onChange: (v: string) => void; placeholder?: string; delay?: number; label?: string }) {
  const [text, setText] = useState(value)
  useEffect(() => setText(value), [value])
  useEffect(() => {
    if (text === value) return
    const t = setTimeout(() => onChange(text), delay)
    return () => clearTimeout(t)
  }, [text, value, delay, onChange])
  return (
    <input
      type="search"
      className="input search-input"
      aria-label={label}
      placeholder={placeholder}
      value={text}
      onChange={(e) => setText(e.target.value)}
    />
  )
}
