import { useEffect, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import {
  IconBell,
  IconChevronDown,
  IconPlus,
  IconSearch,
  IconSparkles,
} from './icons/Icons.jsx'
import { professor } from '../data/mock.js'
import './Topbar.css'

/**
 * Header fixo: busca global, criar plano, IA Didax, notificações e perfil.
 *
 * A busca navega para a lista de planos com `?q=` — é lá que o backend sabe
 * buscar (FR-20), e deixar a query na URL torna o resultado compartilhável.
 */
export default function Topbar() {
  const navigate = useNavigate()
  const [term, setTerm] = useState('')
  const inputRef = useRef(null)

  // ⌘K / Ctrl+K foca a busca, como indicado no mockup.
  useEffect(() => {
    const onKey = (e) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault()
        inputRef.current?.focus()
      }
    }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [])

  const submit = (e) => {
    e.preventDefault()
    const q = term.trim()
    navigate(q ? `/planos?q=${encodeURIComponent(q)}` : '/planos')
  }

  return (
    <header className="topbar">
      <form className="search" onSubmit={submit} role="search">
        <IconSearch className="search__icon" />
        <input
          ref={inputRef}
          className="search__input"
          type="search"
          value={term}
          onChange={(e) => setTerm(e.target.value)}
          placeholder="Buscar planos, temas, habilidades…"
          aria-label="Buscar"
        />
        <kbd className="search__kbd" aria-hidden="true">
          ⌘K
        </kbd>
      </form>

      <div className="topbar__actions">
        <button
          type="button"
          className="btn btn--primary"
          onClick={() => navigate('/planos/novo')}
        >
          <IconPlus /> Novo plano
        </button>

        <button
          type="button"
          className="btn btn--ai"
          onClick={() => navigate('/ia-didax')}
        >
          <IconSparkles /> IA Didax
        </button>

        <button type="button" className="bell" aria-label="Notificações">
          <IconBell />
          {professor.notificacoes > 0 && (
            <span className="bell__badge">{professor.notificacoes}</span>
          )}
        </button>

        <button type="button" className="account">
          <img className="account__avatar" src={professor.avatar} alt="" />
          <IconChevronDown className="account__chevron" />
        </button>
      </div>
    </header>
  )
}
