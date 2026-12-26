import { useEffect, useId, useMemo, useState } from 'react'

import { canAdd, canSave, counter, filterTeachers, toggleTeacher } from '../lib/letramento.js'
import { Modal, ModalFeedback, Spinner } from './ui.jsx'
import './LetramentoTeachers.css'

/**
 * Professores com Letramento: o contrato cobre `limit` professores e a
 * escola escolhe quais. Usado pela direção, coordenação e administração (no
 * app) e pela equipe Didax (no backoffice): quem chama passa `load` e `save`.
 * Quem dá Língua Portuguesa vem primeiro, marcado como sugestão.
 */
export default function LetramentoTeachers({ load, save, onClose, onSaved }) {
  const uid = useId()
  const [view, setView] = useState(null)
  const [error, setError] = useState('')
  const [selected, setSelected] = useState(new Set())
  const [text, setText] = useState('')
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)

  useEffect(() => {
    const ctrl = new AbortController()
    load(ctrl.signal)
      .then((v) => {
        setView(v)
        setSelected(new Set(v.teachers.filter((t) => t.chosen).map((t) => t.id)))
      })
      .catch((err) => !ctrl.signal.aborted && setError(err.userMessage || err.message))
    return () => ctrl.abort()
  }, [load])

  const saved = useMemo(() => new Set((view?.teachers ?? []).filter((t) => t.chosen).map((t) => t.id)), [view])
  const limit = view?.limit ?? 0
  const shown = filterTeachers(view?.teachers ?? [], text)
  const count = counter(selected, limit)
  const dirty = view && (selected.size !== saved.size || [...selected].some((id) => !saved.has(id)))

  async function submit() {
    setBusy(true)
    setFeedback(null)
    try {
      const next = await save([...selected])
      setView(next)
      setSelected(new Set(next.teachers.filter((t) => t.chosen).map((t) => t.id)))
      setFeedback({ tone: 'success', text: `Salvo: ${next.chosen} ${next.chosen === 1 ? 'professor tem' : 'professores têm'} o Letramento.` })
      onSaved?.(next)
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      title="Professores com Letramento"
      onClose={() => !busy && onClose()}
      footer={
        <>
          <button type="button" className="btn btn--ghost" disabled={busy} onClick={onClose}>
            Fechar
          </button>
          {limit > 0 && (
            <button type="button" className="btn btn--primary" disabled={busy || !dirty || !canSave(selected, saved, limit)} onClick={submit}>
              {busy ? <Spinner /> : null} Salvar professores
            </button>
          )}
        </>
      }
    >
      <ModalFeedback feedback={feedback} onDismiss={() => setFeedback(null)} />
      {!view && !error && <p className="letr__muted">Carregando…</p>}
      {error && (
        <p className="letr__alert" role="alert">
          {error}
        </p>
      )}
      {view && !view.enabled && <p className="letr__muted">A escola não tem o Letramento.</p>}
      {view?.enabled && limit === 0 && (
        <p className="letr__muted">O contrato não limita o Letramento: todos os professores da escola têm acesso. Para cobrir só parte deles, fale com a equipe Didax.</p>
      )}
      {view?.enabled && limit > 0 && (
        <div className="letr">
          <p className="letr__hint">
            Só os professores marcados criam e publicam atividades do Letramento. Os outros continuam vendo as tarefas que já tinham, e os alunos seguem respondendo normalmente.
          </p>
          <div className="letr__bar">
            <p className={`letr__count letr__count--${count.tone}`} aria-live="polite">
              {count.text}
            </p>
            {view.teachers.length > 8 && (
              <input className="input letr__search" type="search" placeholder="Buscar professor" aria-label="Buscar professor" value={text} onChange={(e) => setText(e.target.value)} />
            )}
          </div>
          {count.tone === 'over' && (
            <p className="letr__alert" role="status">
              O contrato cobre {limit}. Desmarque {selected.size - limit} para ficar dentro do limite; até lá, ninguém novo pode ser marcado.
            </p>
          )}
          {view.teachers.length === 0 && <p className="letr__muted">A escola ainda não tem professores cadastrados.</p>}
          <ul className="letr__list" aria-describedby={`${uid}-hint`}>
            {shown.map((t) => {
              const on = selected.has(t.id)
              const blocked = !on && !canAdd(selected, limit)
              return (
                <li key={t.id}>
                  <label className={`letr__row${blocked ? ' letr__row--blocked' : ''}`}>
                    <input type="checkbox" checked={on} disabled={blocked || busy} onChange={(e) => setSelected(toggleTeacher(selected, t.id, e.target.checked, limit))} />
                    <span className="letr__who">
                      <span className="letr__name">{t.name}</span>
                      <span className="letr__email">{t.email}</span>
                    </span>
                    <span className="letr__tags">
                      {t.portuguese && <span className="letr__tag letr__tag--pt">Língua Portuguesa</span>}
                      {t.pending && <span className="letr__tag">Convite pendente</span>}
                    </span>
                  </label>
                </li>
              )
            })}
          </ul>
          {shown.length === 0 && view.teachers.length > 0 && <p className="letr__muted">Nenhum professor com esse nome.</p>}
          <p id={`${uid}-hint`} className="sr-only">
            Marque até {limit} professores.
          </p>
        </div>
      )}
    </Modal>
  )
}
