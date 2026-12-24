import { useState } from 'react'

import * as api from '../../api/literacy.js'
import { useAsync } from '../../hooks/useAsync.js'
import { useAuth } from '../../hooks/useAuth.jsx'
import { blankCriterion, genreLabel, gradesSummary, rubricErrors, stageLabel } from '../../lib/literacy.js'
import { ownsContent } from '../../lib/session.js'
import { PanelEmpty, PanelError, PanelLoading } from '../PanelState.jsx'
import { Banner, Chip, Modal } from '../ui.jsx'
import './Literacy.css'

/**
 * Rubricas do Letramento (SPEC-023 Entrega B). As DIDAX vêm marcadas e não se
 * editam: duplica-se para a escola. Editar grava uma versão nova; o que já foi
 * publicado ou avaliado continua na versão anterior (RB-03).
 */
export default function RubricsPanel({ canManage }) {
  const { user } = useAuth()
  const { data, error, loading, reload } = useAsync((signal) => api.listRubrics({}, signal))
  const [open, setOpen] = useState(null)
  const [editing, setEditing] = useState(null)
  const [notice, setNotice] = useState('')
  const [failure, setFailure] = useState('')

  if (loading && !data) return <PanelLoading rows={4} label="Carregando rubricas…" />
  if (error) return <PanelError error={error} onRetry={reload} />
  const items = data?.items ?? []
  if (!items.length) return <PanelEmpty message="Nenhuma rubrica ativa." />

  const canEdit = (r) => canManage && !r.global && (user?.role === 'administrador' || ownsContent(user, r.created_by))

  const duplicate = async (r) => {
    setFailure('')
    try {
      const cp = await api.duplicateRubric(r.id)
      setOpen(null)
      setNotice(`Cópia criada: “${cp.name}”. Edite-a para ajustar à escola.`)
      reload()
    } catch (err) {
      setFailure(err.userMessage || err.message)
    }
  }

  const saved = (r) => {
    setEditing(null)
    setOpen(null)
    setNotice(`Versão ${r.version} de “${r.name}” salva. O que já foi publicado continua na versão anterior.`)
    reload()
  }

  return (
    <div className="lit-rubrics">
      {notice && (
        <Banner tone="success" onClose={() => setNotice('')} autoCloseMs={6000}>
          {notice}
        </Banner>
      )}
      {failure && (
        <Banner tone="error" onClose={() => setFailure('')}>
          {failure}
        </Banner>
      )}
      <ul className="lit-rubrics__list">
        {items.map((r) => (
          <li key={r.id}>
            <button type="button" className="lit-card" onClick={() => setOpen(r)}>
              <span className="lit-card__title">{r.name}</span>
              <span className="lit-card__meta">
                {gradesSummary(r.grades, r.stage)} · {r.criteria.length} critérios · versão {r.version}
              </span>
              <span className="lit-card__chips">
                {r.global ? <Chip tone="teal">DIDAX</Chip> : <Chip>Da escola</Chip>}
                {r.provisional && <Chip tone="amber">Provisória</Chip>}
              </span>
            </button>
          </li>
        ))}
      </ul>
      {open && !editing && (
        <RubricModal
          rubric={open}
          onClose={() => setOpen(null)}
          onDuplicate={canManage ? () => duplicate(open) : null}
          onEdit={canEdit(open) ? () => setEditing(open) : null}
        />
      )}
      {editing && <RubricEditor rubric={editing} onClose={() => setEditing(null)} onSaved={saved} />}
    </div>
  )
}

