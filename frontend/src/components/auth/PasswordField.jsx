import { useState } from 'react'

import { Field } from '../ui'
import './PasswordField.css'

/** Campo de senha com mostrar/ocultar (botão fora do campo, alcançável por teclado). */
export function PasswordField({ label = 'Senha', ...rest }) {
  const [visible, setVisible] = useState(false)
  return (
    <div className="password-field">
      <Field label={label} type={visible ? 'text' : 'password'} {...rest} />
      <button
        type="button"
        className="password-field__toggle"
        onClick={() => setVisible((v) => !v)}
        aria-pressed={visible}
      >
        {visible ? 'Ocultar senha' : 'Mostrar senha'}
      </button>
    </div>
  )
}
