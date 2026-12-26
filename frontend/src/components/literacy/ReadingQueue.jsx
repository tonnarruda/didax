import { useState } from 'react'
import { Link } from 'react-router-dom'

import * as api from '../../api/literacy.js'
import { useAsync } from '../../hooks/useAsync.js'
import { useRole } from '../../hooks/useRole.jsx'
import { sampleSummary, waitingFor } from '../../lib/readingReview.js'
import { PanelError } from '../PanelState.jsx'
import { Banner, Chip } from '../ui.jsx'

const SHOWN = 5

/** Leituras medidas à espera da decisão do professor (PRD FL-001 §10.3). */
export function ReadingQueue() {
  const { readOnly } = useRole()
  const { data, error, reload } = useAsync((signal) => api.readingQueue(signal))
  if (error) return <PanelError error={error} onRetry={reload} />
  if (!data?.items.length) return null
  return (
    <section className="lit-queue" aria-label="Leituras para revisar">
      <h3 className="lit-h3">
        {readOnly ? 'Aguardando o professor' : 'Para revisar'} · {data.items.length}
      </h3>
      <QueueList items={data.items} chip={(it) => it.needs_review && <Chip tone="amber">Pede revisão</Chip>} />
    </section>
  )
}

/** Conferência por amostragem: a coordenação confere parte do que foi aprovado (§6.1). */
export function ReadingSample() {
  const { data, error, reload } = useAsync((signal) => api.readingSample(signal))
  const [busy, setBusy] = useState(false)
  const [notice, setNotice] = useState(null)
  if (error) return <PanelError error={error} onRetry={reload} />
  if (!data) return null
  const last = data.draws[0]
  const draw = async () => {
    setBusy(true)
    setNotice(null)
    try {
      const d = await api.drawReadingSample()
      setNotice({ tone: 'info', text: `Sorteio nº ${d.number}: ${d.chosen} de ${d.universe} ${d.universe === 1 ? 'leitura' : 'leituras'} para conferir.` })
      reload()
    } catch (err) {
      setNotice({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }
  return (
    <section className="lit-queue" aria-label="Conferência por amostragem">
      <div className="lit-versions__row">
        <div>
          <h3 className="lit-h3">Conferência por amostragem</h3>
          <p className="lit-muted">
            O sorteio separa {data.percent}% das leituras aprovadas de cada turma, no mínimo uma, para a coordenação ouvir e conferir. {sampleSummary(data)}
          </p>
          {last && (
            <p className="lit-muted">
              Último sorteio: nº {last.number}, em {new Date(last.at).toLocaleDateString('pt-BR')}, {last.chosen} de {last.universe}.
            </p>
          )}
        </div>
        {data.can_manage && (
          <button type="button" className="btn btn--primary" onClick={draw} disabled={busy || !data.undrawn}>
            Sortear
          </button>
        )}
      </div>
      {notice && (
        <Banner tone={notice.tone} onClose={() => setNotice(null)}>
          {notice.text}
        </Banner>
      )}
      <QueueList items={data.items} chip={(it) => <Chip tone={it.state === 'pendente' ? 'violet' : 'neutral'}>{it.state === 'pendente' ? 'Para conferir' : 'Com o professor'}</Chip>} />
    </section>
  )
}

function QueueList({ items, chip }) {
  const { href } = useRole()
  const [all, setAll] = useState(false)
  if (!items.length) return null
  return (
    <>
      <ul className="lit-queue__list">
        {(all ? items : items.slice(0, SHOWN)).map((it) => (
          <li key={it.attempt_id}>
            <Link className="lit-queue__item" to={href(`/letramento/leitura/${it.activity_id}?leitura=${it.attempt_id}`)}>
              <span className="lit-queue__main">
                <strong>{it.student_name || 'Aluno'}</strong>
                <span className="lit-muted">
                  {[it.class_name, it.title].filter(Boolean).join(' · ')}
                </span>
                {it.reasons.length > 0 && <span className="lit-queue__reasons">{it.reasons.join('; ')}</span>}
              </span>
              <span className="lit-queue__side">
                {chip(it)}
                <span className="lit-muted">{waitingFor(it.waiting_since)}</span>
              </span>
            </Link>
          </li>
        ))}
      </ul>
      {items.length > SHOWN && (
        <button type="button" className="btn btn--subtle" aria-expanded={all} onClick={() => setAll(!all)}>
          {all ? 'Mostrar menos' : `Mostrar todas (${items.length})`}
        </button>
      )}
    </>
  )
}
