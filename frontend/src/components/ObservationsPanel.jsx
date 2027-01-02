import { useEffect, useState } from 'react'

import { createObservation, deleteObservation, listObservations, updateObservation } from '../api/observations.js'
import { useAsync } from '../hooks/useAsync.js'
import { PanelError, PanelLoading } from './PanelState.jsx'
import './ObservationsPanel.css'

const MAX = 2000

const when = (iso) => new Date(iso).toLocaleString('pt-BR', { day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit' })

/**
 * Observações pedagógicas sobre o aluno (F2-05). Dado sensível de criança e
 * adolescente: só os professores da turma e a coordenação veem, cada acesso
 * fica no histórico da escola (sem o texto), e só quem escreveu altera.
 */
export default function ObservationsPanel({ classId, studentId, skills = [] }) {
  const list = useAsync((signal) => listObservations(classId, studentId, signal), { deps: [classId, studentId] })
  // Depois de gravar, a lista é atualizada com a resposta da gravação, sem
  // pedir a lista de novo: cada pedido da lista vira uma linha "leu" no
  // histórico, e quem acabou de escrever não leu nada novo.
  const [items, setItems] = useState(null)
  useEffect(() => {
    if (list.data) setItems(list.data.items ?? [])
  }, [list.data])
  const [writing, setWriting] = useState(false)
  const [text, setText] = useState('')
  const [skill, setSkill] = useState('')
  const [editing, setEditing] = useState(null) // { id, text, skill }
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const run = async (fn) => {
    setBusy(true)
    setError('')
    try {
      await fn()
      return true
    } catch (err) {
      setError(err?.message || 'Não foi possível salvar.')
      return false
    } finally {
      setBusy(false)
    }
  }

  const onCreate = async (e) => {
    e.preventDefault()
    if (!text.trim()) return
    if (await run(async () => {
      const created = await createObservation(classId, studentId, { text, skillCode: skill })
      setItems((cur) => [created, ...(cur ?? [])])
    })) {
      setText('')
      setSkill('')
    }
  }

  const onSave = async () => {
    if (await run(async () => {
      const saved = await updateObservation(editing.id, { text: editing.text, skillCode: editing.skill })
      setItems((cur) => (cur ?? []).map((o) => (o.id === saved.id ? saved : o)))
    })) setEditing(null)
  }

  const onDelete = async (o) => {
    if (!window.confirm('Apagar esta observação? Não dá para desfazer.')) return
    await run(async () => {
      await deleteObservation(o.id)
      setItems((cur) => (cur ?? []).filter((x) => x.id !== o.id))
    })
  }

  return (
    <section className="card module-card obs" aria-labelledby="obs-title" data-testid="observations">
      <div className="obs__head">
        <h2 className="class-panel__title" id="obs-title">Observações</h2>
        {!writing && <button type="button" className="pe-btn pe-btn--secondary" onClick={() => setWriting(true)}>Nova observação</button>}
      </div>
      <p className="obs__empty" data-testid="obs-privacy">Só os professores da turma e a coordenação veem. Cada leitura fica no histórico da escola.</p>

      {writing && <form className="obs__form" onSubmit={onCreate}>
        <label className="obs__label" htmlFor="obs-new">Nova observação</label>
        <textarea id="obs-new" autoFocus aria-describedby="obs-care" className="module-input obs__text" rows={3} maxLength={MAX} value={text}
          onChange={(e) => setText(e.target.value)} placeholder="Ex.: confunde calor com temperatura nas atividades práticas." data-testid="obs-text" />
        <p className="obs__empty" id="obs-care">Evite dados de saúde, família ou religião que não sejam necessários para o ensino.</p>
        <div className="obs__row">
          <select className="module-select obs__skill" value={skill} onChange={(e) => setSkill(e.target.value)} aria-label="Habilidade (opcional)">
            <option value="">Sem habilidade</option>
            {skills.map((s) => <option key={s} value={s}>{s}</option>)}
          </select>
          <button type="button" className="btn btn--ghost obs__cancel" disabled={busy} onClick={() => { setWriting(false); setText(''); setSkill('') }}>Cancelar</button>
          <button type="submit" className="btn btn--primary" disabled={busy || !text.trim()}>Registrar</button>
        </div>
      </form>}
      {error && <p className="obs__error" role="alert">{error}</p>}

      {list.loading && !list.data && <PanelLoading rows={2} />}
      {list.error && <PanelError error={list.error} onRetry={list.reload} />}
      {items && (items.length === 0 ? (
        <p className="obs__empty">Nenhuma observação ainda.</p>
      ) : (
        <ul className="obs__list" data-testid="obs-list">
          {items.map((o) => (
            <li key={o.id} className="obs__item">
              <div className="obs__meta">
                <strong>{o.author_name}</strong>
                <span>{when(o.created_at)}{o.updated_at !== o.created_at ? ' · editada' : ''}</span>
                {o.skill_code && <span className="obs__chip">{o.skill_code}</span>}
              </div>
              {editing?.id === o.id ? (
                <div className="obs__edit">
                  <textarea className="module-input obs__text" rows={3} maxLength={MAX} value={editing.text}
                    onChange={(e) => setEditing({ ...editing, text: e.target.value })} aria-label="Editar observação" />
                  <div className="obs__row">
                    <select className="module-select obs__skill" value={editing.skill} onChange={(e) => setEditing({ ...editing, skill: e.target.value })} aria-label="Habilidade">
                      <option value="">Sem habilidade</option>
                      {[...new Set([...skills, editing.skill].filter(Boolean))].map((s) => <option key={s} value={s}>{s}</option>)}
                    </select>
                    <button type="button" className="btn btn--ghost" onClick={() => setEditing(null)}>Cancelar</button>
                    <button type="button" className="btn btn--primary" disabled={busy || !editing.text.trim()} onClick={onSave}>Salvar</button>
                  </div>
                </div>
              ) : (
                <p className="obs__body">{o.text}</p>
              )}
              {o.mine && editing?.id !== o.id && (
                <div className="obs__actions">
                  <button type="button" className="btn btn--ghost" onClick={() => setEditing({ id: o.id, text: o.text, skill: o.skill_code || '' })}>Editar</button>
                  <button type="button" className="btn btn--ghost obs__danger" onClick={() => onDelete(o)}>Apagar</button>
                </div>
              )}
            </li>
          ))}
        </ul>
      ))}
    </section>
  )
}
