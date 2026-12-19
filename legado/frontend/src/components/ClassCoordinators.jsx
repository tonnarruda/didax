import { useState } from 'react'

import { listSchoolCoordinators, setCoordinatorClasses } from '../api/classes.js'
import { useAsync } from '../hooks/useAsync.js'
import { blocksRemoval, reachLabel, splitByClass, withClass } from '../lib/coordinatorAssignments.js'
import { Banner, Spinner } from './ui.jsx'
import './ClassTeachers.css'
import './ClassCoordinators.css'

/**
 * Quem coordena a turma (F1-01b), vista pela própria turma: é aqui que a
 * administração e a direção procuram. Pôr ou tirar alguém não muda o que ele
 * vê (D7 da SPEC-025): isso se escolhe em Turmas › Coordenação.
 */
export default function ClassCoordinators({ klass }) {
  const coords = useAsync((signal) => listSchoolCoordinators(signal))
  const [pick, setPick] = useState('')
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)

  const list = coords.data?.items ?? []
  const { assigned, available } = splitByClass(list, klass.id)

  async function change(coordinator, on) {
    if (!on && blocksRemoval(coordinator, klass.id)) {
      setFeedback({
        tone: 'error',
        text: `${coordinator.name} vê só as turmas que coordena, e esta é a única. Para tirar, dê outra turma a ${coordinator.name} ou mude para "Toda a escola" em Turmas › Coordenação.`,
      })
      return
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
            <p className="class-teachers__empty">Nenhum coordenador responde por esta turma ainda.</p>
          ) : (
            <ul className="class-teachers__list">
              {assigned.map((c) => (
                <li key={c.id} className="class-teachers__row class-coords__row">
                  <span className="class-teachers__subject">{c.name}</span>
                  <span className="class-coords__scope">{reachLabel(c)}</span>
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
                {available.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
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
