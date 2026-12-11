import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'

import * as api from '../api/literacy.js'
import { Button, SectionCard, Tag } from '../components/planEditor/PlanEditorParts.jsx'
import { Banner, Menu, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useRole } from '../hooks/useRole.jsx'
import { tagTone } from '../lib/interventions.js'
import { INTERVENTION_STATUS_LABEL, interventionActions } from '../lib/literacy.js'
import './ModulePages.css'
import './PlanEditorPage.css'
import './PlansListPage.css'
import './InterventionsPage.css'

const TONE = { planejada: 'warn', em_andamento: 'info', concluida: 'ok', cancelada: 'neutral' }
const day = (iso) => new Date(iso).toLocaleDateString('pt-BR')

/**
 * Intervenção do Letramento: só o que fazer. O topo diz a situação e a ação
 * seguinte (começar, concluir); o corpo, o que fazer, com que objetivo e com
 * quem. O porquê e o histórico ficam recolhidos. A evolução do aluno fica na
 * Evolução, não aqui.
 */
export default function LiteracyInterventionPage() {
  const { id } = useParams()
  const { href, readOnly } = useRole()
  const { data: it, error, loading, reload } = useAsync((signal) => api.getLiteracyIntervention(id, signal), { deps: [id] })
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)
  useDocumentTitle(it ? it.recommendation.skill : 'Intervenção')

  if (loading && !it) {
    return (
      <div className="pe iv">
        <p role="status" className="pe-loading">
          <Spinner /> Carregando a intervenção…
        </p>
      </div>
    )
  }
  if (error) {
    return (
      <div className="pe iv">
        <div className="pe-fail">
          <h1 className="pe-fail__title">Não foi possível abrir a intervenção</h1>
          <p className="pe-fail__text">{error.userMessage || 'Ela pode ter sido removida ou o link está incompleto.'}</p>
          <div className="pe-head__actions">
            <Link className="pe-btn pe-btn--secondary" to={href('/intervencoes')}>
              Voltar às intervenções
            </Link>
          </div>
        </div>
      </div>
    )
  }

  const rec = it.recommendation
  const actions = readOnly ? [] : interventionActions(it.status)
  const [main, ...more] = actions
  const names = it.student_names ?? []
  const change = async (a) => {
    setBusy(true)
    setFeedback(null)
    try {
      await api.updateIntervention(it.id, { status: a.status })
      setFeedback({ tone: 'success', text: `Intervenção ${INTERVENTION_STATUS_LABEL[a.status].toLowerCase()}.` })
      reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="pe iv">
      <nav aria-label="Caminho" className="pe-crumbs">
        <Link to={href('/intervencoes')}>Intervenções</Link> / <span className="pe-crumbs__here">Letramento</span>
      </nav>

      <header className="pe-head">
        <div className="pe-head__main">
          <h1 className="iv-title">{rec.skill}</h1>
          <div className="pe-head__meta">
            <span>{['Letramento', it.class_name, `${names.length} ${names.length === 1 ? 'aluno' : 'alunos'}`].filter(Boolean).join(' · ')}</span>
            <Tag tone={tagTone(TONE[it.status])}>{INTERVENTION_STATUS_LABEL[it.status] ?? it.status}</Tag>
          </div>
          <p className="iv-dates">Registrada em {day(it.created_at)}</p>
        </div>
        {main && (
          <div className="pe-head__actions">
            <Button disabled={busy} onClick={() => change(main)}>
              {main.label}
            </Button>
            {more.length > 0 && <Menu label="Mais ações da intervenção" items={more.map((a) => ({ label: a.label, danger: a.danger, onSelect: () => change(a) }))} />}
          </div>
        )}
      </header>
      {feedback && (
        <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>
          {feedback.text}
        </Banner>
      )}

      <div className="iv-lit">
        <SectionCard title="O que fazer">
          <p className="iv-lit__todo">{rec.activity}</p>
          {rec.goal && (
            <p className="iv-lit__goal">
              <span className="iv-lit__label">Objetivo</span> {rec.goal}
            </p>
          )}
        </SectionCard>

        <SectionCard title={names.length === 1 ? 'Com quem' : `Com quem · ${names.length} alunos`}>
          <ul className="iv-lit__students">
            {names.map((n, i) => (
              <li key={it.student_ids[i] ?? n}>{n}</li>
            ))}
          </ul>
        </SectionCard>

        {(rec.evidence || rec.justification) && (
          <details className="iv-lit__more">
            <summary>Por que esta intervenção</summary>
            {rec.evidence && <p>{rec.evidence}</p>}
            {rec.justification && <p>{rec.justification}</p>}
          </details>
        )}
        <details className="iv-lit__more">
          <summary>Histórico</summary>
          <ul>
            {(it.history ?? []).map((h, i) => (
              <li key={i}>
                {day(h.at)} · {INTERVENTION_STATUS_LABEL[h.status] ?? h.status}
                {h.note ? ` · ${h.note}` : ''}
              </li>
            ))}
          </ul>
        </details>
      </div>
    </div>
  )
}
