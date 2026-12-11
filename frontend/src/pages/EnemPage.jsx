import { useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'

import { getLetramentoAccess } from '../api/letramento.js'
import * as api from '../api/literacy.js'
import EnemProgressView from '../components/literacy/EnemProgressView.jsx'
import '../components/literacy/Literacy.css'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { TabPanel, Tabs } from '../components/Tabs.jsx'
import { Banner, Chip, Modal } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useRole } from '../hooks/useRole.jsx'
import { ENEM_DISCLAIMER, ENEM_GRADES, ENEM_MODE_LABEL, gradeLabel } from '../lib/literacy.js'
import './ModulePages.css'

const TABS = [
  { id: 'temas', label: 'Banco de temas' },
  { id: 'trilha', label: 'Trilha' },
]

/**
 * Redação ENEM do professor (SPEC-023 Fase 2): banco de temas ("Usar tema"
 * cria a proposta com a matriz ENEM) e a trilha do 9º ao 3º EM. Com
 * `:studentId`, mostra a evolução de um aluno.
 */
export default function EnemPage() {
  const { studentId } = useParams()
  const [tab, setTab] = useState('temas')
  const { isStudent } = useRole()
  useDocumentTitle(isStudent ? 'Minha preparação ENEM' : 'Redação ENEM')
  if (isStudent) {
    return (
      <div className="module-page">
        <header className="page-head">
          <div>
            <h1 className="page-head__title">Minha preparação ENEM</h1>
            <p className="page-head__subtitle">Do 9º ano ao 3º ano do Ensino Médio: as redações corrigidas pelas cinco competências e o que treinar.</p>
          </div>
        </header>
        <EnemProgressView />
      </div>
    )
  }
  if (studentId) {
    return (
      <div className="module-page">
        <header className="page-head">
          <div>
            <h1 className="page-head__title">Evolução na redação ENEM</h1>
          </div>
        </header>
        <EnemProgressView studentId={studentId} />
      </div>
    )
  }
  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Redação ENEM</h1>
          <p className="page-head__subtitle">Trilha do 9º ano ao 3º ano do Ensino Médio, corrigida pelas cinco competências.</p>
        </div>
      </header>
      <p className="lit-ai-note">{ENEM_DISCLAIMER}</p>
      <Tabs tabs={TABS} active={tab} onChange={setTab} idPrefix="enem" label="Redação ENEM" />
      <TabPanel idPrefix="enem" id={tab}>
        {tab === 'temas' && <TopicsBank />}
        {tab === 'trilha' && <TrackView />}
      </TabPanel>
    </div>
  )
}

function TopicsBank() {
  const navigate = useNavigate()
  const { href, readOnly } = useRole()
  const access = useAsync((signal) => (readOnly ? Promise.resolve(null) : getLetramentoAccess(signal)), { deps: [readOnly] })
  const canManage = !readOnly && !(access.data?.restricted && !access.data.allowed)
  const [filters, setFilters] = useState({ grade: '', q: '' })
  const { data, error, loading, reload } = useAsync((signal) => api.listTopics(filters, signal), { deps: [filters.grade, filters.q] })
  const [using, setUsing] = useState(null)
  const [creating, setCreating] = useState(false)
  const [failure, setFailure] = useState('')

  const use = async (topic, grade) => {
    setFailure('')
    try {
      const p = await api.useTopic(topic.id, grade)
      navigate(href(`/letramento/producao-textual/propostas/${p.id}`))
    } catch (err) {
      setFailure(err.userMessage || err.message)
    }
  }

  return (
    <div className="lit-rubrics">
      {failure && (
        <Banner tone="error" onClose={() => setFailure('')}>
          {failure}
        </Banner>
      )}
      <div className="lit-toolbar">
        <label className="field lit-toolbar__search">
          <span className="field__label">Buscar</span>
          <input className="input" type="search" value={filters.q} onChange={(e) => setFilters({ ...filters, q: e.target.value })} />
        </label>
        <label className="field">
          <span className="field__label">Série</span>
          <select className="select" value={filters.grade} onChange={(e) => setFilters({ ...filters, grade: e.target.value })}>
            <option value="">Todas</option>
            {ENEM_GRADES.map((g) => (
              <option key={g} value={g}>
                {gradeLabel(g)}
              </option>
            ))}
          </select>
        </label>
        {canManage && (
          <div className="lit-toolbar__actions">
            <button type="button" className="btn btn--ghost" onClick={() => setCreating(true)}>
              Novo tema
            </button>
          </div>
        )}
      </div>
      {loading && !data ? (
        <PanelLoading rows={3} />
      ) : error ? (
        <PanelError error={error} onRetry={reload} />
      ) : !(data?.items ?? []).length ? (
        <PanelEmpty message="Nenhum tema com esses filtros." />
      ) : (
        <ul className="lit-rubrics__list">
          {data.items.map((t) => (
            <li key={t.id}>
              <div className="lit-card lit-card--static">
                <span className="lit-card__title">{t.theme}</span>
                <span className="lit-card__meta">
                  {t.area} · {t.context}
                </span>
                <span className="lit-card__chips">
                  {t.global ? <Chip tone="teal">DIDAX</Chip> : <Chip>Da escola</Chip>}
                  {t.provisional && <Chip tone="amber">Provisório</Chip>}
                </span>
                {canManage && (
                  <button type="button" className="btn btn--subtle" onClick={() => setUsing(t)}>
                    Usar tema
                  </button>
                )}
              </div>
            </li>
          ))}
        </ul>
      )}
      {using && (
        <Modal title={`Usar “${using.theme}”`} onClose={() => setUsing(null)}>
          <p className="lit-muted">Escolha a série. A proposta nasce em rascunho, com a matriz ENEM, para você revisar e aprovar.</p>
          <div className="lit-actions">
            {using.grades.map((g) => (
              <button key={g} type="button" className="btn btn--ghost" onClick={() => use(using, g)}>
                {gradeLabel(g)}
              </button>
            ))}
          </div>
        </Modal>
      )}
      {creating && <NewTopicModal onClose={() => setCreating(false)} onDone={() => (setCreating(false), reload())} />}
    </div>
  )
}

