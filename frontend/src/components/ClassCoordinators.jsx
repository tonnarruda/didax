import { useState } from 'react'

import { listSchoolCoordinators, setCoordinatorClasses } from '../api/classes.js'
import { useAsync } from '../hooks/useAsync.js'
import { scopeChange, splitByClass, withClass } from '../lib/coordinatorAssignments.js'
import { useConfirm } from './Confirm.jsx'
import { Banner, Spinner } from './ui.jsx'
import './ClassTeachers.css'
import './ClassCoordinators.css'

/**
 * Quem coordena a turma (F1-01b), vista pela própria turma: é aqui que a
 * administração e a direção procuram. Coordenador sem turma atribuída vê a
 * escola inteira, então pôr a primeira turma recorta a visão dele e tirar a
 * última devolve a escola inteira: as duas pedem confirmação.
 */
export default function ClassCoordinators({ klass }) {
  const confirm = useConfirm()
  const coords = useAsync((signal) => listSchoolCoordinators(signal))
  const [pick, setPick] = useState('')
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)

  const list = coords.data?.items ?? []
  const { assigned, available } = splitByClass(list, klass.id)

  async function change(coordinator, on) {
    const impact = scopeChange(coordinator, klass.id, on)
    if (impact === 'narrows') {
      const ok = await confirm({
        title: `${coordinator.name} vai acompanhar só ${klass.name}`,
        message: <>Hoje <strong>{coordinator.name}</strong> vê a escola inteira. Com esta turma, passa a ver só as turmas atribuídas e o conteúdo dos professores delas.</>,
        confirmLabel: 'Adicionar mesmo assim',
      })
      if (!ok) return
    } else if (impact === 'widens') {
      const ok = await confirm({
        title: `Tirar ${coordinator.name} de ${klass.name}?`,
        message: <>Esta é a única turma de <strong>{coordinator.name}</strong>. Sem nenhuma turma, volta a ver a escola inteira.</>,
        confirmLabel: 'Tirar da turma',
      })
      if (!ok) return
    }
    setBusy(true)
    setFeedback(null)
    try {
      const next = await setCoordinatorClasses(coordinator.id, withClass(coordinator, klass.id, on))
      coords.setData(next)
      if (on) setPick('')
      setFeedback({ tone: 'success', text: on ? `${coordinator.name} agora coordena ${klass.name}.` : `${coordinator.name} saiu da coordenação de ${klass.name}.` })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  function add(e) {
    e.preventDefault()
    const who = available.find((c) => c.id === pick)
    if (who) change(who, true)
  }

  return (
    <section className="class-teachers" aria-label="Coordenação" data-testid="class-coordinators">
      <h3 className="class-panel__subtitle">Coordenação</h3>
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}
      {coords.loading && <p className="class-teachers__empty" role="status"><Spinner /> Carregando coordenadores…</p>}
      {coords.error && (
        <Banner tone="error">
          {coords.error.userMessage || 'Não foi possível carregar os coordenadores.'}{' '}
          <button type="button" className="banner__inline" onClick={coords.reload}>Tentar de novo</button>
        </Banner>
      )}
      {!coords.loading && !coords.error && list.length === 0 && (
        <p className="class-teachers__empty">A escola ainda não tem coordenadores ativos. Quem cadastra as pessoas da escola é a equipe Didax.</p>
      )}
      {!coords.loading && !coords.error && list.length > 0 && (
        <>
          {assigned.length === 0 ? (
            <p className="class-teachers__empty">
              Nenhum coordenador atribuído a esta turma. Coordenadores sem turma atribuída acompanham a escola inteira, inclusive esta.
            </p>
          ) : (
            <ul className="class-teachers__list">
              {assigned.map((c) => (
                <li key={c.id} className="class-teachers__row class-coords__row">
                  <span className="class-teachers__subject">{c.name}</span>
                  <span className="class-coords__scope">
                    {c.class_ids.length === 1 ? 'Só esta turma' : `Esta e mais ${c.class_ids.length - 1} ${c.class_ids.length === 2 ? 'turma' : 'turmas'}`}
                  </span>
                  <button type="button" className="btn btn--ghost" disabled={busy} onClick={() => change(c, false)}>
                    Tirar
                  </button>
                </li>
              ))}
            </ul>
          )}
          {available.length > 0 && (
            <form className="class-teachers__add" onSubmit={add}>
              <select
                className="module-select"
                aria-label="Coordenador para adicionar"
                value={pick}
                disabled={busy}
                onChange={(e) => setPick(e.target.value)}
              >
                <option value="">Escolha o coordenador</option>
                {available.map((c) => (
                  <option key={c.id} value={c.id}>{c.name}{c.class_ids.length === 0 ? ' (hoje vê a escola inteira)' : ''}</option>
                ))}
              </select>
              <button type="submit" className="btn btn--primary" disabled={busy || !pick}>
                {busy ? <Spinner /> : null} Adicionar
              </button>
            </form>
          )}
        </>
      )}
    </section>
  )
}
