import { useState } from 'react'

/** Link de convite recém-gerado: aparece uma vez, com copiar (SPEC-017 TU-05). */
export default function InviteLink({ invite, title, hint }) {
  const [copied, setCopied] = useState(false)
  const expires = new Date(invite.expires_at).toLocaleString('pt-BR', { dateStyle: 'short', timeStyle: 'short' })
  return (
    <div className="invite-link" role="status">
      <p className="invite-link__title">
        {title ?? (
          <>
            Conta criada para <strong>{invite.name}</strong>.
          </>
        )}{' '}
        Login: <code>{invite.login}</code>
      </p>
      <div className="invite-link__row">
        <input className="input invite-link__input" readOnly value={invite.link} aria-label="Link de convite" onFocus={(e) => e.target.select()} />
        <button
          type="button"
          className="btn btn--primary"
          onClick={async () => {
            try {
              await navigator.clipboard.writeText(invite.link)
              setCopied(true)
            } catch {
              setCopied(false)
            }
          }}
        >
          {copied ? 'Copiado' : 'Copiar'}
        </button>
      </div>
      <p className="invite-link__hint">
        {hint ?? 'Entregue o link só ao aluno ou ao responsável: ele cria a senha por ali.'} Vale até {expires}, uma única vez.
      </p>
    </div>
  )
}
