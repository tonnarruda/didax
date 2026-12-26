import { useState } from 'react'
import { Link } from 'react-router-dom'

import { listClasses } from '../../api/classes.js'
import * as api from '../../api/literacy.js'
import { useAsync } from '../../hooks/useAsync.js'
import { useRole } from '../../hooks/useRole.jsx'
import { GRADES, READING_KIND_LABEL, gradeLabel, splitList } from '../../lib/literacy.js'
import { DIFFICULTY_LABEL } from '../../lib/readingTexts.js'
import { PanelEmpty, PanelError, PanelLoading } from '../PanelState.jsx'
import InterventionLinkField from './InterventionLinkField.jsx'
import { Banner, Chip, Modal } from '../ui.jsx'

/**
 * Fluência Leitora do professor (SPEC-023 Fase 3): avaliações de leitura
 * publicadas e a criação de uma nova a partir da biblioteca.
 */
export default function ReadingPanel({ canManage, student = false }) {
  const { href } = useRole()
  const { data, error, loading, reload } = useAsync((signal) => api.listReadingActivities(signal))
  const [creating, setCreating] = useState(false)
  if (loading && !data) return <PanelLoading rows={3} label="Carregando leituras…" />
  if (error) return <PanelError error={error} onRetry={reload} />
  const items = data?.items ?? []
  return (
    <div className="lit-rubrics">
      {canManage && !student && (
        <div className="lit-toolbar">
          <div className="lit-toolbar__actions">
            <button type="button" className="btn btn--primary" onClick={() => setCreating(true)}>
              Nova avaliação de leitura
            </button>
          </div>
        </div>
      )}
      {!items.length ? (
        <PanelEmpty message={student ? 'Nenhuma leitura por enquanto.' : 'Nenhuma avaliação de leitura publicada.'} />
      ) : (
        <ul className="lit-rubrics__list">
          {items.map((a) => (
            <li key={a.id}>
              <Link className="lit-card" to={href(`/letramento/leitura/${a.id}`)}>
                <span className="lit-card__title">{a.text.title}</span>
                <span className="lit-card__meta">
                  {gradeLabel(a.text.grade)} · {a.text.word_count} palavras
                </span>
                <span className="lit-card__chips">
                  <Chip tone="neutral">{READING_KIND_LABEL[a.kind]}</Chip>
                </span>
              </Link>
            </li>
          ))}
        </ul>
      )}
      {creating && <NewReadingModal onClose={() => setCreating(false)} onDone={() => (setCreating(false), reload())} />}
    </div>
  )
}

