import { useEffect, useId, useMemo, useRef, useState } from 'react'

import { listClasses, listSchoolCoordinators, setCoordinatorClasses } from '../api/classes.js'
import { useAsync } from '../hooks/useAsync.js'
import { groupByGrade, groupState, toggleGroup } from '../lib/coordinatorAssignments.js'
import { PanelEmpty, PanelError, PanelLoading } from './PanelState.jsx'
import { Modal, ModalFeedback, Spinner } from './ui.jsx'
import './TargetStudents.css'
import './CoordinatorAssignments.css'

/**
 * Turmas de cada coordenador (F1-01b) e o que ele vê (D7 da SPEC-025), para a
 * administração e a direção. As duas coisas são escolhas separadas: coordenar
 * uma turma não tira dele a visão da escola.
 */
export default function CoordinatorAssignments({ onClose }) {
  const coords = useAsync((signal) => listSchoolCoordinators(signal))
  const classes = useAsync((signal) => listClasses(signal))
  const [coordinatorId, setCoordinatorId] = useState('')
  const [selected, setSelected] = useState(new Set())
  // O que ele vê é escolha própria, gravada no servidor (D7 da SPEC-025):
  // as turmas marcadas dizem pelo que ele responde, não o que ele vê.
  const [someClasses, setSomeClasses] = useState(false)
  const modeName = useId()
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
    setSomeClasses(current?.reach === 'classes')
  }, [current])
  useEffect(() => {
    setFeedback(null)
  }, [coordinatorId])

  const shown = (classes.data?.items ?? []).filter((c) => (c.status ?? 'active') === 'active')
  const groups = groupByGrade(shown)
  // Turmas dele que a lista não mostra (outro ano letivo, encerradas): ficam
  // como estão ao salvar, mas precisam aparecer para a tela não mentir.
  const hidden = [...selected].filter((id) => !shown.some((c) => c.id === id)).length

  async function save() {
    setBusy(true)
    setFeedback(null)
    try {
      const ids = [...selected]
      const next = await setCoordinatorClasses(coordinatorId, ids, someClasses ? 'classes' : 'school')
      coords.setData(next)
      const n = `${ids.length} ${ids.length === 1 ? 'turma' : 'turmas'}`
      setFeedback({ tone: 'success', text: someClasses ? `${current.name} agora vê só as suas ${n}.` : `${current.name} vê a escola inteira e coordena ${ids.length ? n : 'nenhuma turma'}.` })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      title="Turmas de cada coordenador"
      wide
      onClose={() => !busy && onClose()}
      footer={(
        <>
          <button type="button" className="btn btn--ghost" disabled={busy} onClick={onClose}>Fechar</button>
          <button type="button" className="btn btn--primary" disabled={busy || !coordinatorId || (someClasses && selected.size === 0)} onClick={save}>
            {busy ? <Spinner /> : null} Salvar
          </button>
        </>
      )}
    >
      <ModalFeedback feedback={feedback} onDismiss={() => setFeedback(null)} />
      {(coords.loading || classes.loading) && <PanelLoading rows={3} />}
      {coords.error && <PanelError error={coords.error} onRetry={coords.reload} />}
      {!coords.loading && list.length === 0 && <PanelEmpty message="A escola ainda não tem coordenadores ativos. Quem cadastra as pessoas da escola é a equipe Didax." />}
      {list.length > 0 && (
        <div className="coord-assign" data-testid="coordinator-assignments">
          <label className="coord-assign__who">
            <span>Coordenador</span>
            <select className="module-select" aria-label="Coordenador" value={coordinatorId} onChange={(e) => setCoordinatorId(e.target.value)}>
              {list.map((c) => (
                <option key={c.id} value={c.id}>{c.name} · {c.reach === 'classes' ? `só ${c.class_ids.length === 1 ? 'a sua turma' : `as suas ${c.class_ids.length} turmas`}` : 'toda a escola'}</option>
              ))}
            </select>
          </label>
          {current && (
            <fieldset className="coord-assign__mode">
              <legend>O que {current.name} vê</legend>
              <div className="target__modes" role="radiogroup">
                <label className="module-check">
                  <input type="radio" name={modeName} checked={!someClasses} onChange={() => setSomeClasses(false)} />
                  Toda a escola
                </label>
                <label className="module-check">
                  <input type="radio" name={modeName} checked={someClasses} onChange={() => setSomeClasses(true)} />
                  Só as turmas que coordena
                </label>
              </div>
              <p className="coord-assign__hint">
                {someClasses
                  ? <>Vê só as turmas marcadas abaixo e o conteúdo dos professores delas.{selected.size === 0 && <strong> Marque ao menos uma turma.</strong>}</>
                  : 'Vê todas as turmas, professores e planos da escola, coordenando ou não.'}
              </p>
            </fieldset>
          )}
          {current && (
            <div className="coord-assign__mode">
              <p className="coord-assign__title">Turmas que coordena</p>
              <p className="coord-assign__hint">Recebe os avisos dessas turmas e aparece como coordenação na página de cada uma.</p>
              {hidden > 0 && (
                <p className="coord-assign__hint" data-testid="coord-hidden">
                  <strong>Também coordena {hidden} {hidden === 1 ? 'turma' : 'turmas'} de outro ano letivo ou encerrada{hidden === 1 ? '' : 's'}</strong>, que não aparece{hidden === 1 ? '' : 'm'} aqui e continua{hidden === 1 ? '' : 'm'} com {current.name} ao salvar.
                </p>
              )}
            </div>
          )}
          {current && groups.map((g) => (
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
