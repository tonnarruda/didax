import { useEffect, useRef, useState } from 'react'
import { useLocation, useNavigate } from 'react-router-dom'
import {
  IconBell,
  IconPlus,
  IconSearch,
  IconSparkles,
} from './icons/Icons.jsx'
import { professor } from '../data/mock.js'
import './Topbar.css'

/**
 * Header fixo: busca global, criar plano, IA Didax e notificações.
 *
 * Sem avatar aqui: o perfil do professor fica no rodapé do menu lateral, e
 * duplicá-lo daria dois pontos de entrada para a mesma coisa.
 *
 * A busca navega para a lista de planos com `?q=` — é lá que o backend sabe
 * buscar (FR-20), e deixar a query na URL torna o resultado compartilhável.
 */
export default function Topbar() {
  const navigate = useNavigate()
  const { pathname } = useLocation()

  // "Novo plano" só faz sentido dentro do módulo de Planos de Aula: nas outras
  // telas seria um atalho para um lugar onde o professor não está.
  const inPlans = pathname === '/planos' || pathname.startsWith('/planos/')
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
        {inPlans && (
          <button
            type="button"
            className="btn btn--primary"
            onClick={() => navigate('/planos/novo')}
          >
            <IconPlus /> Novo plano
          </button>
        )}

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
      </div>
    </header>
  )
}
