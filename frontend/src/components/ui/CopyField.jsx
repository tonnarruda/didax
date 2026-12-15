import { useId, useRef, useState } from 'react'

import { Button } from './Button.jsx'
import './CopyField.css'

/** Texto para copiar (link de convite): campo só leitura e botão que confirma a cópia. */
export function CopyField({ label, value }) {
  const id = useId()
  const ref = useRef(null)
  const [copied, setCopied] = useState(false)
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(value)
    } catch {
      // Sem permissão de área de transferência: seleciona para o Ctrl+C.
      ref.current?.select()
      return
    }
    setCopied(true)
    setTimeout(() => setCopied(false), 2500)
  }
  return (
    <div className="copy-field">
      <label className="copy-field__label" htmlFor={id}>
        {label}
      </label>
      <div className="copy-field__row">
        <input ref={ref} id={id} className="copy-field__input" readOnly value={value} onFocus={(e) => e.target.select()} />
        <Button variant="primary" icon={copied ? 'check' : undefined} onClick={copy}>
          {copied ? 'Copiado' : 'Copiar'}
        </Button>
      </div>
      <span className="sr-only" role="status">
        {copied ? 'Link copiado.' : ''}
      </span>
    </div>
  )
}
