import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'

import * as api from '../../api/literacy.js'
import { useAsync } from '../../hooks/useAsync.js'
import { useRole } from '../../hooks/useRole.jsx'
import { ENEM_RUBRIC_ID, GENRE_LABELS, GRADES, genreLabel, genresFor, gradeLabel, gradeStage } from '../../lib/literacy.js'
import AICost from '../AICost.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../PanelState.jsx'
import { Banner, Chip, Modal } from '../ui.jsx'
import './Literacy.css'

const STATUS_LABEL = { draft: 'Rascunho', approved: 'Aprovada', archived: 'Arquivada' }

/**
 * Biblioteca de propostas (SPEC-023 PP-20): as do professor e as que colegas
 * compartilharam; coordenação, direção e administração veem a escola.
 */
export default function PromptsPanel({ canManage }) {
  const navigate = useNavigate()
  const { href } = useRole()
  const [filters, setFilters] = useState({ q: '', grade: '', genre: '' })
  const [generating, setGenerating] = useState(false)
  const { data, error, loading, reload } = useAsync((signal) => api.listPrompts(filters, signal), {
    deps: [filters.q, filters.grade, filters.genre],
  })
  // As propostas ENEM (matriz ENEM) ficam na seção Redação ENEM.
  const items = (data?.items ?? []).filter((p) => p.rubric_id !== ENEM_RUBRIC_ID)
  const set = (k) => (e) => setFilters({ ...filters, [k]: e.target.value })

  return (
    <div className="lit-rubrics">
      <div className="lit-toolbar">
        <label className="field lit-toolbar__search">
          <span className="field__label">Buscar</span>
          <input className="input" type="search" value={filters.q} onChange={set('q')} placeholder="Título ou tema" />
        </label>
        <label className="field">
          <span className="field__label">Série</span>
          <select className="select" value={filters.grade} onChange={set('grade')}>
            <option value="">Todas</option>
            {GRADES.map((g) => (
              <option key={g} value={g}>
                {gradeLabel(g)}
              </option>
            ))}
          </select>
        </label>
        <label className="field">
          <span className="field__label">Gênero</span>
          <select className="select" value={filters.genre} onChange={set('genre')}>
            <option value="">Todos</option>
            {Object.entries(GENRE_LABELS).map(([v, l]) => (
              <option key={v} value={v}>
                {l}
              </option>
            ))}
          </select>
        </label>
        {canManage && (
          <div className="lit-toolbar__actions">
            <button type="button" className="btn btn--ghost" onClick={() => navigate(href('/letramento/producao-textual/propostas/nova'))}>
              Nova proposta
            </button>
            <button type="button" className="btn btn--ai" onClick={() => setGenerating(true)}>
              Gerar com IA
            </button>
          </div>
        )}
      </div>
      {loading && !data ? (
        <PanelLoading rows={3} label="Carregando propostas…" />
      ) : error ? (
        <PanelError error={error} onRetry={reload} />
      ) : items.length === 0 ? (
        <PanelEmpty message={filters.q || filters.grade || filters.genre ? 'Nenhuma proposta com esses filtros.' : 'Nenhuma proposta por enquanto.'} />
      ) : (
        <ul className="lit-rubrics__list">
          {items.map((p) => (
            <li key={p.id}>
              <Link className="lit-card" to={href(`/letramento/producao-textual/propostas/${p.id}`)}>
                <span className="lit-card__title">{p.title}</span>
                <span className="lit-card__meta">
                  {gradeLabel(p.grade)} · {genreLabel(p.genre)}
                </span>
                <span className="lit-card__chips">
                  <Chip tone={p.status === 'approved' ? 'teal' : 'neutral'}>{STATUS_LABEL[p.status] ?? p.status}</Chip>
                  {p.origin === 'ai' && <Chip tone="neutral">Gerada com IA</Chip>}
                  {p.shared && <Chip tone="neutral">Compartilhada</Chip>}
                </span>
              </Link>
            </li>
          ))}
        </ul>
      )}
      {generating && (
        <GeneratePromptModal
          onClose={() => setGenerating(false)}
          onDone={(p) => navigate(href(`/letramento/producao-textual/propostas/${p.id}`))}
        />
      )}
    </div>
  )
}

function GeneratePromptModal({ onClose, onDone }) {
  const [form, setForm] = useState({ grade: 'EF5', genre: 'narrativa', theme: '', goal: '' })
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const genres = genresFor(gradeStage(form.grade))
  const set = (k) => (e) => {
    const next = { ...form, [k]: e.target.value }
    if (k === 'grade' && !genresFor(gradeStage(next.grade)).includes(next.genre)) next.genre = genresFor(gradeStage(next.grade))[0]
    setForm(next)
  }

  const submit = async () => {
    setBusy(true)
    setError('')
    try {
      onDone(await api.generatePrompt(form))
    } catch (err) {
      setError(err.userMessage || err.message)
      setBusy(false)
    }
  }

  return (
    <Modal
      title="Gerar proposta com IA"
      onClose={busy ? () => {} : onClose}
      footer={
        <>
          <AICost feature="letramento_proposta" />
          <button type="button" className="btn btn--ghost" onClick={onClose} disabled={busy}>
            Cancelar
          </button>
          <button type="button" className="btn btn--ai" onClick={submit} disabled={busy}>
            {busy ? 'Gerando…' : 'Gerar rascunho'}
          </button>
        </>
      }
    >
      <p className="lit-muted">A IA escreve um rascunho. Você revisa, escolhe a rubrica e aprova antes de publicar para a turma.</p>
      {error && <Banner tone="error">{error}</Banner>}
      <div className="lit-crit__row">
        <label className="field lit-crit__name">
          <span className="field__label">Série</span>
          <select className="select" value={form.grade} onChange={set('grade')}>
            {GRADES.map((g) => (
              <option key={g} value={g}>
                {gradeLabel(g)}
              </option>
            ))}
          </select>
        </label>
        <label className="field lit-crit__name">
          <span className="field__label">Gênero</span>
          <select className="select" value={form.genre} onChange={set('genre')}>
            {genres.map((g) => (
              <option key={g} value={g}>
                {genreLabel(g)}
              </option>
            ))}
          </select>
        </label>
      </div>
      <label className="field">
        <span className="field__label">Tema (opcional)</span>
        <input className="input" value={form.theme} onChange={set('theme')} maxLength={200} />
      </label>
      <label className="field">
        <span className="field__label">Objetivo pedagógico (opcional)</span>
        <textarea className="textarea" rows={2} value={form.goal} onChange={set('goal')} maxLength={600} />
      </label>
    </Modal>
  )
}
