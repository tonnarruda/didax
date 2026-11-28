import { useState } from 'react'

import { formatDateTime } from './format.js'

/** Link de convite recém-gerado: aparece uma vez, com copiar. */
export default function InviteBox({ invite, onClose }) {
  const [copied, setCopied] = useState(false)
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(invite.link)
      setCopied(true)
    } catch {
      setCopied(false)
    }
  }
  return (
    <div className="bo__card bo__invite" role="status">
      <div className="bo__invite-head">
        <strong>
          Link de {invite.name} ({invite.login})
        </strong>
        {invite.username && invite.username !== invite.login && (
          <span className="bo__muted">
            Usuário: <span className="bo__mono">{invite.username}</span>
          </span>
        )}
        <button type="button" className="btn btn--ghost" onClick={onClose}>
          Fechar
        </button>
      </div>
      <div className="bo__invite-row">
        <input className="input bo__mono" readOnly value={invite.link} aria-label="Link de convite" onFocus={(e) => e.target.select()} />
        <button type="button" className="btn btn--primary" onClick={copy}>
          {copied ? 'Copiado' : 'Copiar'}
        </button>
      </div>
      <p className="bo__muted">
        Vale até {formatDateTime(invite.expires_at)}, uma única vez. Entregue só à pessoa: o link dá acesso à conta.
      </p>
    </div>
  )
}
