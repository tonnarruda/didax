import { useState } from 'react'

import { useConfirm } from '../components/Confirm.jsx'
import { IconLogout } from '../components/icons/Icons.jsx'
import { useAuth } from '../hooks/useAuth.jsx'
import { initials } from '../lib/format.js'
import AppSheet from './AppSheet.jsx'

/** Avatar do professor; abre o painel com o nome e o Sair. */
export default function AppProfileButton({ inverse = false }) {
  const { user, logout } = useAuth()
  const confirm = useConfirm()
  const [open, setOpen] = useState(false)
  const name = user?.display_name || user?.name || ''
  const mark = initials(name) || 'P'

  const leave = async () => {
    setOpen(false)
    const ok = await confirm({ title: 'Sair do Didax?', message: 'Você vai precisar entrar de novo neste aparelho.', confirmLabel: 'Sair' })
    if (ok) await logout()
  }

  return (
    <>
      <button
        type="button"
        className={`mapp-avatar${inverse ? ' mapp-avatar--inverse' : ''}`}
        aria-label="Seu perfil"
        aria-expanded={open}
        onClick={() => setOpen(true)}
      >
        {mark}
      </button>
      {open && (
        <AppSheet title="Seu perfil" onClose={() => setOpen(false)}>
          <div className="mapp-profile">
            <span className="mapp-avatar mapp-avatar--lg" aria-hidden="true">{mark}</span>
            <span className="mapp-profile__who">
              <strong>{name || 'Professor'}</strong>
              {user?.email && <span>{user.email}</span>}
            </span>
          </div>
          <button type="button" className="mapp-sheet__item mapp-sheet__item--danger" onClick={leave}>
            <IconLogout aria-hidden="true" />
            <span>Sair do Didax</span>
          </button>
        </AppSheet>
      )}
    </>
  )
}
