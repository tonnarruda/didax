import { useCallback, useRef, useState } from 'react'
import { Outlet } from 'react-router-dom'

import { useSession } from '../../app/session.jsx'
import { WalletProvider } from '../../app/wallet.jsx'
import { ChangePasswordModal } from '../auth/ChangePasswordModal.jsx'
import { Sidebar } from './Sidebar.jsx'
import { Topbar } from './Topbar.jsx'
import './AppShell.css'

/**
 * Moldura do app da escola (FR-80). A página fica sob uma chave da escola
 * ativa: trocar de escola remonta a tela e descarta os dados da anterior (BR-55).
 */
export function AppShell() {
  const { schoolId } = useSession()
  const [menuOpen, setMenuOpen] = useState(false)
  const [password, setPassword] = useState(false)
  const menuButtonRef = useRef(null)
  // Fechar a gaveta devolve o foco ao ☰ que a abriu (o teclado não se perde).
  // No desktop a gaveta nunca abre, e escolher um item não mexe no foco.
  const openRef = useRef(false)
  const openMenu = useCallback(() => {
    openRef.current = true
    setMenuOpen(true)
  }, [])
  const closeMenu = useCallback((navigated = false) => {
    if (!openRef.current) return
    openRef.current = false
    setMenuOpen(false)
    // Escolheu um item: o foco vai para o conteúdo da página nova.
    if (navigated) document.getElementById('conteudo')?.focus()
    else menuButtonRef.current?.focus()
  }, [])

  return (
    <WalletProvider key={schoolId}>
      <a className="skip-link" href="#conteudo">
        Pular para o conteúdo
      </a>
      <Sidebar open={menuOpen} onClose={closeMenu} />
      <div className="shell">
        <Topbar menuButtonRef={menuButtonRef} onOpenMenu={openMenu} onChangePassword={() => setPassword(true)} />
        <main id="conteudo" className="shell__main" tabIndex={-1}>
          <Outlet key={schoolId} />
        </main>
      </div>
      <ChangePasswordModal open={password} onClose={() => setPassword(false)} />
    </WalletProvider>
  )
}