function NewTopicModal({ onClose, onDone }) {
  const [form, setForm] = useState({ theme: '', context: '', area: '', text: '' })
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const save = async () => {
    setBusy(true)
    setError('')
    try {
      await api.createTopic({
        theme: form.theme,
        context: form.context,
        area: form.area,
        motivating_texts: form.text.trim() ? [{ title: 'Texto 1', body: form.text.trim(), source: '' }] : [],
      })
      onDone()
    } catch (err) {
      setError(err.userMessage || err.message)
      setBusy(false)
    }
  }
  return (
    <Modal
      title="Novo tema da escola"
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn btn--ghost" onClick={onClose}>
            Cancelar
          </button>
          <button type="button" className="btn btn--primary" onClick={save} disabled={busy || !form.theme.trim()}>
            Salvar tema
          </button>
        </>
      }
    >
      {error && <Banner tone="error">{error}</Banner>}
      <label className="field">
        <span className="field__label">Tema</span>
        <input className="input" value={form.theme} onChange={(e) => setForm({ ...form, theme: e.target.value })} />
      </label>
      <label className="field">
        <span className="field__label">Contextualização</span>
        <textarea className="textarea" rows={3} value={form.context} onChange={(e) => setForm({ ...form, context: e.target.value })} />
      </label>
      <label className="field">
        <span className="field__label">Área temática</span>
        <input className="input" value={form.area} onChange={(e) => setForm({ ...form, area: e.target.value })} />
      </label>
      <label className="field">
        <span className="field__label">Texto motivador (opcional)</span>
        <textarea className="textarea" rows={4} value={form.text} onChange={(e) => setForm({ ...form, text: e.target.value })} />
        <span className="field__hint">Use texto próprio ou com fonte citada. Não copie material protegido.</span>
      </label>
    </Modal>
  )
}

function TrackView() {
  const { data, error, loading, reload } = useAsync((signal) => api.enemTrack(signal))
  if (loading && !data) return <PanelLoading rows={4} />
  if (error) return <PanelError error={error} onRetry={reload} />
  return (
    <ul className="lit-rubrics__list">
      {data.tracks.map((t) => (
        <li key={t.grade}>
          <div className="lit-card lit-card--static">
            <span className="lit-card__title">{gradeLabel(t.grade)}</span>
            <span className="lit-card__chips">
              <Chip tone="neutral">{ENEM_MODE_LABEL[t.mode]}</Chip>
              {!t.shows_score && <Chip tone="neutral">Sem pontuação para o aluno</Chip>}
            </span>
            <ul className="lit-list">
              {t.focus.map((f) => (
                <li key={f}>{f}</li>
              ))}
            </ul>
          </div>
        </li>
      ))}
    </ul>
  )
}