function RubricModal({ rubric, onClose, onDuplicate, onEdit }) {
  return (
    <Modal
      title={rubric.name}
      onClose={onClose}
      wide
      footer={
        <>
          {onDuplicate && (
            <button type="button" className="btn btn--ghost" onClick={onDuplicate}>
              Duplicar para a escola
            </button>
          )}
          {onEdit && (
            <button type="button" className="btn btn--primary" onClick={onEdit}>
              Editar (nova versão)
            </button>
          )}
        </>
      }
    >
      <p className="lit-muted">
        {stageLabel(rubric.stage)} · {gradesSummary(rubric.grades, rubric.stage)}
        {rubric.genres.length > 0 && ` · ${rubric.genres.map(genreLabel).join(', ')}`} · versão {rubric.version}
      </p>
      {rubric.provisional && (
        <Banner tone="info">Rubrica provisória: os descritores ainda vão passar pela revisão pedagógica da Escola.</Banner>
      )}
      <div className="lit-table-wrap">
        <table className="lit-table">
          <thead>
            <tr>
              <th scope="col">Critério</th>
              {rubric.criteria[0]?.levels.map((l) => (
                <th scope="col" key={l.code}>
                  {l.label}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {rubric.criteria.map((c) => (
              <tr key={c.key}>
                <th scope="row">
                  <span className="lit-table__name">{c.name}</span>
                  <span className="lit-muted">Peso {c.weight}</span>
                </th>
                {c.levels.map((l) => (
                  <td key={l.code}>{l.descriptor || '—'}</td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </Modal>
  )
}

function RubricEditor({ rubric, onClose, onSaved }) {
  const [draft, setDraft] = useState(() => structuredClone(rubric))
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const errs = rubricErrors(draft)

  const setCriterion = (i, patch) => setDraft((d) => ({ ...d, criteria: d.criteria.map((c, j) => (j === i ? { ...c, ...patch } : c)) }))
  const setLevel = (i, k, descriptor) =>
    setCriterion(i, { levels: draft.criteria[i].levels.map((l, j) => (j === k ? { ...l, descriptor } : l)) })

  const save = async () => {
    if (errs.length) return
    setBusy(true)
    setError('')
    try {
      const body = {
        name: draft.name,
        stage: draft.stage,
        grades: draft.grades,
        genres: draft.genres,
        criteria: draft.criteria.map((c) => ({ ...c, weight: Number(c.weight) })),
      }
      onSaved(await api.newRubricVersion(rubric.id, body))
    } catch (err) {
      setError(err.userMessage || err.message)
      setBusy(false)
    }
  }

  return (
    <Modal
      title={`Editar “${rubric.name}”`}
      onClose={onClose}
      wide
      footer={
        <>
          <button type="button" className="btn btn--ghost" onClick={onClose}>
            Cancelar
          </button>
          <button type="button" className="btn btn--primary" onClick={save} disabled={busy || errs.length > 0}>
            {busy ? 'Salvando…' : `Salvar como versão ${rubric.version + 1}`}
          </button>
        </>
      }
    >
      {error && <Banner tone="error">{error}</Banner>}
      <label className="field">
        <span className="field__label">Nome</span>
        <input className="input" value={draft.name} onChange={(e) => setDraft({ ...draft, name: e.target.value })} />
      </label>
      {draft.criteria.map((c, i) => (
        <fieldset key={c.key} className="lit-crit">
          <legend className="lit-crit__legend">Critério {i + 1}</legend>
          <div className="lit-crit__row">
            <label className="field lit-crit__name">
              <span className="field__label">Nome</span>
              <input className="input" value={c.name} onChange={(e) => setCriterion(i, { name: e.target.value })} />
            </label>
            <label className="field lit-crit__weight">
              <span className="field__label">Peso</span>
              <input className="input" inputMode="numeric" value={c.weight} onChange={(e) => setCriterion(i, { weight: e.target.value.replace(/\D/g, '').slice(0, 2) })} />
            </label>
          </div>
          {c.levels.map((l, k) => (
            <label key={l.code} className="field">
              <span className="field__label">{l.label}</span>
              <textarea className="textarea" rows={2} value={l.descriptor} onChange={(e) => setLevel(i, k, e.target.value)} />
            </label>
          ))}
          {draft.criteria.length > 1 && (
            <button type="button" className="btn btn--subtle" onClick={() => setDraft({ ...draft, criteria: draft.criteria.filter((_, j) => j !== i) })}>
              Remover critério
            </button>
          )}
        </fieldset>
      ))}
      <button type="button" className="btn btn--ghost" onClick={() => setDraft({ ...draft, criteria: [...draft.criteria, blankCriterion(Date.now())] })}>
        Adicionar critério
      </button>
      {errs.length > 0 && (
        <ul className="lit-errors" aria-live="polite">
          {errs.map((e) => (
            <li key={e}>{e}</li>
          ))}
        </ul>
      )}
    </Modal>
  )
}
