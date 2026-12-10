import { useEffect, useMemo, useRef, useState } from 'react'

import { listClasses, listSchoolCoordinators, setCoordinatorClasses } from '../api/classes.js'
import { useAsync } from '../hooks/useAsync.js'
import { groupByGrade, groupState, toggleGroup } from '../lib/coordinatorAssignments.js'
import { PanelEmpty, PanelError, PanelLoading } from './PanelState.jsx'
import { Modal, ModalFeedback, Spinner } from './ui.jsx'
import './CoordinatorAssignments.css'

/**
 * Turmas de cada coordenador (F1-01b, D3), para a administração e a direção. Coordenador
 * sem turma marcada continua vendo a escola inteira.
 */
export default function CoordinatorAssignments({ onClose }) {
  const coords = useAsync((signal) => listSchoolCoordinators(signal))
  const classes = useAsync((signal) => listClasses(signal))
  const [coordinatorId, setCoordinatorId] = useState('')
  const [selected, setSelected] = useState(new Set())
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)

  const list = useMemo(() => coords.data?.items ?? [], [coords.data])
  const current = list.find((c) => c.id === coordinatorId)
  useEffect(() => {
    if (!coordinatorId && list.length > 0) setCoordinatorId(list[0].id)
  }, [list, coordinatorId])
  // A seleção acompanha o que está salvo; o aviso só some ao trocar de
  // coordenador (salvar atualiza a lista e não pode apagar o "salvo").
  useEffect(() => {
    setSelected(new Set(current?.class_ids ?? []))
  }, [current])
  useEffect(() => {
    setFeedback(null)
  }, [coordinatorId])

  const groups = groupByGrade((classes.data?.items ?? []).filter((c) => (c.status ?? 'active') === 'active'))

  async function save() {
    setBusy(true)
    setFeedback(null)
    try {
      const next = await setCoordinatorClasses(coordinatorId, [...selected])
      coords.setData(next)
      setFeedback({ tone: 'success', text: selected.size === 0 ? `${current.name} volta a ver a escola inteira.` : `${current.name} agora vê ${selected.size} ${selected.size === 1 ? 'turma' : 'turmas'}.` })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      title="Coordenação das turmas"
      wide
      onClose={() => !busy && onClose()}
      footer={(
        <>
          <button type="button" className="btn btn--ghost" disabled={busy} onClick={onClose}>Fechar</button>
          <button type="button" className="btn btn--primary" disabled={busy || !coordinatorId} onClick={save}>
            {busy ? <Spinner /> : null} Salvar turmas
          </button>
        </>
      )}
    >
      <ModalFeedback feedback={feedback} onDismiss={() => setFeedback(null)} />
      {(coords.loading || classes.loading) && <PanelLoading rows={3} />}
      {coords.error && <PanelError error={coords.error} onRetry={coords.reload} />}
      {!coords.loading && list.length === 0 && <PanelEmpty message="A escola não tem coordenadores ativos." />}
      {list.length > 0 && (
        <div className="coord-assign" data-testid="coordinator-assignments">
          <label className="coord-assign__who">
            <span>Coordenador</span>
            <select className="module-select" aria-label="Coordenador" value={coordinatorId} onChange={(e) => setCoordinatorId(e.target.value)}>
              {list.map((c) => (
                <option key={c.id} value={c.id}>{c.name} · {c.class_ids.length ? `${c.class_ids.length} turma(s)` : 'escola inteira'}</option>
              ))}
            </select>
          </label>
          <p className="coord-assign__hint">
            O coordenador vê só as turmas marcadas e o conteúdo dos professores delas. Sem nenhuma turma marcada, vê a escola inteira.
          </p>
          {groups.map((g) => (
            <fieldset key={g.grade} className="coord-assign__group">
              <legend>
                <GroupToggle state={groupState(selected, g)} label={g.label} onChange={(on) => setSelected(toggleGroup(selected, g, on))} />
              </legend>
              <div className="coord-assign__classes">
                {g.classes.map((c) => (
                  <label key={c.id} className="module-check coord-assign__class">
                    <input
                      type="checkbox"
                      checked={selected.has(c.id)}
                      onChange={(e) => {
                        const next = new Set(selected)
                        if (e.target.checked) next.add(c.id)
                        else next.delete(c.id)
                        setSelected(next)
                      }}
                    />
                    {c.name}
                  </label>
                ))}
              </div>
            </fieldset>
          ))}
        </div>
      )}
    </Modal>
  )
}

/** "Marcar a série inteira", com o estado parcial (indeterminate). */
function GroupToggle({ state, label, onChange }) {
  const ref = useRef(null)
  useEffect(() => {
    if (ref.current) ref.current.indeterminate = state === 'some'
  }, [state])
  return (
    <label className="module-check coord-assign__all">
      <input ref={ref} type="checkbox" checked={state === 'all'} onChange={(e) => onChange(e.target.checked)} aria-label={`Todas as turmas de ${label}`} />
      <strong>{label}</strong>
    </label>
  )
}