function NewReadingModal({ onClose, onDone }) {
  const { href } = useRole()
  const [grade, setGrade] = useState('EF2')
  const texts = useAsync((signal) => api.listReadingTexts({ grade }, signal), { deps: [grade] })
  const classes = useAsync((signal) => listClasses(signal))
  const [form, setForm] = useState({ text_id: '', kind: 'leitura', class_ids: [], words: '', pseudowords: '', question: '', choices: '', answer: '0' })
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [intervention, setIntervention] = useState('')
  const toggleClass = (id) => setForm({ ...form, class_ids: form.class_ids.includes(id) ? form.class_ids.filter((x) => x !== id) : [...form.class_ids, id] })

  const save = async () => {
    setBusy(true)
    setError('')
    const choices = form.choices.split('\n').map((c) => c.trim()).filter(Boolean)
    try {
      await api.createReadingActivity({
        text_id: form.text_id,
        kind: form.kind,
        class_ids: form.class_ids,
        words: form.kind === 'teste_fluencia' ? splitList(form.words) : [],
        pseudowords: form.kind === 'teste_fluencia' ? splitList(form.pseudowords) : [],
        questions: form.question.trim() && choices.length >= 2 ? [{ kind: 'mcq', prompt: form.question.trim(), choices, answer: Number(form.answer) }] : [],
        publish: true,
        intervention_id: intervention || undefined,
      })
      onDone()
    } catch (err) {
      setError(err.userMessage || err.message)
      setBusy(false)
    }
  }

  return (
    <Modal
      title="Nova avaliação de leitura"
      onClose={onClose}
      wide
      footer={
        <>
          <button type="button" className="btn btn--ghost" onClick={onClose}>
            Cancelar
          </button>
          <button type="button" className="btn btn--primary" onClick={save} disabled={busy || !form.text_id || !form.class_ids.length}>
            {busy ? 'Publicando…' : 'Publicar para os alunos'}
          </button>
        </>
      }
    >
      <div className="lit-modal-form">
        {error && <Banner tone="error">{error}</Banner>}
        <div className="lit-crit__row">
          <label className="field lit-crit__name">
            <span className="field__label">Série do texto</span>
            <select
              className="select"
              value={grade}
              onChange={(e) => {
                setGrade(e.target.value)
                setForm({ ...form, text_id: '' }) // o texto escolhido é de outra série
              }}
            >
              {GRADES.slice(0, 9).map((g) => (
                <option key={g} value={g}>
                  {gradeLabel(g)}
                </option>
              ))}
            </select>
          </label>
          <label className="field lit-crit__name">
            <span className="field__label">Tipo</span>
            <select className="select" value={form.kind} onChange={(e) => setForm({ ...form, kind: e.target.value })}>
              {Object.entries(READING_KIND_LABEL).map(([v, l]) => (
                <option key={v} value={v}>
                  {l}
                </option>
              ))}
            </select>
          </label>
        </div>
        <label className="field">
          <span className="field__label">Texto</span>
          <select className="select" value={form.text_id} onChange={(e) => setForm({ ...form, text_id: e.target.value })}>
            <option value="">Escolha um texto da biblioteca</option>
            {(texts.data?.items ?? []).map((t) => (
              <option key={t.id} value={t.id}>
                {t.title} ({t.word_count} palavras{t.difficulty ? `, ${DIFFICULTY_LABEL[t.difficulty].toLowerCase()}` : ''}){t.global ? ' · DIDAX' : ''}
              </option>
            ))}
          </select>
        </label>
        {!texts.loading && !texts.data?.items.length && (
          <p className="lit-muted">
            Nenhum texto para o {gradeLabel(grade)}. <Link to={href(`/letramento/leitura/textos?serie=${grade}`)}>Cadastrar um texto</Link>
          </p>
        )}
        {form.kind === 'teste_fluencia' && (
          <>
            <p className="lit-muted">
              O teste segue os perfis de leitor usados pelas redes (CAEd): 60 segundos para cada lista e para o texto. O perfil só é calculado para o 2º ano.
            </p>
            <label className="field">
              <span className="field__label">Lista de palavras (pelo menos 10)</span>
              <textarea className="textarea" rows={2} value={form.words} onChange={(e) => setForm({ ...form, words: e.target.value })} />
            </label>
            <label className="field">
              <span className="field__label">Lista de pseudopalavras (pelo menos 6)</span>
              <textarea className="textarea" rows={2} value={form.pseudowords} onChange={(e) => setForm({ ...form, pseudowords: e.target.value })} />
            </label>
          </>
        )}
        <fieldset className="lit-fieldset">
          <legend className="field__label">Turmas</legend>
          {(classes.data?.items ?? []).map((c) => (
            <label key={c.id} className="lit-check">
              <input type="checkbox" checked={form.class_ids.includes(c.id)} onChange={() => toggleClass(c.id)} />
              <span>
                {c.name} {c.grade ? `· ${c.grade}` : ''}
              </span>
            </label>
          ))}
        </fieldset>
        <InterventionLinkField classIds={form.class_ids} kind="leitura" value={intervention} onChange={setIntervention} />
        <details className="lit-details">
          <summary>Questão de compreensão (opcional)</summary>
          <label className="field">
            <span className="field__label">Pergunta</span>
            <input className="input" value={form.question} onChange={(e) => setForm({ ...form, question: e.target.value })} />
          </label>
          <label className="field">
            <span className="field__label">Alternativas (uma por linha)</span>
            <textarea className="textarea" rows={3} value={form.choices} onChange={(e) => setForm({ ...form, choices: e.target.value })} />
          </label>
          <label className="field lit-crit__weight">
            <span className="field__label">Certa (nº)</span>
            <select className="select" value={form.answer} onChange={(e) => setForm({ ...form, answer: e.target.value })}>
              {[0, 1, 2, 3, 4].map((n) => (
                <option key={n} value={n}>
                  {n + 1}
                </option>
              ))}
            </select>
          </label>
        </details>
      </div>
    </Modal>
  )
}
